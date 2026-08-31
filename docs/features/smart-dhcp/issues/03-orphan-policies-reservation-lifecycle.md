Status: ready-for-agent

# 03: Rebuild policies on reservation changes and detect Orphan Policies

**What to build:** The Smart DHCP Manager rebuilds the active policy set when DHCP Reservations are loaded, added, updated, or removed. A Device DHCP Policy whose matching DHCP Reservation no longer exists becomes an Orphan Policy and is not applied; the UI distinguishes Orphan Policies and allows an administrator to delete them.

**Blocked by:** 02 — Add a Device DHCP Policy per MAC.

- [ ] Adding, updating, or removing a DHCP Reservation causes the Smart DHCP Manager to rebuild and subsequent DISCOVER/REQUEST messages use the updated policy set.
- [ ] A policy whose MAC no longer has a matching DHCP Reservation is marked as an Orphan Policy and does not affect OFFER/ACK.
- [ ] The UI shows Orphan Policies separately and lets the administrator delete them.
- [ ] Smart DHCP falls back to the Default Template or global behavior if the rebuilt state is invalid.

## Comments
