//go:build darwin || freebsd || linux || openbsd

package dhcpd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"

	"github.com/AdguardTeam/AdGuardHome/internal/agh"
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

// encodeSmartBody JSON-encodes body into a bytes.Buffer for use with
// mustSmartReq.
func encodeSmartBody(t *testing.T, body any) *bytes.Buffer {
	t.Helper()

	b := &bytes.Buffer{}
	require.NoError(t, json.NewEncoder(b).Encode(body))

	return b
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

// TestServer_handleSmartStatus_default reports the installed Smart DHCP
// configuration, validation state, and an empty orphan list.
func TestServer_handleSmartStatus_default(t *testing.T) {
	s := smartSrvForHTTP(t, *smartConfForTest())

	w := doSmart(t, s.handleSmartDHCPStatus, http.MethodGet, nil)
	st := decodeSmartStatus(t, w)

	assert.True(t, st.Enabled)
	assert.True(t, st.Valid)
	assert.Equal(t, "home", st.DefaultTemplate)

	require.Len(t, st.Templates, 2)
	assert.Equal(t, wantTemplate("home", "192.168.30.1", "192.168.30.1", 120), st.Templates[0])
	assert.Equal(t, wantTemplate("vpn", "10.0.0.1", "10.0.0.53", 300), st.Templates[1])

	assert.Empty(t, st.Policies)
	assert.Empty(t, st.OrphanPolicies)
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
	smart.DefaultTemplate = "absent" // references a non-existent template

	s := smartSrvForHTTP(t, smart)

	w := doSmart(t, s.handleSmartDHCPStatus, http.MethodGet, nil)
	st := decodeSmartStatus(t, w)

	assert.True(t, st.Enabled)
	assert.False(t, st.Valid)
}

// TestServer_handleSmartStatus_orphan reports an orphan policy separately from
// active policies when a policy MAC has no matching DHCP Reservation.
func TestServer_handleSmartStatus_orphan(t *testing.T) {
	orphanMAC := "aa:aa:aa:aa:aa:aa"

	smart := *smartConfForTest()
	smart.Policies = []smartdhcp.DeviceDHCPPolicy{{
		MAC:      orphanMAC,
		Template: "vpn",
	}}

	s := smartSrvForHTTP(t, smart)

	w := doSmart(t, s.handleSmartDHCPStatus, http.MethodGet, nil)
	st := decodeSmartStatus(t, w)

	require.Len(t, st.OrphanPolicies, 1)
	assert.Equal(t, orphanMAC, st.OrphanPolicies[0].MAC)
	assert.Equal(t, "vpn", st.OrphanPolicies[0].Template)
	assert.False(t, st.OrphanPolicies[0].Active)
	assert.Empty(t, st.Policies)
}

// TestServer_handleSmartSetConfig installs a valid full configuration and
// rejects an invalid one, leaving the previous configuration in place.
func TestServer_handleSmartSetConfig(t *testing.T) {
	s := smartSrvForHTTP(t, smartdhcp.Config{})

	t.Run("install_valid", func(t *testing.T) {
		cfg := &smartDHCPConfigJSON{
			Enabled:         true,
			DefaultTemplate: "home",
			Templates: []smartDHCPClientTemplateJSON{{
				ID:             "home",
				DNSServers:     []netip.Addr{netip.MustParseAddr("192.168.1.1")},
				DefaultGateway: netip.MustParseAddr("192.168.1.1"),
				LeaseDuration:  60,
			}},
		}

		w := doSmart(t, s.handleSmartDHCPSetConfig, http.MethodPost, cfg)
		assert.Equal(t, http.StatusOK, w.Code, "body: %s", w.Body.String())

		st := decodeSmartStatus(t, doSmart(t, s.handleSmartDHCPStatus, http.MethodGet, nil))
		assert.True(t, st.Enabled)
		assert.True(t, st.Valid)
		assert.Equal(t, "home", st.DefaultTemplate)
		require.Len(t, st.Templates, 1)
		assert.Equal(t, wantTemplate("home", "192.168.1.1", "192.168.1.1", 60), st.Templates[0])
	})

	t.Run("reject_invalid_leaves_previous", func(t *testing.T) {
		cfg := &smartDHCPConfigJSON{
			Enabled:         true,
			DefaultTemplate: "absent",
			Templates: []smartDHCPClientTemplateJSON{{
				ID:             "home",
				DNSServers:     []netip.Addr{netip.MustParseAddr("192.168.1.1")},
				DefaultGateway: netip.MustParseAddr("192.168.1.1"),
				LeaseDuration:  60,
			}},
		}

		w := doSmart(t, s.handleSmartDHCPSetConfig, http.MethodPost, cfg)
		assert.Equal(t, http.StatusBadRequest, w.Code, "body: %s", w.Body.String())

		// The previous "home" configuration remains in place.
		st := decodeSmartStatus(t, doSmart(t, s.handleSmartDHCPStatus, http.MethodGet, nil))
		assert.True(t, st.Valid)
		assert.Equal(t, "home", st.DefaultTemplate)
	})
}

// TestServer_handleSmartTemplateCRUD covers create, update, duplicate rejection,
// and delete of DHCP Client Templates.
func TestServer_handleSmartTemplateCRUD(t *testing.T) {
	s := smartSrvForHTTP(t, smartdhcp.Config{
		Enabled:         true,
		DefaultTemplate: "home",
		Templates: []smartdhcp.ClientTemplate{{
			ID:             "home",
			DNSServers:     []netip.Addr{netip.MustParseAddr("192.168.1.1")},
			DefaultGateway: netip.MustParseAddr("192.168.1.1"),
			LeaseDuration:  60 * time.Second,
		}},
	})

	tmpl := &smartDHCPClientTemplateJSON{
		ID:             "iot",
		DNSServers:     []netip.Addr{netip.MustParseAddr("192.168.2.1")},
		DefaultGateway: netip.MustParseAddr("192.168.2.1"),
		LeaseDuration:  120,
	}

	t.Run("create", func(t *testing.T) {
		w := doSmart(t, s.handleSmartDHCPAddTemplate, http.MethodPost, tmpl)
		assert.Equal(t, http.StatusOK, w.Code, "body: %s", w.Body.String())

		st := decodeSmartStatus(t, doSmart(t, s.handleSmartDHCPStatus, http.MethodGet, nil))
		ids := make([]string, 0, len(st.Templates))
		for _, tt := range st.Templates {
			ids = append(ids, tt.ID)
		}
		assert.ElementsMatch(t, []string{"home", "iot"}, ids)
	})

	t.Run("create_duplicate", func(t *testing.T) {
		w := doSmart(t, s.handleSmartDHCPAddTemplate, http.MethodPost, tmpl)
		assert.Equal(t, http.StatusBadRequest, w.Code, "body: %s", w.Body.String())
	})

	t.Run("create_invalid", func(t *testing.T) {
		bad := &smartDHCPClientTemplateJSON{
			ID:             "",
			DNSServers:     []netip.Addr{netip.MustParseAddr("192.168.2.1")},
			DefaultGateway: netip.MustParseAddr("192.168.2.1"),
			LeaseDuration:  120,
		}
		w := doSmart(t, s.handleSmartDHCPAddTemplate, http.MethodPost, bad)
		assert.Equal(t, http.StatusBadRequest, w.Code, "body: %s", w.Body.String())
	})

	t.Run("update", func(t *testing.T) {
		upd := &smartDHCPClientTemplateJSON{
			ID:             "iot",
			DNSServers:     []netip.Addr{netip.MustParseAddr("192.168.2.2")},
			DefaultGateway: netip.MustParseAddr("192.168.2.1"),
			LeaseDuration:  300,
		}
		r := mustSmartReq(t, http.MethodPut, encodeSmartBody(t, upd))
		r.SetPathValue("id", "iot")
		w := httptest.NewRecorder()
		s.handleSmartDHCPUpdateTemplate(w, r)
		assert.Equal(t, http.StatusOK, w.Code, "body: %s", w.Body.String())

		st := decodeSmartStatus(t, doSmart(t, s.handleSmartDHCPStatus, http.MethodGet, nil))
		var got smartDHCPClientTemplateJSON
		for _, tt := range st.Templates {
			if tt.ID == "iot" {
				got = tt
			}
		}
		assert.Equal(t, wantTemplate("iot", "192.168.2.1", "192.168.2.2", 300), got)
	})

	t.Run("update_unknown", func(t *testing.T) {
		upd := &smartDHCPClientTemplateJSON{
			ID:             "absent",
			DNSServers:     []netip.Addr{netip.MustParseAddr("192.168.2.2")},
			DefaultGateway: netip.MustParseAddr("192.168.2.1"),
			LeaseDuration:  300,
		}
		w := doSmart(t, s.handleSmartDHCPUpdateTemplate, http.MethodPut, upd)
		assert.Equal(t, http.StatusBadRequest, w.Code, "body: %s", w.Body.String())
	})

	t.Run("delete", func(t *testing.T) {
		r := mustSmartReq(t, http.MethodDelete, nil)
		r.SetPathValue("id", "iot")
		w := httptest.NewRecorder()
		s.handleSmartDHCPDeleteTemplate(w, r)
		assert.Equal(t, http.StatusOK, w.Code, "body: %s", w.Body.String())

		st := decodeSmartStatus(t, doSmart(t, s.handleSmartDHCPStatus, http.MethodGet, nil))
		for _, tt := range st.Templates {
			assert.NotEqual(t, "iot", tt.ID)
		}
	})

	t.Run("delete_unknown", func(t *testing.T) {
		r := mustSmartReq(t, http.MethodDelete, nil)
		r.SetPathValue("id", "absent")
		w := httptest.NewRecorder()
		s.handleSmartDHCPDeleteTemplate(w, r)
		assert.Equal(t, http.StatusBadRequest, w.Code, "body: %s", w.Body.String())
	})

	t.Run("delete_default_rejected", func(t *testing.T) {
		r := mustSmartReq(t, http.MethodDelete, nil)
		r.SetPathValue("id", "home")
		w := httptest.NewRecorder()
		s.handleSmartDHCPDeleteTemplate(w, r)
		assert.Equal(t, http.StatusBadRequest, w.Code, "body: %s", w.Body.String())
	})
}

// TestServer_handleSmartPolicyCRUD covers creating a policy for a MAC with a
// matching DHCP Reservation, rejecting a policy for a MAC without a
// reservation, and deleting a policy.
func TestServer_handleSmartPolicyCRUD(t *testing.T) {
	mac := "aa:aa:aa:aa:aa:aa"

	s := smartSrvForHTTP(t, smartdhcp.Config{
		Enabled:         true,
		DefaultTemplate: "home",
		Templates: []smartdhcp.ClientTemplate{{
			ID:             "home",
			DNSServers:     []netip.Addr{netip.MustParseAddr("192.168.1.1")},
			DefaultGateway: netip.MustParseAddr("192.168.1.1"),
			LeaseDuration:  60 * time.Second,
		}, {
			ID:             "vpn",
			DNSServers:     []netip.Addr{netip.MustParseAddr("10.0.0.53")},
			DefaultGateway: netip.MustParseAddr("10.0.0.1"),
			LeaseDuration:  300 * time.Second,
		}},
	})

	// Add a DHCP Reservation so the policy MAC is active.
	staticLease := &leaseStatic{
		HWAddr:   mac,
		IP:       netip.MustParseAddr("192.168.10.10"),
		Hostname: "device",
	}
	addW := handleLease(t, staticLease, s.handleDHCPAddStaticLease)
	require.Equal(t, http.StatusOK, addW.Code, "body: %s", addW.Body.String())

	t.Run("create_without_reservation_rejected", func(t *testing.T) {
		pol := &smartDHCPPolicyJSON{
			MAC:      "bb:bb:bb:bb:bb:bb",
			Template: "vpn",
		}
		w := doSmart(t, s.handleSmartDHCPAddPolicy, http.MethodPost, pol)
		assert.Equal(t, http.StatusBadRequest, w.Code, "body: %s", w.Body.String())
	})

	t.Run("create_unknown_template_rejected", func(t *testing.T) {
		pol := &smartDHCPPolicyJSON{
			MAC:      mac,
			Template: "absent",
		}
		w := doSmart(t, s.handleSmartDHCPAddPolicy, http.MethodPost, pol)
		assert.Equal(t, http.StatusBadRequest, w.Code, "body: %s", w.Body.String())
	})

	t.Run("create", func(t *testing.T) {
		pol := &smartDHCPPolicyJSON{
			MAC:      mac,
			Template: "vpn",
		}
		w := doSmart(t, s.handleSmartDHCPAddPolicy, http.MethodPost, pol)
		assert.Equal(t, http.StatusOK, w.Code, "body: %s", w.Body.String())

		st := decodeSmartStatus(t, doSmart(t, s.handleSmartDHCPStatus, http.MethodGet, nil))
		require.Len(t, st.Policies, 1)
		assert.Equal(t, mac, st.Policies[0].MAC)
		assert.Equal(t, "vpn", st.Policies[0].Template)
		assert.True(t, st.Policies[0].Active)
	})

	t.Run("create_duplicate_mac_rejected", func(t *testing.T) {
		pol := &smartDHCPPolicyJSON{
			MAC:      mac,
			Template: "home",
		}
		w := doSmart(t, s.handleSmartDHCPAddPolicy, http.MethodPost, pol)
		assert.Equal(t, http.StatusBadRequest, w.Code, "body: %s", w.Body.String())
	})

	t.Run("delete_template_referenced_by_policy_rejected", func(t *testing.T) {
		r := mustSmartReq(t, http.MethodDelete, nil)
		r.SetPathValue("id", "vpn")
		w := httptest.NewRecorder()
		s.handleSmartDHCPDeleteTemplate(w, r)
		assert.Equal(t, http.StatusBadRequest, w.Code, "body: %s", w.Body.String())
	})

	t.Run("delete", func(t *testing.T) {
		r := mustSmartReq(t, http.MethodDelete, nil)
		r.SetPathValue("mac", mac)
		w := httptest.NewRecorder()
		s.handleSmartDHCPDeletePolicy(w, r)
		assert.Equal(t, http.StatusOK, w.Code, "body: %s", w.Body.String())

		st := decodeSmartStatus(t, doSmart(t, s.handleSmartDHCPStatus, http.MethodGet, nil))
		assert.Empty(t, st.Policies)
	})

	t.Run("delete_unknown", func(t *testing.T) {
		r := mustSmartReq(t, http.MethodDelete, nil)
		r.SetPathValue("mac", "cc:cc:cc:cc:cc:cc")
		w := httptest.NewRecorder()
		s.handleSmartDHCPDeletePolicy(w, r)
		assert.Equal(t, http.StatusBadRequest, w.Code, "body: %s", w.Body.String())
	})
}

// TestServer_handleSmartPolicy_becomesOrphan verifies that removing a DHCP
// Reservation turns its policy into an orphan reported by the status endpoint.
func TestServer_handleSmartPolicy_becomesOrphan(t *testing.T) {
	mac := "aa:aa:aa:aa:aa:aa"

	s := smartSrvForHTTP(t, smartdhcp.Config{
		Enabled:         true,
		DefaultTemplate: "home",
		Templates: []smartdhcp.ClientTemplate{{
			ID:             "home",
			DNSServers:     []netip.Addr{netip.MustParseAddr("192.168.1.1")},
			DefaultGateway: netip.MustParseAddr("192.168.1.1"),
			LeaseDuration:  60 * time.Second,
		}, {
			ID:             "vpn",
			DNSServers:     []netip.Addr{netip.MustParseAddr("10.0.0.53")},
			DefaultGateway: netip.MustParseAddr("10.0.0.1"),
			LeaseDuration:  300 * time.Second,
		}},
	})

	staticLease := &leaseStatic{
		HWAddr:   mac,
		IP:       netip.MustParseAddr("192.168.10.10"),
		Hostname: "device",
	}
	require.Equal(t, http.StatusOK, handleLease(t, staticLease, s.handleDHCPAddStaticLease).Code)

	pol := &smartDHCPPolicyJSON{MAC: mac, Template: "vpn"}
	require.Equal(t, http.StatusOK, doSmart(t, s.handleSmartDHCPAddPolicy, http.MethodPost, pol).Code)

	// Remove the reservation; the policy becomes an orphan.
	require.Equal(t, http.StatusOK, handleLease(t, staticLease, s.handleDHCPRemoveStaticLease).Code)

	st := decodeSmartStatus(t, doSmart(t, s.handleSmartDHCPStatus, http.MethodGet, nil))
	require.Len(t, st.OrphanPolicies, 1)
	assert.Equal(t, mac, st.OrphanPolicies[0].MAC)
	assert.False(t, st.OrphanPolicies[0].Active)
	assert.Empty(t, st.Policies)
}

// TestServer_handleDHCPStatus_includesSmart verifies that the existing
// /control/dhcp/status response now carries the smart subtree.
func TestServer_handleDHCPStatus_includesSmart(t *testing.T) {
	s := smartSrvForHTTP(t, *smartConfForTest())

	w := doSmart(t, s.handleDHCPStatus, http.MethodGet, nil)
	require.Equal(t, http.StatusOK, w.Code, "body: %s", w.Body.String())

	var resp struct {
		Smart *smartDHCPStatusJSON `json:"smart"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.NotNil(t, resp.Smart)
	assert.True(t, resp.Smart.Enabled)
	assert.True(t, resp.Smart.Valid)
	assert.Equal(t, "home", resp.Smart.DefaultTemplate)
}
