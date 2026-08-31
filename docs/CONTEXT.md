# Smart DHCP glossary

**DHCP Reservation**

A durable association between a device MAC address, an IPv4 address, and an
optional hostname.

*Avoid:* Static client, fixed client.

**DHCP Client Template**

A named, reusable set of DHCPv4 values: an ordered DNS server list, a static
default gateway, and a lease duration.

*Avoid:* Profile, group, client configuration.

**Default DHCP Client Template**

The one template selected for every client without an active Device DHCP
Policy when Smart DHCP is enabled.

*Avoid:* Default profile, default group.

**Device DHCP Policy**

A MAC-to-template mapping that selects a DHCP Client Template for a DHCP
Reservation. It is separate from the reservation and lease.

*Avoid:* Smart lease, client configuration.

**DNS Server Override**

The DNS server list from a selected DHCP Client Template, advertised through
DHCP Option 6 instead of the global DHCP DNS list.

*Avoid:* DNS Rewrite.

**Gateway**

An IPv4 next hop on the client's local network, advertised through DHCP
Option 3.

*Avoid:* Router server, route.

**Lease duration**

The selected DHCP Client Template's DHCPv4 lease lifetime, advertised through
DHCP Option 51.

*Avoid:* Lease time.

**DNS Rewrite**

An AdGuard Home rule that changes a DNS answer for a name. It is separate from
a DNS Server Override.

*Avoid:* DNS Server Override.
