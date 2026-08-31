Status: deferred

# 04: Apply Smart DHCP in the replacement DHCP service

**What to build:** The same Smart DHCP Manager, DHCP Client Templates, and Device DHCP Policies are reused by the replacement DHCP service through a thin adapter, so its OFFER and ACK messages also apply the correct DNS Server Override, Gateway, and Lease Duration for mapped and unmapped MACs.

**Blocked by:** 03 — Rebuild policies on reservation changes and detect Orphan Policies.

- [ ] DISCOVER/REQUEST handled by the replacement DHCP service return OFFER/ACK with the correct DNS, gateway, and lease values for both mapped and unmapped MACs.
- [ ] The adapter keeps the Smart DHCP module isolated; the module does not import the replacement DHCP service package.
- [ ] Existing replacement DHCP service tests continue to pass.

## Comments

Deferred out of Phase 1. End-to-end delivery for the current `internal/dhcpd` implementation is the priority; this adapter can be activated when `internal/dhcpsvc` becomes the production DHCP service.
