Status: done

# 02: Add a Device DHCP Policy per MAC

**What to build:** A network administrator can create, edit, list, and delete Device DHCP Policies that map a canonical MAC address to a DHCP Client Template. When a client with a mapped MAC sends a DISCOVER or REQUEST, the resulting OFFER or ACK uses the selected template's DNS Server Override, Gateway, and Lease Duration; any unmapped MAC continues to receive the Default DHCP Client Template.

**Blocked by:** 01 — Enable Smart DHCP with a Default DHCP Client Template.

- [x] A Device DHCP Policy for a specific MAC causes DISCOVER/REQUEST from that MAC to receive the policy's template values in OFFER/ACK.
- [x] A MAC without an active policy still receives the Default DHCP Client Template.
- [x] Invalid policy data (malformed MAC, unknown template ID, duplicate MAC) is rejected.

**HTTP handler and frontend UI CRUD for policies has moved to tickets #05 and #06.**

## Comments

Backend implementation completed in commit `dab1bcb6`.

**Updated 2026-08-31:** Per ADR 0003, policies no longer require a DHCP Reservation, and unmapped MACs keep the global DHCP settings instead of a default template.
