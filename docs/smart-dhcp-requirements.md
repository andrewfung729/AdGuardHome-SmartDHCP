# Smart DHCP product requirements

- Status: Accepted Phase 1 specification
- Version: 1.0
- Last updated: 2026-08-30
- Domain language: [Smart DHCP context](./CONTEXT.md)
- Technical design: [Smart DHCP technical
  design](smart-dhcp-technical-design.md)
- Architecture decision: [Keep Smart DHCP out of the data
  plane](adr/0001-keep-smart-dhcp-out-of-the-data-plane.md)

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
Home. An administrator defines reusable DHCP Client Templates and chooses one
for a reserved device through a separate Device DHCP Policy. AdGuard Home
advertises the resulting DNS servers, default gateway, and lease duration; it
does not forward the device's traffic.

Phase 1 targets one IPv4 LAN and the existing DHCPv4 server. It is a
control-plane feature and must remain isolated enough to reuse from
`internal/dhcpsvc` when that implementation becomes production code.

## Scope

Phase 1 includes:

- DHCPv4 only.
- Named DHCP Client Templates with DNS servers (Option 6), a static default
  gateway (Option 3), and a lease duration (Option 51).
- One required Default DHCP Client Template.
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

### Default DHCP Client Template

`default_template` names exactly one template. When Smart DHCP is enabled and a
valid configuration is loaded, every DHCPv4 client without an applicable Device
DHCP Policy receives this template. This includes clients that have no
reservation. The default template is therefore not an opt-in policy.

### Device DHCP Policy

A Device DHCP Policy is a separate persisted record with:

- `mac`: a canonicalized client MAC address; and
- `template`: the ID of a DHCP Client Template.

A policy may only be created for a DHCP Reservation. The policy table is not
part of the lease record and does not change the existing reservation payload.
If a reservation is removed, its policy is orphaned and inactive; it must not
be applied to a different device or IP address.

## Behavior and precedence

The existing DHCPv4 handler first assembles the global response, including its
implicit and explicitly configured options. Smart DHCP then runs only for
OFFER and ACK responses:

1. If Smart DHCP is disabled, invalid, unavailable, or has no usable template,
   leave the global response unchanged.
1. If enabled, select the policy template for the request MAC when that policy
   is active. Otherwise select `default_template`.
1. Replace Option 3, Option 6, and Option 51 with the selected template values.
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
- **SD-FR-002 — Default:** Require `default_template` to name an existing
  template whenever Smart DHCP is enabled.
- **SD-FR-003 — Separate policy data:** Store Device DHCP Policies under
  `dhcp.smart.policies`. Do not change `Lease`, `leases.json`, or reservation
  payloads.
- **SD-FR-004 — MAC keys:** Parse and canonicalize MAC addresses. Equivalent
  spellings such as `AA-BB-CC-DD-EE-FF` and
  `aa:bb:cc:dd:ee:ff` identify one key; reject duplicates.
- **SD-FR-005 — Policy references:** Require an existing template and a DHCP
  Reservation. Reject invalid API requests; report loaded orphan policies and
  exclude them from the runtime index.
- **SD-FR-006 — Default resolution:** For enabled and valid Smart DHCP, an
  unmapped DHCPv4 client receives the default template's Options 3, 6, and 51.
- **SD-FR-007 — Policy resolution:** A reserved client with an active policy
  receives that policy's template instead of the default.
- **SD-FR-008 — Option set:** Override only Options 3, 6, and 51. OFFER and
  ACK contain the selected values once; all other global options are unchanged.
- **SD-FR-009 — Ordering:** Apply Smart DHCP after implicit and explicit
  global
  options are assembled, so template values win.
- **SD-FR-010 — Message types:** Apply Smart DHCP only to DHCPv4 OFFER and
  ACK.
  Do not add device values to NAKs or unrelated responses.
- **SD-FR-011 — Disabled behavior:** With `dhcp.smart.enabled: false`,
  preserve the existing global options.
- **SD-FR-012 — Semantic invalidity:** A YAML-decodable but semantically
  invalid
  Smart DHCP subtree is marked unusable, global DHCP continues, and no partial
  manager is installed.
- **SD-FR-013 — Runtime atomicity:** A rejected semantic update leaves the
  previous valid templates, default, policies, and manager active. Persistence
  I/O follows the existing upstream configuration modifier and has no rollback
  guarantee.
- **SD-FR-014 — Reservation removal:** An orphan policy never matches another
  MAC or an address reused by another reservation.
- **SD-FR-015 — Lookup:** `Resolve` performs a bounded in-memory lookup with
  no
  network or packet I/O.

## Administration

### API

Smart DHCP uses separate authenticated endpoints so existing DHCP reservation
payloads remain backward compatible. The OpenAPI contract is the source of
all generated `client_v2` calls. The Phase 1 surface provides operations to:

- get the Smart DHCP configuration and validation status;
- create, update, and delete a DHCP Client Template;
- set and remove one Device DHCP Policy by MAC; and
- validate and install a complete configuration subtree.

An API must return field-scoped validation errors for duplicate IDs, malformed
addresses or durations, unknown templates, duplicate MACs, and missing
reservations. It must use existing AdGuard Home authentication and error
conventions. No endpoint may modify a static lease as a side effect of a policy
change. A semantically rejected update must not replace the running manager.

### UI

The DHCP settings UI must provide:

- a list and editor for DHCP Client Templates;
- an explicit Default DHCP Client Template selector;
- template fields for ordered DNS servers, default gateway, and lease duration;
- policy assignment from the reserved-device view or a clearly linked policy
  view; and
- inherited/default status for devices without an active policy.

The policy editor must list only DHCP Reservations, show the effective template,
and explain that removing a reservation deactivates its separate policy. It
must not add a template field to the existing static lease CRUD request.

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

- template, default-template, duration, address, duplicate-ID, and
  duplicate-MAC validation;
- equivalent MAC spellings and canonical policy keys;
- policy lookup, default lookup, orphan policy handling, and disabled behavior;
- precedence over global Options 3, 6, and 51;
- preservation of unrelated options and replacement without duplicates;
- OFFER and ACK only, including a NAK regression test; and
- immutable resolution values so callers cannot mutate manager state.

Extend `internal/dhcpd` packet-level tests for a matching policy, an unmapped
MAC, an invalid or disabled manager, and unchanged global options. Add the same
small adapter test when `internal/dhcpsvc` is integrated.

### Product acceptance

Phase 1 is acceptable when all of the following are demonstrated:

1. Two reserved clients with different policies receive their respective
   template values for Options 3, 6, and 51.
1. An unmapped client receives the Default DHCP Client Template while Smart
   DHCP is enabled.
1. The same clients receive the existing global options when Smart DHCP is
   disabled or its YAML-decodable configuration is semantically invalid.
1. A policy cannot be created for a non-reserved MAC, and removing a
   reservation makes its policy inactive.
1. Option precedence is verified in OFFER and ACK captures; NAK and unrelated
   messages remain unaffected.
1. Existing reservation API payloads and lease persistence remain compatible.
1. No forwarding, NAT, or host route change is introduced.
1. Invalid updates leave the last valid configuration active.

Run backend tests where a Go toolchain is available, and run the frontend
checks after generated API code and UI changes. This documentation-only change
must still pass the Markdown and link checks listed in the task verification.

## Future work

Automatic health probing and failover, DHCPv6, and FORCERENEW may be considered
only in a separately accepted specification. They must not add state, fields,
endpoints, or package seams to Phase 1.
