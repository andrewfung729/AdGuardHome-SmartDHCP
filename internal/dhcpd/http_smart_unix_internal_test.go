//go:build darwin || freebsd || linux || openbsd

package dhcpd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/AdguardTeam/AdGuardHome/internal/agh"
	"github.com/AdguardTeam/AdGuardHome/internal/configmgr"
	"github.com/AdguardTeam/AdGuardHome/internal/smartdhcp"
	"github.com/AdguardTeam/golibs/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// smartSrvForHTTP prepares a *server with the given Smart DHCP configuration
// and a default DHCPv4 server.  It is the HTTP-handler test counterpart of
// smartSrv.
func smartSrvForHTTP(t *testing.T, smart smartdhcp.Config) (s *server) {
	t.Helper()

	ctx := testutil.ContextWithTimeout(t, testTimeout)
	s, err := Create(ctx, &ServerConfig{
		Logger:       testLogger,
		Enabled:      true,
		Conf4:        *defaultV4ServerConf(),
		Smart:        smart,
		DataDir:      t.TempDir(),
		ConfModifier: agh.EmptyConfigModifier{},
	})
	require.NoError(t, err)

	return s
}

// doSmart issues an HTTP request against handler with body encoded from req and
// returns the response recorder.
func doSmart(
	t *testing.T,
	handler http.HandlerFunc,
	method string,
	body any,
) (w *httptest.ResponseRecorder) {
	t.Helper()

	w = httptest.NewRecorder()

	var r *http.Request
	if body != nil {
		b := &bytes.Buffer{}
		require.NoError(t, json.NewEncoder(b).Encode(body))
		r = mustSmartReq(t, method, b)
	} else {
		r = mustSmartReq(t, method, nil)
	}

	handler(w, r)

	return w
}

// mustSmartReq builds a new *http.Request for the Smart DHCP handlers.
func mustSmartReq(t *testing.T, method string, body *bytes.Buffer) (r *http.Request) {
	t.Helper()

	var err error
	if body != nil {
		r, err = http.NewRequest(method, "", body)
	} else {
		r, err = http.NewRequest(method, "", nil)
	}
	require.NoError(t, err)

	return r
}

// decodeSmartStatus decodes the recorder body into a smartDHCPStatusJSON.
func decodeSmartStatus(t *testing.T, w *httptest.ResponseRecorder) (st *smartDHCPStatusJSON) {
	t.Helper()

	require.Equal(t, http.StatusOK, w.Code, "body: %s", w.Body.String())

	st = &smartDHCPStatusJSON{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), st))

	return st
}

// wantTemplate is a convenient expected form of a DHCP Client Template for
// status assertions.
func wantTemplate(id, gateway, dns string, leaseSec uint32) smartDHCPClientTemplateJSON {
	return smartDHCPClientTemplateJSON{
		ID:             id,
		DNSServers:     []netip.Addr{netip.MustParseAddr(dns)},
		DefaultGateway: netip.MustParseAddr(gateway),
		LeaseDuration:  leaseSec,
	}
}

// wantPolicy is a convenient expected form of a Device DHCP Policy for status
// assertions.
func wantPolicy(mac, template string) smartDHCPPolicyJSON {
	return smartDHCPPolicyJSON{MAC: mac, Template: template}
}

// TestServer_handleSmartStatus_default reports the installed Smart DHCP
// configuration and validation state.
func TestServer_handleSmartStatus_default(t *testing.T) {
	s := smartSrvForHTTP(t, *smartConfForTest())

	w := doSmart(t, s.handleSmartDHCPStatus, http.MethodGet, nil)
	st := decodeSmartStatus(t, w)

	assert.True(t, st.Enabled)
	assert.True(t, st.Valid)

	require.Len(t, st.Templates, 2)
	assert.Equal(t, wantTemplate("home", "192.168.30.1", "192.168.30.1", 120), st.Templates[0])
	assert.Equal(t, wantTemplate("vpn", "10.0.0.1", "10.0.0.53", 300), st.Templates[1])

	assert.Empty(t, st.Policies)
}

// TestServer_handleSmartStatus_disabled reports enabled=false and valid=true
// for a disabled Smart DHCP configuration.
func TestServer_handleSmartStatus_disabled(t *testing.T) {
	smart := *smartConfForTest()
	smart.Enabled = false

	s := smartSrvForHTTP(t, smart)

	w := doSmart(t, s.handleSmartDHCPStatus, http.MethodGet, nil)
	st := decodeSmartStatus(t, w)

	assert.False(t, st.Enabled)
	assert.True(t, st.Valid)
}

