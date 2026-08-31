package smartdhcp_test

import (
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/AdguardTeam/AdGuardHome/internal/smartdhcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// validTemplate returns a minimal valid DHCP Client Template for tests.
func validTemplate(id string) smartdhcp.ClientTemplate {
	return smartdhcp.ClientTemplate{
		ID:             smartdhcp.TemplateID(id),
		DNSServers:     []netip.Addr{netip.MustParseAddr("192.168.1.1")},
		DefaultGateway: netip.MustParseAddr("192.168.1.1"),
		LeaseDuration:  60 * time.Second,
	}
}

// validEnabledConfig returns a minimal enabled Smart DHCP configuration with a
// single "home" template set as the default.
func validEnabledConfig() *smartdhcp.Config {
	return &smartdhcp.Config{
		Enabled:         true,
		DefaultTemplate: "home",
		Templates:       []smartdhcp.ClientTemplate{validTemplate("home")},
	}
}

func mustMAC(t *testing.T, s string) net.HardwareAddr {
	t.Helper()
	mac, err := net.ParseMAC(s)
	require.NoError(t, err)
	return mac
}

// TestNew_disabled verifies that a disabled configuration produces a manager
// that never resolves and reports no error.
func TestNew_disabled(t *testing.T) {
	c := &smartdhcp.Config{Enabled: false}

	m, report, err := smartdhcp.New(c, nil)
	require.NoError(t, err)
	require.NotNil(t, m)
	assert.Empty(t, report.OrphanPolicies)

	_, ok := m.Resolve(mustMAC(t, "aa:bb:cc:dd:ee:ff"))
	assert.False(t, ok)
}

// TestNew_nilConfig verifies that a nil configuration is rejected.
func TestNew_nilConfig(t *testing.T) {
	_, _, err := smartdhcp.New(nil, nil)
	assert.Error(t, err)
}

// TestResolve_unmappedReceivesDefault verifies that a MAC without an active
// Device DHCP Policy receives the Default DHCP Client Template.
func TestResolve_unmappedReceivesDefault(t *testing.T) {
	c := validEnabledConfig()
	c.Templates = append(c.Templates, validTemplate("vpn"))

	m, _, err := smartdhcp.New(c, nil)
	require.NoError(t, err)

	res, ok := m.Resolve(mustMAC(t, "11:22:33:44:55:66"))
	require.True(t, ok)

	home := validTemplate("home")
	assert.Equal(t, home.DefaultGateway, res.DefaultGateway)
	assert.Equal(t, home.DNSServers, res.DNSServers)
	assert.Equal(t, home.LeaseDuration, res.LeaseDuration)
}

// TestResolve_policySelectsTemplate verifies that a MAC with an active Device
// DHCP Policy receives the policy's referenced template.
func TestResolve_policySelectsTemplate(t *testing.T) {
	mac := "aa:bb:cc:dd:ee:ff"

	c := validEnabledConfig()
	c.Templates = append(c.Templates, validTemplate("vpn"))
	c.Policies = []smartdhcp.DeviceDHCPPolicy{{
		MAC:      mac,
		Template: "vpn",
	}}

	m, _, err := smartdhcp.New(c, []net.HardwareAddr{mustMAC(t, mac)})
	require.NoError(t, err)

	res, ok := m.Resolve(mustMAC(t, mac))
	require.True(t, ok)

	vpn := validTemplate("vpn")
	assert.Equal(t, vpn.DefaultGateway, res.DefaultGateway)
	assert.Equal(t, vpn.DNSServers, res.DNSServers)
	assert.Equal(t, vpn.LeaseDuration, res.LeaseDuration)
}

// TestResolve_equivalentMACSpellings verifies that different spellings of the
// same MAC address resolve to the same policy.
func TestResolve_equivalentMACSpellings(t *testing.T) {
	mac := "AA:BB:CC:DD:EE:FF"

	c := validEnabledConfig()
	c.Templates = append(c.Templates, validTemplate("vpn"))
	c.Policies = []smartdhcp.DeviceDHCPPolicy{{
		MAC:      mac,
		Template: "vpn",
	}}

	m, _, err := smartdhcp.New(c, []net.HardwareAddr{mustMAC(t, "aa:bb:cc:dd:ee:ff")})
	require.NoError(t, err)

	for _, spelling := range []string{"aa:bb:cc:dd:ee:ff", "AA:BB:CC:DD:EE:FF", "aabb.ccdd.eeff"} {
		res, ok := m.Resolve(mustMAC(t, spelling))
		require.True(t, ok, spelling)

		vpn := validTemplate("vpn")
		assert.Equal(t, vpn.DefaultGateway, res.DefaultGateway, spelling)
	}
}

// TestResolve_returnedDNSSliceIsCopy verifies that mutating the returned DNS
// slice does not affect subsequent resolutions.
func TestResolve_returnedDNSSliceIsCopy(t *testing.T) {
	c := validEnabledConfig()

	m, _, err := smartdhcp.New(c, nil)
	require.NoError(t, err)

	res, ok := m.Resolve(mustMAC(t, "11:22:33:44:55:66"))
	require.True(t, ok)

	res.DNSServers[0] = netip.MustParseAddr("10.0.0.1")

	res2, ok := m.Resolve(mustMAC(t, "22:33:44:55:66:77"))
	require.True(t, ok)
	assert.Equal(t, netip.MustParseAddr("192.168.1.1"), res2.DNSServers[0])
}

// TestNew_orphanPolicyExcluded verifies that a policy whose MAC has no matching
// DHCP Reservation is reported as an orphan and is not applied.
func TestNew_orphanPolicyExcluded(t *testing.T) {
	orphanMAC := "aa:bb:cc:dd:ee:ff"
	reservedMAC := "11:22:33:44:55:66"

	c := validEnabledConfig()
	c.Templates = append(c.Templates, validTemplate("vpn"))
	c.Policies = []smartdhcp.DeviceDHCPPolicy{{
		MAC:      orphanMAC,
		Template: "vpn",
	}, {
		MAC:      reservedMAC,
		Template: "vpn",
	}}

	m, report, err := smartdhcp.New(c, []net.HardwareAddr{mustMAC(t, reservedMAC)})
	require.NoError(t, err)
	require.Len(t, report.OrphanPolicies, 1)
	assert.Equal(t, orphanMAC, report.OrphanPolicies[0].MAC)

	// The orphan MAC falls back to the default template, not "vpn".
	res, ok := m.Resolve(mustMAC(t, orphanMAC))
	require.True(t, ok)
	assert.Equal(t, validTemplate("home").DefaultGateway, res.DefaultGateway)
}

// TestNew_validationErrors covers the semantic validation failures that must
// disable Smart DHCP.
func TestNew_validationErrors(t *testing.T) {
	t.Run("empty_template_id", func(t *testing.T) {
		c := validEnabledConfig()
		c.Templates[0].ID = ""
		_, _, err := smartdhcp.New(c, nil)
		assert.Error(t, err)
	})

	t.Run("duplicate_template_id", func(t *testing.T) {
		c := validEnabledConfig()
		c.Templates = append(c.Templates, validTemplate("home"))
		_, _, err := smartdhcp.New(c, nil)
		assert.Error(t, err)
	})

	t.Run("missing_default_template", func(t *testing.T) {
		c := validEnabledConfig()
		c.DefaultTemplate = "absent"
		_, _, err := smartdhcp.New(c, nil)
		assert.Error(t, err)
	})

	t.Run("empty_default_template", func(t *testing.T) {
		c := validEnabledConfig()
		c.DefaultTemplate = ""
		_, _, err := smartdhcp.New(c, nil)
		assert.Error(t, err)
	})

	t.Run("empty_dns_servers", func(t *testing.T) {
		c := validEnabledConfig()
		c.Templates[0].DNSServers = nil
		_, _, err := smartdhcp.New(c, nil)
		assert.Error(t, err)
	})

	t.Run("duplicate_dns_servers", func(t *testing.T) {
		c := validEnabledConfig()
		c.Templates[0].DNSServers = []netip.Addr{
			netip.MustParseAddr("192.168.1.1"),
			netip.MustParseAddr("192.168.1.1"),
		}
		_, _, err := smartdhcp.New(c, nil)
		assert.Error(t, err)
	})

	t.Run("non_ipv4_gateway", func(t *testing.T) {
		c := validEnabledConfig()
		c.Templates[0].DefaultGateway = netip.MustParseAddr("::1")
		_, _, err := smartdhcp.New(c, nil)
		assert.Error(t, err)
	})

	t.Run("non_ipv4_dns", func(t *testing.T) {
		c := validEnabledConfig()
		c.Templates[0].DNSServers = []netip.Addr{netip.MustParseAddr("::1")}
		_, _, err := smartdhcp.New(c, nil)
		assert.Error(t, err)
	})

	t.Run("zero_lease_duration", func(t *testing.T) {
		c := validEnabledConfig()
		c.Templates[0].LeaseDuration = 0
		_, _, err := smartdhcp.New(c, nil)
		assert.Error(t, err)
	})

	t.Run("fractional_lease_duration", func(t *testing.T) {
		c := validEnabledConfig()
		c.Templates[0].LeaseDuration = 500 * time.Millisecond
		_, _, err := smartdhcp.New(c, nil)
		assert.Error(t, err)
	})

	t.Run("invalid_policy_mac", func(t *testing.T) {
		c := validEnabledConfig()
		c.Policies = []smartdhcp.DeviceDHCPPolicy{{MAC: "not-a-mac", Template: "home"}}
		_, _, err := smartdhcp.New(c, nil)
		assert.Error(t, err)
	})

	t.Run("unknown_policy_template", func(t *testing.T) {
		c := validEnabledConfig()
		c.Policies = []smartdhcp.DeviceDHCPPolicy{{
			MAC:      "aa:bb:cc:dd:ee:ff",
			Template: "absent",
		}}
		_, _, err := smartdhcp.New(c, []net.HardwareAddr{mustMAC(t, "aa:bb:cc:dd:ee:ff")})
		assert.Error(t, err)
	})

	t.Run("duplicate_policy_mac", func(t *testing.T) {
		mac := "aa:bb:cc:dd:ee:ff"
		c := validEnabledConfig()
		c.Policies = []smartdhcp.DeviceDHCPPolicy{{
			MAC: mac, Template: "home",
		}, {
			MAC: mac, Template: "home",
		}}
		_, _, err := smartdhcp.New(c, []net.HardwareAddr{mustMAC(t, mac)})
		assert.Error(t, err)
	})
}
