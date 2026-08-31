Status: ready-for-agent

# Smart DHCP Phase 1 Spec

## Problem Statement

AdGuard Home's DHCP server currently supports only a single set of global DNS, gateway, and lease settings for the entire subnet. When a network contains different classes of devices—children's devices, IoT devices, work devices, guest devices—that need different DNS servers or gateways, administrators cannot make those distinctions inside AdGuard Home. They must rely on an external DHCP server or router, which weakens AdGuard Home's position as a unified network control point and leaves the common "per-device DNS filtering / gateway control" scenario unmet.

## Solution

Introduce **Smart DHCP**. Administrators can create named, reusable **DHCP Client Templates**, each defining a set of DNS server overrides, a gateway, and a lease duration. They then use **Device DHCP Policies** to map MAC addresses to templates. When Smart DHCP is enabled and valid, clients that do not match any policy receive the **Default DHCP Client Template**. When Smart DHCP is disabled or invalid, the system falls back to the existing global DHCP behavior so the existing network is not broken. The entire feature remains a control-plane concern: it only advertises DHCP options and does not forward traffic, perform NAT, or modify the host routing table.

## User Stories

1. As a home network administrator, I want to assign a filtered DNS server list to my children's devices, so that I can restrict access to inappropriate sites.
2. As an IoT network administrator, I want to point my cameras' default gateway at an isolated VLAN gateway, so that I can reduce lateral movement after a compromise.
3. As a remote worker, I want my work laptop's DNS to resolve corporate intranet names, so that I can access internal services.
4. As a network administrator, I want the same template to be reused by many devices, so that I do not have to repeat configuration.
5. As a network administrator, I want new devices without an explicit policy to receive a default template automatically, so that I can enable Smart DHCP without creating a policy for every device first.
6. As a network administrator, I want policies to be tied to MAC addresses, so that a device keeps the same template even when its IP changes or the lease is renewed.
7. As a network administrator, I want the policy table to be persisted separately from reservations and leases, so that upgrades and rollbacks do not contaminate each other.
8. As a network administrator, I want a deleted reservation's old policy to become an orphan policy without being automatically applied, so that I can see it and clean it up manually.
9. As a network administrator, I want Smart DHCP to be automatically disabled when its configuration is semantically invalid, while global DHCP keeps working, so that a configuration mistake does not break all DHCP service.
10. As a front-end developer, I want Smart DHCP management endpoints to be defined in the OpenAPI contract, so that the UI can call the backend reliably.
11. As a test engineer, I want to verify the DNS, gateway, and lease options in DHCP OFFER/ACK messages, so that I can confirm template values are correctly advertised to clients.
12. As an upstream merge maintainer, I want Smart DHCP changes to minimally intrude on the existing reservation and lease models, so that merging upstream changes causes few conflicts.
13. As a future maintainer, I want the Smart DHCP module to not directly depend on the existing DHCP package, so that the same module can be reused when the DHCP implementation migrates.
14. As a network administrator, I want the UI to explain that the Default Template will cover all unmapped devices, so that I understand the global impact of enabling Smart DHCP.
15. As a network administrator, I want DNS Server Overrides and DNS Rewrites to be presented as distinct concepts, so that I do not confuse the DHCP layer with the DNS filtering layer.
16. As a network administrator, I want Smart DHCP to affect only OFFER and ACK messages, so that non-standard request handling stays unchanged.

## Implementation Decisions

