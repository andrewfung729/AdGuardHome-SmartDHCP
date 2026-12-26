# Smart DHCP product requirements

- Status: Accepted Phase 1 specification
- Version: 1.1
- Last updated: 2026-08-31
- Domain language: [Smart DHCP context](./CONTEXT.md)
- Technical design: [Smart DHCP technical
  design](smart-dhcp-technical-design.md)
- Architecture decisions: [Keep Smart DHCP out of the data
  plane](adr/0001-keep-smart-dhcp-out-of-the-data-plane.md), [Smart DHCP is
  per-device only](adr/0003-smart-dhcp-is-per-device-only.md)

## Table of contents

- [Summary](#summary)
- [Scope](#scope)
- [Domain model](#domain-model)
- [Behavior and precedence](#behavior-and-precedence)
- [Functional requirements](#functional-requirements)
- [Administration](#administration)
- [Compatibility and failure behavior](#compatibility-and-failure-behavior)
- [Testing and acceptance](#testing-and-acceptance)
- [Future work](#future-work)

## Summary

Smart DHCP adds deterministic, per-device DHCPv4 option selection to AdGuard
Home. An administrator defines reusable DHCP Client Templates and assigns one
to a device MAC through a Device DHCP Policy. AdGuard Home advertises the
resulting DNS servers, default gateway, and lease duration; it does not forward
the device's traffic.

Devices without a policy keep the existing global DHCP settings. There is no
Default DHCP Client Template: the global DHCP IPv4 settings are the default,
so enabling Smart DHCP changes nothing for unmapped clients.

Phase 1 targets one IPv4 LAN and the existing DHCPv4 server. It is a
control-plane feature and must remain isolated enough to reuse from
`internal/dhcpsvc` when that implementation becomes production code.

## Scope

Phase 1 includes:

- DHCPv4 only.
- Named DHCP Client Templates with DNS servers (Option 6), a static default
  gateway (Option 3), and a lease duration (Option 51).
- A persisted MAC-to-template Device DHCP Policy table.
- Configuration and validation through the authenticated control API.
- A client UI for template administration and policy assignment.

Phase 1 explicitly does not include automatic health probing, automatic
failover or failback, a Gateway Group state machine, DHCPv6, or FORCERENEW.
Those are future ideas, not requirements of this product or its architecture.

## Domain model

### DHCP Client Template

A DHCP Client Template is a named, reusable set of three DHCPv4 values:

- `dns_servers`: one or more ordered IPv4 addresses for Option 6.
- `default_gateway`: one IPv4 address for Option 3.
- `lease_duration`: a positive duration, in seconds, for Option 51.

Template IDs are unique, non-empty identifiers. A template is complete: Phase
1 does not support per-field inheritance between templates.

### Device DHCP Policy

A Device DHCP Policy is a separate persisted record with:

- `mac`: a canonicalized client MAC address; and
- `template`: the ID of a DHCP Client Template.

A policy requires a valid MAC and an existing template. It does not require a
DHCP Reservation: the device identity for policy matching is the MAC address,
not a static IP. The policy table is not part of the lease record and does not
change the existing reservation payload. Removing a DHCP Reservation does not
affect any policy.

## Behavior and precedence

The existing DHCPv4 handler first assembles the global response, including its
implicit and explicitly configured options. Smart DHCP then runs only for
OFFER and ACK responses:

1. If Smart DHCP is disabled, invalid, unavailable, or the request MAC has no
   Device DHCP Policy, leave the global response unchanged.
1. Otherwise replace Option 3, Option 6, and Option 51 with the selected
   template values.
1. Leave every other global option unchanged.

The resulting precedence for these three option codes is:

1. The selected DHCP Client Template.
1. The existing global DHCP option value, including its implicit default.

A selected template always supplies all three values, so there is no
field-by-field fallback. The final response contains one value for each
selected option code. DISCOVER and REQUEST are inputs; Smart DHCP never alters
NAK responses or unrelated DHCP messages.

## Functional requirements

- **SD-FR-001 — Template set:** Support multiple uniquely identified DHCP
  Client Templates. Reject empty or duplicate IDs and invalid template values.
- **SD-FR-002 — Separate policy data:** Store Device DHCP Policies under
  `dhcp.smart.policies`. Do not change `Lease`, `leases.json`, or reservation
  payloads.
- **SD-FR-003 — MAC keys:** Parse and canonicalize MAC addresses. Equivalent
  spellings such as `AA-BB-CC-DD-EE-FF` and
  `aa:bb:cc:dd:ee:ff` identify one key; reject duplicates.
- **SD-FR-004 — Policy references:** Require an existing template. Reject
  invalid API requests, including unknown templates and duplicate MACs.
- **SD-FR-005 — Policy resolution:** A client whose MAC matches a policy
  receives that policy's template values for Options 3, 6, and 51.
- **SD-FR-006 — Option set:** Override only Options 3, 6, and 51. OFFER and
  ACK contain the selected values once; all other global options are unchanged.
- **SD-FR-007 — Ordering:** Apply Smart DHCP after implicit and explicit
  global options are assembled, so template values win.
- **SD-FR-008 — Message types:** Apply Smart DHCP only to DHCPv4 OFFER and
  ACK. Do not add device values to NAKs or unrelated responses.
- **SD-FR-009 — Disabled behavior:** With `dhcp.smart.enabled: false`,
  preserve the existing global options.
- **SD-FR-010 — Semantic invalidity:** A YAML-decodable but semantically
  invalid Smart DHCP subtree is marked unusable, global DHCP continues, and no
  partial manager is installed.
- **SD-FR-011 — Runtime atomicity:** A rejected semantic update leaves the
  previous valid templates, policies, and manager active. Persistence I/O
  follows the existing upstream configuration modifier and has no rollback
  guarantee.
- **SD-FR-012 — Lookup:** `Resolve` performs a bounded in-memory lookup with
  no network or packet I/O.

## Administration

### API

Smart DHCP uses separate authenticated endpoints so existing DHCP reservation
payloads remain backward compatible. The OpenAPI contract is the source of all
generated `client_v2` calls. The Phase 1 surface provides two operations:

- get the Smart DHCP configuration and validation status; and
- validate and install a complete configuration subtree.

The install operation validates the entire submitted configuration and
rejects it atomically; there are no per-item template or policy endpoints.
An API must return field-scoped validation errors for duplicate IDs, malformed
addresses or durations, unknown templates, and duplicate MACs. It must use
existing AdGuard Home authentication and error conventions. No endpoint may
modify a static lease as a side effect of a policy change. A semantically
rejected update must not replace the running manager.

### UI

The DHCP settings UI must provide:

- a list and editor for DHCP Client Templates;
- template fields for ordered DNS servers, default gateway, and lease
  duration; and
- policy assignment from the leases view or a clearly linked policy view.

The policy editor must show the effective template for devices with a policy.
It must not add a template field to the existing static lease CRUD request.

## Compatibility and failure behavior

- Smart DHCP is absent and disabled by default for existing configurations.
- Missing `dhcp.smart` configuration is equivalent to disabled Smart DHCP.
- A YAML-decodable but semantically invalid Smart DHCP subtree disables Smart
  DHCP and leaves ordinary DNS and DHCP running with global behavior.
- A YAML syntax or type error that aborts root `yaml.Unmarshal` follows the
  existing AdGuard Home startup failure; Smart DHCP cannot provide a fallback
  after root configuration loading fails.
- Semantic validation and runtime installation are all-or-nothing. The
  existing `agh.ConfigModifier.Apply(ctx)` performs persistence, returns no
  error, and logs write failures. Phase 1 does not promise persistence
  rollback.
- The feature does not enable forwarding or NAT, modify host routes, or become
  a traffic-forwarding hop.
- Smart DHCP configuration belongs in the main configuration under
  `dhcp.smart`; lease observations remain in the existing lease store.
- The current `internal/dhcpd` implementation is the first integration target.
  The future `internal/dhcpsvc` integration reuses the same resolver and adapter
  contract without copying policy logic.
- MAC randomization can intentionally change a client's identity. The UI and
  documentation should explain that a stable policy requires a stable MAC.

## Testing and acceptance

### Unit and packet tests

Tests must cover:

- template, duration, address, duplicate-ID, and duplicate-MAC validation;
- equivalent MAC spellings and canonical policy keys;
- policy lookup and disabled behavior;
- unmapped MACs keeping global options;
- precedence over global Options 3, 6, and 51;
- preservation of unrelated options and replacement without duplicates;
- OFFER and ACK only, including a NAK regression test; and
- immutable resolution values so callers cannot mutate manager state.

Extend `internal/dhcpd` packet-level tests for a matching policy, an unmapped
MAC, an invalid or disabled manager, and unchanged global options. Add the same
small adapter test when `internal/dhcpsvc` is integrated.

### Product acceptance

Phase 1 is acceptable when all of the following are demonstrated:

1. Two clients with different policies receive their respective template
   values for Options 3, 6, and 51.
1. An unmapped client receives the existing global options whether Smart DHCP
   is enabled, disabled, or semantically invalid.
1. A client with a policy but no DHCP Reservation still receives its
   template.
1. Option precedence is verified in OFFER and ACK captures; NAK and unrelated
   messages remain unaffected.
1. Existing reservation API payloads and lease persistence remain compatible.
1. No forwarding, NAT, or host route change is introduced.
1. Invalid updates leave the last valid configuration active.

Run backend tests where a Go toolchain is available, and run the frontend
checks after generated API code and UI changes.

## Future work

Automatic health probing and failover, DHCPv6, and FORCERENEW may be
considered only in a separately accepted specification. They must not add
state, fields, endpoints, or package seams to Phase 1.
