---
status: accepted
---

# Smart DHCP is per-device only; the global DHCP settings are the default

An unmapped MAC never receives a Smart DHCP template. A DHCPv4 client only
receives template Options 3, 6, and 51 when its MAC matches a Device DHCP
Policy; every other client keeps the existing global DHCP settings. There is
no Default DHCP Client Template, and Device DHCP Policies no longer require a
DHCP Reservation.

This supersedes [0002](0002-default-template-for-unmapped-clients.md), which
duplicated the global settings into a default template. That duplication
created a second source of truth: changing the global gateway silently left
unmapped clients—the majority of devices—on the old value until the default
template was updated too. Making Smart DHCP opt-in per device removes that
drift class, makes enabling the feature a zero-risk no-op for unmapped clients,
and deletes the orphan-policy machinery that existed only because policies
were gated on independently mutable DHCP Reservations.
