//go:build darwin || freebsd || linux || openbsd

package dhcpd

import (
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/AdguardTeam/AdGuardHome/internal/smartdhcp"
	"github.com/insomniacslk/dhcp/dhcpv4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// smartConfForTest returns an enabled Smart DHCP configuration with a "home"
// and a "vpn" template.
func smartConfForTest() *smartdhcp.Config {
	return &smartdhcp.Config{
		Enabled: true,
		Templates: []smartdhcp.ClientTemplate{{
			ID:             "home",
			DNSServers:     []netip.Addr{netip.MustParseAddr("192.168.30.1")},
			DefaultGateway: netip.MustParseAddr("192.168.30.1"),
			LeaseDuration:  120 * time.Second,
		}, {
			ID:             "vpn",
			DNSServers:     []netip.Addr{netip.MustParseAddr("10.0.0.53")},
			DefaultGateway: netip.MustParseAddr("10.0.0.1"),
			LeaseDuration:  300 * time.Second,
		}},
	}
}

// smartSrv prepares a *v4Server with the given Smart DHCP configuration.  The
// manager is built during creation.
func smartSrv(t *testing.T, smart *smartdhcp.Config) (s *v4Server) {
	t.Helper()

	conf := defaultV4ServerConf()
	s, err := newV4Server(conf, smart)
	require.NoError(t, err)

	return s
}

// assertSmartOptions asserts that resp carries the Smart DHCP Resolution values
// for Options 3, 6, and 51, each exactly once, and that an unrelated option
// (subnet mask) is preserved.
func assertSmartOptions(
	t *testing.T,
	resp *dhcpv4.DHCPv4,
	gateway netip.Addr,
	dns []netip.Addr,
	lease time.Duration,
) {
	t.Helper()

	router := resp.Router()
	require.Len(t, router, 1)
	assert.True(t, router[0].Equal(gateway.AsSlice()), "gateway option 3")

	dnsResp := resp.DNS()
	require.Len(t, dnsResp, len(dns))
	for i, want := range dns {
		assert.True(t, dnsResp[i].Equal(want.AsSlice()), "dns option 6 %d", i)
	}

	assert.Equal(t, lease, resp.IPAddressLeaseTime(-1), "lease option 51")

	// The subnet mask is an unrelated global option and must remain unchanged.
	ones, _ := resp.SubnetMask().Size()
	assert.Equal(t, 24, ones, "subnet mask preserved")
}

// assertGlobalOptions asserts that resp carries the global DHCPv4 gateway and
// lease duration.
func assertGlobalOptions(t *testing.T, s *v4Server, resp *dhcpv4.DHCPv4) {
	t.Helper()

	router := resp.Router()
	require.Len(t, router, 1)
	assert.True(t, router[0].Equal(DefaultGatewayIP.AsSlice()))

	assert.Equal(t, s.conf.leaseTime, resp.IPAddressLeaseTime(-1))
}

// TestV4SmartDHCP_unmappedKeepsGlobal verifies that a MAC without a Device
// DHCP Policy receives the global DHCP options in both OFFER and ACK.
func TestV4SmartDHCP_unmappedKeepsGlobal(t *testing.T) {
	s := smartSrv(t, smartConfForTest())

	mac := net.HardwareAddr{0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA}

	req, err := dhcpv4.NewDiscovery(mac)
	require.NoError(t, err)

	resp, err := dhcpv4.NewReplyFromRequest(req)
	require.NoError(t, err)

	require.Equal(t, 1, s.handle(req, resp))
	require.Equal(t, dhcpv4.MessageTypeOffer, resp.MessageType())

	assertGlobalOptions(t, s, resp)

	// ACK path.
	req, err = dhcpv4.NewRequestFromOffer(resp)
	require.NoError(t, err)

	resp, err = dhcpv4.NewReplyFromRequest(req)
	require.NoError(t, err)

	require.Equal(t, 1, s.handle(req, resp))
	require.Equal(t, dhcpv4.MessageTypeAck, resp.MessageType())

	assertGlobalOptions(t, s, resp)
}

// TestV4SmartDHCP_policyTemplateApplied verifies that a MAC with a Device DHCP
// Policy receives the policy's template values, with or without a DHCP
// Reservation.
func TestV4SmartDHCP_policyTemplateApplied(t *testing.T) {
	mac := net.HardwareAddr{0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA}

	smart := smartConfForTest()
	smart.Policies = []smartdhcp.DeviceDHCPPolicy{{
		MAC:      mac.String(),
		Template: "vpn",
	}}

	s := smartSrv(t, smart)

	req, err := dhcpv4.NewDiscovery(mac)
	require.NoError(t, err)

	resp, err := dhcpv4.NewReplyFromRequest(req)
	require.NoError(t, err)

	require.Equal(t, 1, s.handle(req, resp))

	assertSmartOptions(t, resp,
		netip.MustParseAddr("10.0.0.1"),
		[]netip.Addr{netip.MustParseAddr("10.0.0.53")},
		300*time.Second,
	)

	req, err = dhcpv4.NewRequestFromOffer(resp)
	require.NoError(t, err)
	resp, err = dhcpv4.NewReplyFromRequest(req)
	require.NoError(t, err)
	require.Equal(t, 1, s.handle(req, resp))
	require.Equal(t, dhcpv4.MessageTypeAck, resp.MessageType())
	assertSmartOptions(t, resp,
		netip.MustParseAddr("10.0.0.1"),
		[]netip.Addr{netip.MustParseAddr("10.0.0.53")},
		300*time.Second,
	)
	leases := s.GetLeases(LeasesDynamic)
	require.Len(t, leases, 1)
	assert.WithinDuration(t, time.Now().Add(300*time.Second), leases[0].Expiry, 2*time.Second)
}

// TestV4SmartDHCP_disabledPreservesGlobal verifies that a disabled Smart DHCP
// configuration leaves global DHCP OFFER/ACK options unchanged.
func TestV4SmartDHCP_disabledPreservesGlobal(t *testing.T) {
	smart := smartConfForTest()
	smart.Enabled = false

	s := smartSrv(t, smart)

	mac := net.HardwareAddr{0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA}

	req, err := dhcpv4.NewDiscovery(mac)
	require.NoError(t, err)

	resp, err := dhcpv4.NewReplyFromRequest(req)
	require.NoError(t, err)

	require.Equal(t, 1, s.handle(req, resp))

	assertGlobalOptions(t, s, resp)
}

// TestV4SmartDHCP_invalidPreservesGlobal verifies that a semantically invalid
// Smart DHCP subtree is not installed and global DHCP behavior is preserved.
func TestV4SmartDHCP_invalidPreservesGlobal(t *testing.T) {
	smart := smartConfForTest()
	smart.Policies = []smartdhcp.DeviceDHCPPolicy{{
		MAC:      "aa:aa:aa:aa:aa:aa",
		Template: "absent", // references a non-existent template
	}}

	s := smartSrv(t, smart)

	// The invalid manager must not have been installed.
	assert.Nil(t, s.smartManager.Load())

	mac := net.HardwareAddr{0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA}

	req, err := dhcpv4.NewDiscovery(mac)
	require.NoError(t, err)

	resp, err := dhcpv4.NewReplyFromRequest(req)
	require.NoError(t, err)

	require.Equal(t, 1, s.handle(req, resp))

	assertGlobalOptions(t, s, resp)
}

// TestV4SmartDHCP_nakNotModified verifies that a NAK response does not get
// Smart DHCP options applied, even when updateOptions is called directly.
func TestV4SmartDHCP_nakNotModified(t *testing.T) {
	mac := net.HardwareAddr{0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA}

	smart := smartConfForTest()
	smart.Policies = []smartdhcp.DeviceDHCPPolicy{{
		MAC:      mac.String(),
		Template: "vpn",
	}}

	s := smartSrv(t, smart)

	req, err := dhcpv4.NewDiscovery(mac)
	require.NoError(t, err)

	resp, err := dhcpv4.NewReplyFromRequest(req)
	require.NoError(t, err)

	// Simulate the NAK path: set the message type to NAK before updateOptions.
	resp.UpdateOption(dhcpv4.OptMessageType(dhcpv4.MessageTypeNak))

	s.updateOptions(req, resp)

	assert.Equal(t, dhcpv4.MessageTypeNak, resp.MessageType())
	// A NAK must not carry the Smart DHCP values.
	for _, r := range resp.Router() {
		assert.False(t, r.Equal(netip.MustParseAddr("10.0.0.1").AsSlice()))
	}
	assert.NotEqual(t, 300*time.Second, resp.IPAddressLeaseTime(-1))
}
