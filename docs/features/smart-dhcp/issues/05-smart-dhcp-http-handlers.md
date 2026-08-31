Status: done

# 05: Smart DHCP HTTP handlers

**What to build:** Implement the Go HTTP handlers for the Smart DHCP endpoints declared in `openapi/openapi.yaml`. The handlers are registered under `/control/dhcp/smart/*` in `internal/dhcpd/http_unix.go`. They let an administrator read status, install the full configuration, and perform CRUD on DHCP Client Templates and Device DHCP Policies. The runtime `smartdhcp.Manager` is rebuilt when configuration, templates, or policies change.

**Blocked by:** 01, 02, 03 — the Smart DHCP module, packet option application, and reservation/orphan lifecycle must be in place.

- [x] `GET /control/dhcp/smart/status` returns `SmartDhcpStatus` (enabled, valid, default template, templates, policies, orphan policies).
- [x] `POST /control/dhcp/smart/set_config` validates and installs the full `SmartDhcpConfig`; an invalid config is rejected and the previous config is left in place.
- [x] `POST /control/dhcp/smart/template` creates a DHCP Client Template.
- [x] `PUT /control/dhcp/smart/template/{id}` updates a DHCP Client Template.
- [x] `DELETE /control/dhcp/smart/template/{id}` deletes a DHCP Client Template that is not referenced by any policy.
- [x] `POST /control/dhcp/smart/policy` creates a Device DHCP Policy mapping a canonical MAC to a template; the MAC must have a matching DHCP Reservation.
- [x] `DELETE /control/dhcp/smart/policy/{mac}` deletes the Device DHCP Policy for the given canonical MAC.
- [x] The existing `GET /control/dhcp/status` response (`dhcpStatusResponse`) is extended to include the `smart` field.
- [x] Requests are validated against the same rules used by `internal/smartdhcp` (duplicate IDs, duplicate MACs, missing default, invalid IPv4, etc.) and return `400` with clear error details.
- [x] A successful write operation rebuilds the runtime `smartdhcp.Manager` so the next DHCP OFFER/ACK uses the updated policy set.
- [x] Add Go HTTP tests using `httptest` and the existing `server` test harness.
- [x] Run `make go-lint` and `make go-check`.

## Answer

Implemented in `internal/dhcpd/http_smart_unix.go` (handlers, JSON types, and
the `v4ServerSmart` seam) and `internal/dhcpd/v4_unix.go`
(`smartSnapshot`/`applySmartConfig`/`cloneSmartConfig` plus validity and orphan
tracking in `rebuildSmartManager`).  Handlers are registered under
`/control/dhcp/smart/*` in `internal/dhcpd/http_unix.go`, and
`dhcpStatusResponse` now carries the `smart` subtree.  Smart DHCP configuration
is persisted via `(*server).WriteDiskConfig`, which now copies `s.conf.Smart`.

`internal/smartdhcp` exports `CanonicalMAC` and `MACKey` so the DHCP package can
share canonicalization without importing a private helper.

Tests live in `internal/dhcpd/http_smart_unix_internal_test.go` and cover
status (default, disabled, invalid, orphan), set_config (valid install and
invalid rejection), template CRUD (create, duplicate, invalid, update, unknown,
delete, delete-default rejection), policy CRUD (create, no-reservation
rejection, unknown-template rejection, duplicate-MAC rejection,
referenced-template delete rejection, delete, unknown delete), and the
orphan-after-reservation-removal lifecycle.  The existing
`TestServer_handleDHCPStatus` was updated to expect the new `smart` field.

`go vet`, `gofumpt --extra`, `gocyclo --over 10`, `gocognit --over 14`,
`go tool shadow`, `go tool nilness`, and `go tool misspell` are clean on the
changed files, and `go test -race -count=1 ./internal/dhcpd/...
./internal/smartdhcp/...` passes.  `GOOS=windows go vet ./internal/dhcpd/...`
typechecks the Windows stub.

## Comments

**Updated 2026-08-31:** The per-item template and policy CRUD endpoints were removed; the surface is now `/control/dhcp/smart/status` and `/control/dhcp/smart/set_config` only. Status no longer reports a default template or orphan policies.
