---
status: accepted
---

# Keep Smart DHCP out of the data plane

Smart DHCP selects client network settings only by advertising DHCP options. It
will not forward user traffic, perform NAT, enable IP forwarding, or modify the
host routing table. Clients continue to send user traffic directly to the
default gateway advertised by DHCP.

This decision applies to Phase 1 DHCP Client Templates and to any separately
accepted future extension. A template is therefore a control-plane value, not
a route managed by AdGuard Home.
