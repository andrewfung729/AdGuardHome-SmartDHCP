Status: ready-for-agent

# 06: Smart DHCP frontend UI

**What to build:** Add a SolidJS management page to `client_v2` so an administrator can enable Smart DHCP, create and edit DHCP Client Templates, map Device DHCP Policies to DHCP Reservations, and review/delete Orphan Policies. The page uses the Orval-generated typed client, follows the `client_v2/AGENTS.md` conventions, and gives a clear warning that the Default DHCP Client Template applies to every unmapped device.

**Blocked by:** 05 — Smart DHCP HTTP handlers must exist before the UI can call them.

- [ ] Regenerate `client_v2/src/api/generated.ts` from the updated `openapi/openapi.yaml`.
- [ ] Add a SolidJS store `src/stores/smartDhcp.ts` with actions for loading status, saving config, and CRUD on templates and policies.
- [ ] Add a new page component under `src/components/` (e.g. `SmartDhcp/`) and a route entry in `src/components/Routes/Paths.ts`.
- [ ] Build a DHCP Client Template form with fields for ID, DNS servers, default gateway, and lease duration, including validation and duplicate-ID prevention.
- [ ] Build a Device DHCP Policy form that selects a MAC from existing DHCP Reservations and maps it to a template.
- [ ] Display the Default DHCP Client Template selector and a prominent warning that the default template affects all unmapped devices.
- [ ] Display Orphan Policies separately from active policies and allow the administrator to delete them.
- [ ] Reflect runtime validation state (valid/invalid) and surface validation errors from the backend as user-facing toasts.
- [ ] Add unit tests for helpers and stores under `src/__tests__/`.
- [ ] Add a Playwright e2e spec that enables Smart DHCP, creates a template, maps it to a policy, and verifies the settings survive reload.
- [ ] Run `npm --prefix client_v2 run check`.

## Comments
