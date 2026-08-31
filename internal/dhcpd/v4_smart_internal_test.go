//go:build darwin || freebsd || linux || openbsd

package dhcpd

import (
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/AdguardTeam/AdGuardHome/internal/dhcpsvc"
	"github.com/AdguardTeam/AdGuardHome/internal/smartdhcp"
	"github.com/insomniacslk/dhcp/dhcpv4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// smartConfForTest returns an enabled Smart DHCP configuration with a "home"
// default template and a "vpn" template.
func smartConfForTest() *smartdhcp.Config {
	return &smartdhcp.Config{
		Enabled:         true,
		DefaultTemplate: "home",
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

// smartSrv prepares a *v4Server with the given Smart DHCP configuration and
// rebuilds its manager against the current static reservations.
func smartSrv(t *testing.T, smart *smartdhcp.Config) (s *v4Server) {
	t.Helper()

	conf := defaultV4ServerConf()
	s, err := newV4Server(conf, smart)
	require.NoError(t, err)

	s.leasesLock.Lock()
	defer s.leasesLock.Unlock()
	s.rebuildSmartManager()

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

// TestV4SmartDHCP_defaultTemplateApplied verifies that an unmapped MAC receives
// the Default DHCP Client Template's DNS, gateway, and lease values in both
// OFFER and ACK, and that each replaced option appears exactly once.
func TestV4SmartDHCP_defaultTemplateApplied(t *testing.T) {
	s := smartSrv(t, smartConfForTest())

	mac := net.HardwareAddr{0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA}

	req, err := dhcpv4.NewDiscovery(mac)
	require.NoError(t, err)

	resp, err := dhcpv4.NewReplyFromRequest(req)
	require.NoError(t, err)

	require.Equal(t, 1, s.handle(req, resp))
	require.Equal(t, dhcpv4.MessageTypeOffer, resp.MessageType())

	assertSmartOptions(t, resp,
		netip.MustParseAddr("192.168.30.1"),
		[]netip.Addr{netip.MustParseAddr("192.168.30.1")},
		120*time.Second,
	)

	// ACK path.
	req, err = dhcpv4.NewRequestFromOffer(resp)
	require.NoError(t, err)

	resp, err = dhcpv4.NewReplyFromRequest(req)
	require.NoError(t, err)

	require.Equal(t, 1, s.handle(req, resp))
	require.Equal(t, dhcpv4.MessageTypeAck, resp.MessageType())

	assertSmartOptions(t, resp,
		netip.MustParseAddr("192.168.30.1"),
		[]netip.Addr{netip.MustParseAddr("192.168.30.1")},
		120*time.Second,
	)
}

// TestV4SmartDHCP_policyTemplateApplied verifies that a MAC with an active
// Device DHCP Policy receives the policy's template values.
func TestV4SmartDHCP_policyTemplateApplied(t *testing.T) {
	mac := net.HardwareAddr{0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA}

	smart := smartConfForTest()
	smart.Policies = []smartdhcp.DeviceDHCPPolicy{{
		MAC:      mac.String(),
		Template: "vpn",
	}}

	s := smartSrv(t, smart)

	// The policy requires a matching DHCP Reservation to be active.
	err := s.AddStaticLease(&dhcpsvc.Lease{
		HWAddr:   mac,
		IP:       netip.MustParseAddr("192.168.10.10"),
		IsStatic: true,
	})
	require.NoError(t, err)

	// Rebuild after the reservation change so the policy becomes active.
	s.leasesLock.Lock()
	s.rebuildSmartManager()
	s.leasesLock.Unlock()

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

	// Global gateway is the default config gateway.
	router := resp.Router()
	require.Len(t, router, 1)
	assert.True(t, router[0].Equal(DefaultGatewayIP.AsSlice()))

	// Global lease duration is the default config lease time.
	assert.Equal(t, s.conf.leaseTime, resp.IPAddressLeaseTime(-1))
}

// TestV4SmartDHCP_invalidPreservesGlobal verifies that a semantically invalid
// Smart DHCP subtree is not installed and global DHCP behavior is preserved.
func TestV4SmartDHCP_invalidPreservesGlobal(t *testing.T) {
	smart := smartConfForTest()
	smart.DefaultTemplate = "absent" // references a non-existent template

	s := smartSrv(t, smart)

	// The invalid manager must not have been installed.
	assert.Nil(t, s.smartManager.Load())

	mac := net.HardwareAddr{0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA}

	req, err := dhcpv4.NewDiscovery(mac)
	require.NoError(t, err)

	resp, err := dhcpv4.NewReplyFromRequest(req)
	require.NoError(t, err)

	require.Equal(t, 1, s.handle(req, resp))

	router := resp.Router()
	require.Len(t, router, 1)
	assert.True(t, router[0].Equal(DefaultGatewayIP.AsSlice()))
}

// TestV4SmartDHCP_nakNotModified verifies that a NAK response does not get
// Smart DHCP options applied, even when updateOptions is called directly.
func TestV4SmartDHCP_nakNotModified(t *testing.T) {
	s := smartSrv(t, smartConfForTest())

	mac := net.HardwareAddr{0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA}

	req, err := dhcpv4.NewDiscovery(mac)
	require.NoError(t, err)

	resp, err := dhcpv4.NewReplyFromRequest(req)
	require.NoError(t, err)

	// Simulate the NAK path: set the message type to NAK before updateOptions.
	resp.UpdateOption(dhcpv4.OptMessageType(dhcpv4.MessageTypeNak))

	s.updateOptions(req, resp)

	assert.Equal(t, dhcpv4.MessageTypeNak, resp.MessageType())
	// A NAK must not carry the Smart DHCP gateway; the global gateway may be
	// present, but the smart one (192.168.30.1) must not.
	for _, r := range resp.Router() {
		assert.False(t, r.Equal(netip.MustParseAddr("192.168.30.1").AsSlice()))
	}
	assert.NotEqual(t, 120*time.Second, resp.IPAddressLeaseTime(-1))
}

// TestV4SmartDHCP_orphanPolicyFallsBack verifies that a policy whose MAC has
// no matching DHCP Reservation is not applied and the MAC receives the default
// template.
func TestV4SmartDHCP_orphanPolicyFallsBack(t *testing.T) {
	orphanMAC := net.HardwareAddr{0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA}

	smart := smartConfForTest()
	smart.Policies = []smartdhcp.DeviceDHCPPolicy{{
		MAC:      orphanMAC.String(),
		Template: "vpn",
	}}

	s := smartSrv(t, smart)

	req, err := dhcpv4.NewDiscovery(orphanMAC)
	require.NoError(t, err)

	resp, err := dhcpv4.NewReplyFromRequest(req)
	require.NoError(t, err)

	require.Equal(t, 1, s.handle(req, resp))

	// The orphan MAC receives the default "home" template, not "vpn".
	assertSmartOptions(t, resp,
		netip.MustParseAddr("192.168.30.1"),
		[]netip.Addr{netip.MustParseAddr("192.168.30.1")},
		120*time.Second,
	)
}

// TestV4SmartDHCP_reservationLifecycle verifies that adding a DHCP Reservation
// activates its Device DHCP Policy and removing it makes the policy an orphan
// that falls back to the default template.
func TestV4SmartDHCP_reservationLifecycle(t *testing.T) {
	mac := net.HardwareAddr{0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA}
	reservation := &dhcpsvc.Lease{
		HWAddr:   mac,
		IP:       netip.MustParseAddr("192.168.10.10"),
		IsStatic: true,
	}

	smart := smartConfForTest()
	smart.Policies = []smartdhcp.DeviceDHCPPolicy{{
		MAC:      mac.String(),
		Template: "vpn",
	}}

	s := smartSrv(t, smart)

	sendDiscover := func(t *testing.T) *dhcpv4.DHCPv4 {
		t.Helper()
		req, err := dhcpv4.NewDiscovery(mac)
		require.NoError(t, err)

		resp, err := dhcpv4.NewReplyFromRequest(req)
		require.NoError(t, err)

		require.Equal(t, 1, s.handle(req, resp))

		return resp
	}

	t.Run("orphan_before_reservation", func(t *testing.T) {
		// No reservation yet: the policy is an orphan, default template applies.
		assertSmartOptions(t, sendDiscover(t),
			netip.MustParseAddr("192.168.30.1"),
			[]netip.Addr{netip.MustParseAddr("192.168.30.1")},
			120*time.Second,
		)
	})

	require.NoError(t, s.AddStaticLease(reservation))

	t.Run("active_after_reservation", func(t *testing.T) {
		// The reservation activates the policy; the vpn template applies.
		assertSmartOptions(t, sendDiscover(t),
			netip.MustParseAddr("10.0.0.1"),
			[]netip.Addr{netip.MustParseAddr("10.0.0.53")},
			300*time.Second,
		)
	})

	require.NoError(t, s.RemoveStaticLease(reservation))

	t.Run("orphan_after_removal", func(t *testing.T) {
		// The reservation is gone: the policy is an orphan again.
		assertSmartOptions(t, sendDiscover(t),
			netip.MustParseAddr("192.168.30.1"),
			[]netip.Addr{netip.MustParseAddr("192.168.30.1")},
			120*time.Second,
		)
	})
}
