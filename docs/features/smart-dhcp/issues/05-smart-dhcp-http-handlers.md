Status: ready-for-agent

# 05: Smart DHCP HTTP handlers

**What to build:** Implement the Go HTTP handlers for the Smart DHCP endpoints declared in `openapi/openapi.yaml`. The handlers are registered under `/control/dhcp/smart/*` in `internal/dhcpd/http_unix.go`. They let an administrator read status, install the full configuration, and perform CRUD on DHCP Client Templates and Device DHCP Policies. The runtime `smartdhcp.Manager` is rebuilt when configuration, templates, or policies change.

**Blocked by:** 01, 02, 03 — the Smart DHCP module, packet option application, and reservation/orphan lifecycle must be in place.

- [ ] `GET /control/dhcp/smart/status` returns `SmartDhcpStatus` (enabled, valid, default template, templates, policies, orphan policies).
- [ ] `POST /control/dhcp/smart/set_config` validates and installs the full `SmartDhcpConfig`; an invalid config is rejected and the previous config is left in place.
- [ ] `POST /control/dhcp/smart/template` creates a DHCP Client Template.
- [ ] `PUT /control/dhcp/smart/template/{id}` updates a DHCP Client Template.
- [ ] `DELETE /control/dhcp/smart/template/{id}` deletes a DHCP Client Template that is not referenced by any policy.
- [ ] `POST /control/dhcp/smart/policy` creates a Device DHCP Policy mapping a canonical MAC to a template; the MAC must have a matching DHCP Reservation.
- [ ] `DELETE /control/dhcp/smart/policy/{mac}` deletes the Device DHCP Policy for the given canonical MAC.
- [ ] The existing `GET /control/dhcp/status` response (`dhcpStatusResponse`) is extended to include the `smart` field.
- [ ] Requests are validated against the same rules used by `internal/smartdhcp` (duplicate IDs, duplicate MACs, missing default, invalid IPv4, etc.) and return `400` with clear error details.
- [ ] A successful write operation rebuilds the runtime `smartdhcp.Manager` so the next DHCP OFFER/ACK uses the updated policy set.
- [ ] Add Go HTTP tests using `httptest` and the existing `server` test harness.
- [ ] Run `make go-lint` and `make go-check`.

## Comments
