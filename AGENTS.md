# AGENTS.md — AdGuardHome-SmartDHCP

This fork of [AdGuard Home](https://github.com/AdguardTeam/AdGuardHome) adds
**Smart DHCP**, a DHCPv4 feature for per-device DHCP Client Templates.

## Start here

- Mission and scope: `docs/MISSION.md`
- Domain glossary: `docs/CONTEXT.md`
- Product requirements: `docs/smart-dhcp-requirements.md`
- Technical design: `docs/smart-dhcp-technical-design.md`
- Architecture decision:
  `docs/adr/0001-keep-smart-dhcp-out-of-the-data-plane.md`
- Frontend conventions: `client_v2/AGENTS.md`

## Branch model

- Keep `master` free of fork-specific commits.
- Keep published Smart DHCP branches and tags intact for rollback.
- For each upgrade, branch from the current Smart DHCP release, then rebase
  its fork-only commits onto a verified upstream stable release tag on the new
  branch.  Resolve conflicts and run checks before publishing the new branch.
  Use a fork-specific version tag when releasing; never force-push an older
  published branch.  Each release history stays linear.
- `feature/*` branches contain focused changes.
- `docs/*` branches are optional documentation-only branches.

## Project structure

- `main.go` — binary entry point and embedded frontend.
- `internal/home` — global context, configuration, HTTP control handlers, and
  service startup.
- `internal/dhcpd` — current production DHCPv4 and DHCPv6 implementation.
- `internal/dhcpsvc` — replacement DHCP implementation in transition.
- `internal/smartdhcp` — isolated DHCP Client Template resolver.
- `internal/dnsforward` — DNS server and filtering.
- `client_v2/` — SolidJS and TypeScript frontend.
- `openapi/openapi.yaml` — HTTP contract used to generate the `client_v2` API.
- `docs/` — product, architecture, and decision documents.

## Build and test

- Full build: `make`
- Backend checks: `make go-check`
- Frontend checks: `make js-lint` or `pnpm --dir client_v2 run check`
- Markdown checks: `make md-lint`

## Smart DHCP rules

- **DHCPv4 only in Phase 1:** templates advertise DNS servers, a static default
  gateway, and lease duration.
- **Default semantics:** an unmapped MAC never receives a template; it keeps
  the existing global DHCP settings. Disabled or invalid Smart DHCP leaves
  existing global DHCP behavior unchanged. Enabling Smart DHCP changes nothing
  for devices without a Device DHCP Policy.
- **Separate policy table:** `dhcp.smart.policies` maps canonical MAC keys to
  template IDs. Do not add policy fields to `Lease` or `leases.json`.
- **No reservation coupling:** a Device DHCP Policy requires only a valid MAC
  and an existing template. DHCP Reservation changes must not trigger manager
  rebuilds or policy validation.
- **Deep module:** `internal/smartdhcp` owns validation, MAC canonicalization,
  indexing, and resolution. The DHCP packages own packet option application.
- **Small concrete boundary:** prefer `*smartdhcp.Manager`; do not add an
  exported interface unless a real consumer-owned seam requires one.
- **Option precedence:** apply template Options 3, 6, and 51 after
  `internal/dhcpd` has assembled global options, and only for OFFER and ACK.
- **No import cycles:** `internal/smartdhcp` must not import `internal/dhcpd` or
  `internal/dhcpsvc`.
- **Control plane only:** never forward traffic, enable forwarding or NAT, or
  modify host routing tables.
- **Startup errors:** semantic errors in a YAML-decodable Smart DHCP subtree
  disable Smart DHCP while global DHCP continues. Root YAML syntax or type
  errors follow the existing AdGuard Home startup failure.
- **Deferred scope:** automatic health probing and failover, Gateway Group
  state, DHCPv6, and FORCERENEW are not Phase 1 concepts. Do not design or
  implement them in Phase 1 documents or code.

## Domain language

Use the terms in `docs/CONTEXT.md`: DHCP Client Template, Device DHCP Policy,
DHCP Reservation, DNS Server Override, Gateway,
and lease duration. Avoid “profile”, “group”, and
“client configuration”
for these concepts.

## Guidelines for agents

- Read both DHCP implementations before changing DHCP integration; target
  `internal/dhcpd` first and keep the future adapter thin.
- Keep option-application logic in the DHCP package, not in
  `internal/smartdhcp`.
- Update `openapi/openapi.yaml` before regenerating `client_v2` API code.
- Run the relevant lint and tests after changes. This environment may not have a
  working Go toolchain; report that limitation rather than claiming Go tests
  passed.
- Never expose secrets or add routing, NAT, or forwarding behavior.

## Agent skills

### Issue tracker

Issues and specs live as local markdown under `docs/features/`. See `docs/agents/issue-tracker.md`.

### Triage labels

The five canonical triage roles use the default label strings. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `docs/CONTEXT.md` plus `docs/adr/`. See `docs/agents/domain.md`.
