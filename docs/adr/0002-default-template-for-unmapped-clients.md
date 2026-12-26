---
status: superseded by 0003
---

# Default DHCP Client Template covers all unmapped MACs

When Smart DHCP is enabled and the configuration is valid, any client whose MAC is not mapped by a Device DHCP Policy—including clients without a DHCP Reservation—receives the Default DHCP Client Template. If Smart DHCP is disabled or invalid, the system falls back to the existing global DHCP behavior.

This decision allows an administrator to turn on Smart DHCP and immediately get a consistent network configuration without first creating a policy for every device. The trade-off is that enabling the feature changes the behavior of all unconfigured clients, so it cannot easily be changed to opt-in later without affecting existing deployments.
