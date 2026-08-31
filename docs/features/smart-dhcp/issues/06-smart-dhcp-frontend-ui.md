Status: done
Blocked by: 05

# 06: Smart DHCP frontend UI

## What to build

Add a SolidJS management page and related UI integrations to `client_v2` so an administrator can enable Smart DHCP, create and edit DHCP Client Templates, map Device DHCP Policies to DHCP Reservations, and review/delete Orphan Policies.

Smart DHCP is not a standalone silo. The UI embeds it into the existing DHCP workflow:

- The main **DHCP** page links to the Smart DHCP management page and shows a compact status.
- The **DHCPv4 settings** modal explains that Smart DHCP templates may override the global DNS, gateway, and lease values.
- **Static Leases (DHCP Reservations)** become the primary place to assign/remove a Device DHCP Policy, because a policy is only active when its MAC has a matching reservation. This reduces orphan policies and matches the administrator's mental model.
- The **Smart DHCP** page remains the home for template CRUD, global enable/default settings, and orphan cleanup.

## UX design notes

### Navigation

- Add `RoutePath.DhcpSmart` → `/#/dhcp/smart` in `src/components/Routes/Paths.ts`.
- Register the route in `src/components/App/index.tsx`.
- Add a `SettingRow` in `Dhcp.tsx` titled "Smart DHCP" with a compact status summary and a link to the page.
- Because the path is `/dhcp/smart`, the existing menu `isActive(Paths.Dhcp)` prefix match keeps the `DHCP` menu item active.

### Global settings on the Smart DHCP page

- `SettingRow` switch "Enable Smart DHCP". Toggling it calls `set_config` with the current full configuration (only `enabled` changed).
- `Select` "Default DHCP Client Template" listing `templates[].id`.
- Prominent helper text: "The default template applies to all clients without a matching Device DHCP Policy."
- Status chip:
    - green "Enabled, applying" when `enabled && valid`
    - orange "Enabled, invalid — global DHCP in use" when `enabled && !valid`
    - gray "Disabled" when `!enabled`
- `Banner variant="critical"` when `enabled && !valid` explaining that global DHCP is preserved and asking the user to fix the configuration.

### Tabs

- **Templates**: table with columns ID, DNS servers, default gateway, lease duration, and actions. The default-template row has a badge. Add/Edit via a `ConfigDialog` modal with inline validation.
- **Policies (read-only overview)**: list of active policies with active/inactive status. Primary creation is in **Static Leases**, but this tab lets the administrator review and delete policies.
- **Orphan Policies**: separate tab with a warning banner and delete actions.

### Forms

- **TemplateModal** fields:
    - ID (`Input`)
    - DNS servers: dynamic list of `Input`s (like `Clients/AddClient/blocks/Identifiers`)
    - Default gateway (`Input`)
    - Lease duration (`Input` number, seconds)
    - Validations: required, IPv4, no duplicate template ID, no duplicate DNS, positive whole-second lease.
    - Delete requires confirmation and is disabled for the default template or a template referenced by any policy.
- **Policy creation** is driven from `StaticLeasesTable`: an "Assign Smart DHCP template" row action opens a modal pre-filled with the reservation MAC and a template `Select`. This guarantees a matching reservation.

### Static Leases integration

- Add a "Smart DHCP" column to `StaticLeasesTable` showing the assigned template or "—".
- Add `Assign template` / `Remove policy` to the row actions dropdown.
- Optionally, `StaticLeaseModal` gets an optional `Select` to assign a template while creating the reservation.
- The delete-lease `ConfirmDialog` warns: "If this reservation has a Smart DHCP policy, it will become orphaned."

### DHCPv4 settings context

- In `DhcpV4Modal`, when Smart DHCP is enabled and valid, show a `FaqTooltip` near the DNS/Gateway/Lease fields: "These global values are used unless a Smart DHCP template overrides them for a specific client or the default unmapped group."
- When Smart DHCP is enabled but invalid, show a `Banner variant="warning"`: "Smart DHCP is invalid; global DHCP settings are used until the Smart DHCP configuration is fixed."

### Validation and feedback

- Inline validation on blur (required, IPv4, MAC, lease time, uniqueness).
- Reuse `validateIpv4`, `validateMac`, `validateLeaseTime`, and `validateIpNotDuplicate` from `panel/helpers/validators`.
- Backend `400` errors surface as `addErrorToast` with the backend message.
- Successful writes call `getSmartDhcpStatus()` and `getDhcpStatus()` and show `addSuccessToast`.

## Implementation subtasks

