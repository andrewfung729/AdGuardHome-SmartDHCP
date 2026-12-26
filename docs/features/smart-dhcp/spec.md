Status: ready-for-agent

# Smart DHCP Phase 1 Spec

## Problem Statement

AdGuard Home's DHCP server currently supports only a single set of global DNS, gateway, and lease settings for the entire subnet. When a network contains different classes of devices—children's devices, IoT devices, work devices, guest devices—that need different DNS servers or gateways, administrators cannot make those distinctions inside AdGuard Home. They must rely on an external DHCP server or router, which weakens AdGuard Home's position as a unified network control point and leaves the common "per-device DNS filtering / gateway control" scenario unmet.

## Solution

Introduce **Smart DHCP**. Administrators can create named, reusable **DHCP Client Templates**, each defining a set of DNS server overrides, a gateway, and a lease duration. They then use **Device DHCP Policies** to map device MAC addresses to templates. Clients that do not match any policy keep the existing global DHCP settings, so enabling Smart DHCP changes nothing for unmapped devices; the global DHCP IPv4 settings are the default. When Smart DHCP is disabled or invalid, the system also falls back to the existing global DHCP behavior so the existing network is not broken. The entire feature remains a control-plane concern: it only advertises DHCP options and does not forward traffic, perform NAT, or modify the host routing table.

## User Stories

1. As a home network administrator, I want to assign a filtered DNS server list to my children's devices, so that I can restrict access to inappropriate sites.
2. As an IoT network administrator, I want to point my cameras' default gateway at an isolated VLAN gateway, so that I can reduce lateral movement after a compromise.
3. As a remote worker, I want my work laptop's DNS to resolve corporate intranet names, so that I can access internal services.
4. As a network administrator, I want the same template to be reused by many devices, so that I do not have to repeat configuration.
5. As a network administrator, I want devices without an explicit policy to keep the global DHCP settings, so that enabling Smart DHCP is a zero-risk no-op for every device I have not explicitly configured.
6. As a network administrator, I want policies to be tied to MAC addresses, so that a device keeps the same template even when its IP changes or the lease is renewed.
7. As a network administrator, I want the policy table to be persisted separately from reservations and leases, so that upgrades and rollbacks do not contaminate each other.
9. As a network administrator, I want Smart DHCP to be automatically disabled when its configuration is semantically invalid, while global DHCP keeps working, so that a configuration mistake does not break all DHCP service.
10. As a front-end developer, I want Smart DHCP management endpoints to be defined in the OpenAPI contract, so that the UI can call the backend reliably.
11. As a test engineer, I want to verify the DNS, gateway, and lease options in DHCP OFFER/ACK messages, so that I can confirm template values are correctly advertised to clients.
12. As an upstream merge maintainer, I want Smart DHCP changes to minimally intrude on the existing reservation and lease models, so that merging upstream changes causes few conflicts.
13. As a future maintainer, I want the Smart DHCP module to not directly depend on the existing DHCP package, so that the same module can be reused when the DHCP implementation migrates.
15. As a network administrator, I want DNS Server Overrides and DNS Rewrites to be presented as distinct concepts, so that I do not confuse the DHCP layer with the DNS filtering layer.
16. As a network administrator, I want Smart DHCP to affect only OFFER and ACK messages, so that non-standard request handling stays unchanged.

## Implementation Decisions