// TestServer_handleSmartStatus_invalid reports valid=false when the installed
// Smart DHCP configuration is semantically invalid.
func TestServer_handleSmartStatus_invalid(t *testing.T) {
	smart := *smartConfForTest()
	smart.Policies = []smartdhcp.DeviceDHCPPolicy{{
		MAC:      "aa:aa:aa:aa:aa:aa",
		Template: "absent", // references a non-existent template
	}}

	s := smartSrvForHTTP(t, smart)

	w := doSmart(t, s.handleSmartDHCPStatus, http.MethodGet, nil)
	st := decodeSmartStatus(t, w)

	assert.True(t, st.Enabled)
	assert.False(t, st.Valid)
}

// TestServer_handleSmartStatus_policies reports the installed Device DHCP
// Policies.
func TestServer_handleSmartStatus_policies(t *testing.T) {
	smart := *smartConfForTest()
	smart.Policies = []smartdhcp.DeviceDHCPPolicy{{
		MAC:      "aa:aa:aa:aa:aa:aa",
		Template: "vpn",
	}}

	s := smartSrvForHTTP(t, smart)

	w := doSmart(t, s.handleSmartDHCPStatus, http.MethodGet, nil)
	st := decodeSmartStatus(t, w)

	assert.Equal(t, []smartDHCPPolicyJSON{wantPolicy("aa:aa:aa:aa:aa:aa", "vpn")}, st.Policies)
}

// TestServer_handleSmartSetConfig installs a valid full configuration and
// rejects an invalid one, leaving the previous configuration in place.
func TestServer_handleSmartSetConfig(t *testing.T) {
	s := smartSrvForHTTP(t, smartdhcp.Config{})

	t.Run("install_valid", func(t *testing.T) {
		cfg := &smartDHCPConfigJSON{
			Enabled: true,
			Templates: []smartDHCPClientTemplateJSON{{
				ID:             "home",
				DNSServers:     []netip.Addr{netip.MustParseAddr("192.168.1.1")},
				DefaultGateway: netip.MustParseAddr("192.168.1.1"),
				LeaseDuration:  60,
			}},
			Policies: []smartDHCPPolicyJSON{{
				MAC:      "aa:aa:aa:aa:aa:aa",
				Template: "home",
			}},
		}

		w := doSmart(t, s.handleSmartDHCPSetConfig, http.MethodPost, cfg)
		assert.Equal(t, http.StatusOK, w.Code, "body: %s", w.Body.String())

		st := decodeSmartStatus(t, doSmart(t, s.handleSmartDHCPStatus, http.MethodGet, nil))
		assert.True(t, st.Enabled)
		assert.True(t, st.Valid)
		require.Len(t, st.Templates, 1)
		assert.Equal(t, wantTemplate("home", "192.168.1.1", "192.168.1.1", 60), st.Templates[0])
		assert.Equal(t, []smartDHCPPolicyJSON{wantPolicy("aa:aa:aa:aa:aa:aa", "home")}, st.Policies)

		onDisk := &configmgr.DHCPConfig{}
		s.WriteDiskConfig(onDisk)
		assert.Equal(t, s.conf.Smart, onDisk.Smart)
	})

	t.Run("reject_invalid_leaves_previous", func(t *testing.T) {
		cfg := &smartDHCPConfigJSON{
			Enabled: true,
			Templates: []smartDHCPClientTemplateJSON{{
				ID:             "home",
				DNSServers:     []netip.Addr{netip.MustParseAddr("192.168.1.1")},
				DefaultGateway: netip.MustParseAddr("192.168.1.1"),
				LeaseDuration:  60,
			}, {
				// Duplicate ID makes the configuration invalid.
				ID:             "home",
				DNSServers:     []netip.Addr{netip.MustParseAddr("192.168.2.1")},
				DefaultGateway: netip.MustParseAddr("192.168.2.1"),
				LeaseDuration:  60,
			}},
		}

		w := doSmart(t, s.handleSmartDHCPSetConfig, http.MethodPost, cfg)
		assert.Equal(t, http.StatusBadRequest, w.Code, "body: %s", w.Body.String())

		// The previous single-"home" configuration remains in place.
		st := decodeSmartStatus(t, doSmart(t, s.handleSmartDHCPStatus, http.MethodGet, nil))
		assert.True(t, st.Valid)
		require.Len(t, st.Templates, 1)
	})

	t.Run("reject_bad_json", func(t *testing.T) {
		r := mustSmartReq(t, http.MethodPost, bytes.NewBufferString("{"))
		w := httptest.NewRecorder()
		s.handleSmartDHCPSetConfig(w, r)

		assert.Equal(t, http.StatusBadRequest, w.Code, "body: %s", w.Body.String())
	})
}
