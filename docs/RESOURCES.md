# Resources

## Primary project documents

- **`./MISSION.md`** — mission and scope; product boundary and constraints.
- **`./CONTEXT.md`** — domain glossary and canonical Smart DHCP terms.
- **`./smart-dhcp-requirements.md`** — Phase 1 behavior and acceptance
  criteria.
- **`./smart-dhcp-technical-design.md`** — module boundary, integration,
  and tests.
- **`./adr/0001-keep-smart-dhcp-out-of-the-data-plane.md`** — control-plane
  only invariant.
- **`../AGHTechDoc.md`** — upstream algorithms and APIs.
- **`../HACKING.md`** / **`../CONTRIBUTING.md`** — code style and test commands.
- **`../client_v2/AGENTS.md`** — frontend architecture and conventions.
- **`../internal/dhcpd/`** / **`../internal/dhcpsvc/`** — existing DHCP implementations.

## External resources

- [AdGuard Home Wiki](https://github.com/AdguardTeam/AdGuardHome/wiki) —
  installation, configuration, and use.
- [AdGuard Code Guidelines][adguard-guidelines] — Go and JavaScript
  conventions.
- [RFC 2131](https://datatracker.ietf.org/doc/html/rfc2131) — DHCPv4 protocol.
- [RFC 2132](https://datatracker.ietf.org/doc/html/rfc2132) — DHCP options
  including 3, 6, and 51.
- [insomniacslk/dhcp][dhcp-library] — DHCP library used by this project.

[adguard-guidelines]: https://github.com/AdguardTeam/CodeGuidelines
[dhcp-library]: https://github.com/insomniacslk/dhcp