- Add a deep module for Smart DHCP that owns validation, MAC canonicalization, indexing, and resolution. It uses a concrete `*Manager` type rather than an exported interface and must not import the existing DHCP packages to avoid circular dependencies.
- Persist Smart DHCP configuration under a `dhcp.smart` subtree that contains an enable switch, a list of templates, and a list of policies. The policy table is an independent data structure and is not written into the DHCP reservation or lease model.
- Per-device-only semantics (ADR 0003, superseding ADR 0002): only a MAC matched by a Device DHCP Policy receives template options. Unmapped clients keep global DHCP settings. Device DHCP Policies require only a valid MAC and an existing template; they do not require a DHCP Reservation, which removes the orphan-policy concept by construction.
- Option application order: the DHCP package first assembles global implicit and explicit options; for OFFER/ACK messages, a Smart DHCP adapter is then called to overwrite Options 3 (gateway), 6 (DNS), and 51 (lease duration) with the selected template's values. Messages other than OFFER/ACK are not affected.
- Runtime holding: the DHCP server keeps the `Manager` instance behind an atomic pointer so the packet path never sees a half-built manager. The `Manager` is rebuilt only when the Smart DHCP configuration changes.
- Control-plane constraint: Smart DHCP only selects and advertises DHCP options. It does not forward user traffic, perform NAT, enable IP forwarding, or modify the host routing table.
- API order: the OpenAPI contract and backend packet path are implemented first. HTTP `/control/dhcp/smart/*` handlers are then added in `internal/dhcpd/http_unix.go` to satisfy the contract. The `client_v2` frontend is regenerated from OpenAPI and a management page is built last.
- HTTP handlers: implement the endpoints declared in `openapi/openapi.yaml` (`/dhcp/smart/status`, `/dhcp/smart/set_config`) behind `/control/dhcp/smart/*`. The status handler exposes the runtime `SmartDhcpStatus`, including the validation state. There are no per-item template or policy endpoints; the UI installs complete configurations through `set_config`.
- Frontend UI: add a Smart DHCP management page to `client_v2` where an administrator can enable the feature and create and edit DHCP Client Templates. Device DHCP Policies are created and removed from the Leases view, with the device MAC pre-filled. The DHCPv4 settings modal explains that Smart DHCP templates may override the global DNS, gateway, and lease values for devices with a policy.
- Terminology and boundaries: implementation and documentation use DHCP Reservation, DHCP Client Template, Device DHCP Policy, DNS Server Override, Gateway, and Lease Duration, and avoid profile, group, and client configuration.
- Error handling: if the Smart DHCP subtree can be YAML-decoded but is semantically invalid, Smart DHCP is disabled and the global DHCP behavior continues. If the root YAML parsing or type check fails, the existing start-up failure behavior is preserved.
- Future adaptation: the Smart DHCP module should be directly reusable by the future DHCP service with only a thin adapter; that adapter is deferred out of Phase 1.

## Testing Decisions

- **Single core seam**: use the DHCP packet seam as the highest-level test surface. Tests build a DHCPv4 server instance with a Smart DHCP configuration, send it DHCP DISCOVER/REQUEST messages, and assert that the resulting OFFER/ACK messages contain the expected DNS (Option 6), gateway (Option 3), and lease (Option 51) values. This seam covers configuration loading, MAC canonicalization, policy parsing, template selection, option override, and message-type filtering, and it reuses the existing DHCP integration-test harness without adding network or database seams.
- **Test external behavior, not internal implementation details**: tests do not call resolution or canonicalization functions directly; they verify the options a client would receive. Invalid internal states are checked through the external effect "Smart DHCP disabled => global DHCP behavior preserved".
- **OpenAPI contract**: validate the new Smart DHCP paths and structures with a static schema check. UI call paths are implemented after the contract is stable and are not a separate runtime seam.
- **HTTP handler tests**: each new `/control/dhcp/smart/*` handler is tested through the Go HTTP test surface. Tests verify JSON request/response contracts, validation errors, atomic rejection of invalid configurations, and the integration with the runtime `v4Server` manager.
- **Frontend tests**: new SolidJS components and stores in `client_v2` have unit tests under `src/__tests__/` and should include a Playwright e2e spec that enables Smart DHCP, creates a template, maps a policy to a DHCP Reservation, and confirms the settings survive a page reload.
- **Invalid and degenerate test cases**:
  - An unmatched MAC keeps the global DHCP options.
  - A matched MAC receives the specified template, with or without a DHCP Reservation.
  - Invalid Smart DHCP config falls back to global DHCP.
  - Non-OFFER/ACK messages do not apply template options.
- **Prior art**: existing DHCPv4 message-flow tests in the current DHCP package and existing lease-model tests in the replacement DHCP service package.

## Out of Scope

- DHCPv6 support.
- Automatic health probing and failover.
- Gateway Groups or multi-gateway routing state.
- FORCERENEW message handling.
- Any data-plane functionality: forwarding user traffic, NAT, IP forwarding, or modifying the host routing table.
- Adding policy fields to the `Lease` model or `leases.json`; the policy table stays separate.
- Replacement DHCP service (`internal/dhcpsvc`) Smart DHCP adapter in Phase 1; it is tracked separately and can be added once `dhcpsvc` becomes the active implementation.

## Further Notes

- Domain terminology is kept in the project glossary.
- Key architecture decisions are recorded in "Keep Smart DHCP out of the data plane" and "Smart DHCP is per-device only; the global DHCP settings are the default" (which supersedes "Default DHCP Client Template covers all unmapped MACs").
- The implementation may continue to use an existing static flag for reservations, but product and UI copy should consistently use "DHCP Reservation".
- In Phase 2, if the replacement DHCP service becomes the production implementation, the Smart DHCP module and its adapter can be reused with only a new adapter call in the replacement service's option assembly path.