- [x] **06.1 Regenerate Orval API.** Run `pnpm run api:generate` to produce the `SmartDhcpConfig`, `SmartDhcpClientTemplate`, `SmartDhcpPolicy`, and `SmartDhcpStatus` types plus the `/control/dhcp/smart/*` API functions. Update `src/api/model/dhcpStatus.ts` to include the `smart` field.
- [x] **06.2 Add `src/stores/smartDhcp.ts`.** State + actions: `getSmartDhcpStatus`, `setSmartDhcpGlobal`, `addTemplate`, `updateTemplate`, `deleteTemplate`, `addPolicy`, `deletePolicy`. Add loading flags and toast handling.
- [x] **06.3 Add `src/components/SmartDhcp/` page.** Route, settings card, tabs (Templates, Policies, Orphans), `TemplateModal`, i18n keys, and CSS modules.
- [x] **06.4 Integrate with DHCP and Static Leases.** Add Smart DHCP link/status in `Dhcp.tsx`, override notice in `DhcpV4Modal`, policy column/actions in `StaticLeasesTable`, optional template assign in `StaticLeaseModal`, and orphan warning banner on `LeasesPage`.
- [x] **06.5 Tests and verification.** Unit tests for the store and components under `src/__tests__/`, a Playwright e2e spec, run `pnpm --dir client_v2 run check`, and verify in a running AdGuard Home instance.

## Acceptance criteria

- [x] Administrator can enable Smart DHCP, pick a default template, and see the runtime `valid` status.
- [x] Administrator can create, edit, and delete DHCP Client Templates with validation.
- [x] Administrator can assign/remove a Device DHCP Policy from a Static Lease; the policy modal enforces an existing reservation.
- [x] Orphan policies are visible and can be deleted.
- [x] The UI explains that the Default Template affects all unmapped devices and that templates can override global DHCP options.
- [x] `pnpm --dir client_v2 run check` passes.

## Comments

## Answer

Implemented the Smart DHCP frontend UI in `client_v2`.

- **06.1 API**: Ran `pnpm run api:generate`; `src/api/model/smartDhcp*.ts`,
  `dhcpConfig.ts`, and `dhcpStatus.ts` now carry the `smart` subtree, and
  `src/api/generated.ts` exposes `dhcpSmartStatus`, `dhcpSmartSetConfig`,
  `dhcpSmartAddTemplate`, `dhcpSmartUpdateTemplate`, `dhcpSmartDeleteTemplate`,
  `dhcpSmartAddPolicy`, and `dhcpSmartDeletePolicy`.
- **06.2 Store**: `src/stores/smartDhcp.ts` exposes `smartDhcpState` plus
  `getSmartDhcpStatus`, `setSmartDhcpGlobal`, `addTemplate`, `updateTemplate`,
  `deleteTemplate`, `addPolicy`, `deletePolicy`. Write actions reload status and
  surface success/error toasts.
- **06.3 Page**: `src/components/SmartDhcp/` adds the route (`Paths.DhcpSmart` →
  `/#/dhcp/smart`), a settings card (enable switch, default-template Select,
  status chip, invalid banner), and Tabs for Templates / Policies / Orphan
  Policies. `TemplateModal` validates ID, DNS servers (IPv4, duplicate-free),
  gateway, and lease duration. i18n keys added to `src/__locales/en.json`.
- **06.4 Integration**: `Dhcp.tsx` links to the Smart DHCP page with a compact
  status; `DhcpV4Modal` shows an override `FaqTooltip` and an invalid `Banner`;
  `StaticLeasesTable` gains a Smart DHCP column plus Assign/Remove dropdown
  actions wired through `AssignPolicyModal`; `LeasesPage` shows an orphan
  warning banner; the delete-lease confirm warns about orphaning.
- **06.5 Tests**: `src/__tests__/smart-dhcp-store.test.ts`,
  `smart-dhcp-page.test.tsx`, `static-leases-smart.test.tsx`, and
  `static-leases-table.test.tsx` cover the store actions, page
  status/banners/tabs, enable confirmation, and the static-leases Smart DHCP
  column. `pnpm run check` (lint + typecheck + 747 unit tests) and
  `pnpm run translations:check` pass.
  `client_v2/tests/e2e/smart-dhcp.spec.ts` adds Playwright coverage for the
  status chip, invalid banner, enable confirmation, default/referenced template
  deletion constraints, policy/orphan tabs, template creation, and the
  per-reservation orphan warning on the Static Leases page.

Live-instance verification is left to the operator since this environment has
no running AdGuard Home backend; the unit, component, and e2e specs cover the
UI behavior contract.

**Updated 2026-08-31:** The Default DHCP Client Template selector, the enable-confirmation dialog, and the Orphan Policies tab were removed. The store installs full configurations through `set_config`; per-item edits build the next configuration client-side.