- Add a deep module for Smart DHCP that owns validation, MAC canonicalization, indexing, and resolution. It uses a concrete `*Manager` type rather than an exported interface and must not import the existing DHCP packages to avoid circular dependencies.
- Persist Smart DHCP configuration under a `dhcp.smart` subtree that contains an enable switch, a default template ID, a list of templates, and a list of policies. The policy table is an independent data structure and is not written into the DHCP reservation or lease model.
- Apply default-template semantics: when Smart DHCP is enabled and the subtree is valid, any MAC that is not matched by a Device DHCP Policy—including clients without a DHCP Reservation—receives the Default DHCP Client Template. This makes the feature work as soon as it is turned on, but it also changes the behavior of every unconfigured client, so it is recorded as an architecture decision.
- Option application order: the DHCP package first assembles global implicit and explicit options; for OFFER/ACK messages, a Smart DHCP adapter is then called to overwrite Options 3 (gateway), 6 (DNS), and 51 (lease duration) with the selected template's values. Messages other than OFFER/ACK are not affected.
- Runtime holding: the DHCP server keeps the `Manager` instance behind an atomic pointer so the packet path never sees a half-built manager. The `Manager` is rebuilt when static reservations are loaded or created, updated, or removed.
- Control-plane constraint: Smart DHCP only selects and advertises DHCP options. It does not forward user traffic, perform NAT, enable IP forwarding, or modify the host routing table.
- API order: the OpenAPI contract and backend packet path are implemented first. HTTP `/control/dhcp/smart/*` handlers are then added in `internal/dhcpd/http_unix.go` to satisfy the contract. The `client_v2` frontend is regenerated from OpenAPI and a management page is built last.
- HTTP handlers: implement the endpoints declared in `openapi/openapi.yaml` (`/dhcp/smart/status`, `/dhcp/smart/set_config`, `/dhcp/smart/template/*`, `/dhcp/smart/policy/*`) behind `/control/dhcp/smart/*`. The status handler also exposes the runtime `SmartDhcpStatus`, including orphan policies and validation state.
- Frontend UI: add a Smart DHCP management page to `client_v2` where an administrator can enable the feature, create and edit DHCP Client Templates, and review/delete Orphan Policies. Device DHCP Policies are primarily created and removed from the Static Leases (DHCP Reservations) view, with the reservation MAC pre-filled and a matching reservation enforced, to reduce orphan policies. The DHCPv4 settings modal explains that Smart DHCP templates may override the global DNS, gateway, and lease values. The main DHCP page links to the Smart DHCP page, which warns that the Default DHCP Client Template affects all unmapped devices.
- Terminology and boundaries: implementation and documentation use DHCP Reservation, DHCP Client Template, Default DHCP Client Template, Device DHCP Policy, DNS Server Override, Gateway, and Lease Duration, and avoid profile, group, and client configuration.
- Error handling: if the Smart DHCP subtree can be YAML-decoded but is semantically invalid, Smart DHCP is disabled and the global DHCP behavior continues. If the root YAML parsing or type check fails, the existing start-up failure behavior is preserved.
- Future adaptation: the Smart DHCP module should be directly reusable by the future DHCP service with only a thin adapter; that adapter is deferred out of Phase 1.

## Testing Decisions

- **Single core seam**: use the DHCP packet seam as the highest-level test surface. Tests build a DHCPv4 server instance with a Smart DHCP configuration, send it DHCP DISCOVER/REQUEST messages, and assert that the resulting OFFER/ACK messages contain the expected DNS (Option 6), gateway (Option 3), and lease (Option 51) values. This seam covers configuration loading, MAC canonicalization, policy parsing, template selection, option override, and message-type filtering, and it reuses the existing DHCP integration-test harness without adding network or database seams.
- **Test external behavior, not internal implementation details**: tests do not call resolution or canonicalization functions directly; they verify the options a client would receive. Invalid internal states are checked through the external effect "Smart DHCP disabled => global DHCP behavior preserved".
- **OpenAPI contract**: validate the new Smart DHCP paths and structures with a static schema check. UI call paths are implemented after the contract is stable and are not a separate runtime seam.
- **HTTP handler tests**: each new `/control/dhcp/smart/*` handler is tested through the Go HTTP test surface. Tests verify JSON request/response contracts, validation errors, duplicate template/policy rejection, orphan policy reporting, and the integration with the runtime `v4Server` manager.
- **Frontend tests**: new SolidJS components and stores in `client_v2` have unit tests under `src/__tests__/` and should include a Playwright e2e spec that enables Smart DHCP, creates a template, maps a policy to a DHCP Reservation, and confirms the settings survive a page reload.
- **Invalid and degenerate test cases**:
  - An unmatched MAC receives the default template.
  - A matched MAC receives the specified template.
  - Missing default template or invalid Smart DHCP config falls back to global DHCP.
  - Orphan policies do not affect resolution.
  - Non-OFFER/ACK messages do not apply template options.
  - New requests after a reservation is added, updated, or removed use the rebuilt policy set.
- **Prior art**: existing DHCPv4 message-flow tests in the current DHCP package and existing lease-model tests in the replacement DHCP service package.

## Out of Scope

- DHCPv6 support.
- Automatic health probing and failover.
- Gateway Groups or multi-gateway routing state.
- FORCERENEW message handling.
- Any data-plane functionality: forwarding user traffic, NAT, IP forwarding, or modifying the host routing table.
- Adding policy fields to the `Lease` model or `leases.json`; the policy table stays separate.
- Automatic cleanup of orphan policies; only detection and non-application.
- Replacement DHCP service (`internal/dhcpsvc`) Smart DHCP adapter in Phase 1; it is tracked separately and can be added once `dhcpsvc` becomes the active implementation.

## Further Notes

- Domain terminology is kept in the project glossary.
- Key architecture decisions are recorded in "Keep Smart DHCP out of the data plane" and "Default DHCP Client Template covers all unmapped MACs".
- Because the Default Template will globally override all unmapped devices, the UI must give a clear warning when enabling Smart DHCP and must explain Default Templates and Orphan Policies in the template/policy management pages.
- The implementation may continue to use an existing static flag for reservations, but product and UI copy should consistently use "DHCP Reservation".
- In Phase 2, if the replacement DHCP service becomes the production implementation, the Smart DHCP module and its adapter can be reused with only a new adapter call in the replacement service's option assembly path.
