# Smart DHCP technical design

- Status: Accepted Phase 1 design
- Scope: DHCPv4 DHCP Client Templates
- Last updated: 2026-08-31
- Requirements: [Smart DHCP product requirements](smart-dhcp-requirements.md)
- Domain language: [Smart DHCP context](./CONTEXT.md)
- Architecture decisions: [Keep Smart DHCP out of the data
  plane](adr/0001-keep-smart-dhcp-out-of-the-data-plane.md), [Smart DHCP is
  per-device only](adr/0003-smart-dhcp-is-per-device-only.md)

## Table of contents

- [Design summary](#design-summary)
- [Repository integration points](#repository-integration-points)
- [Module boundary](#module-boundary)
- [Configuration and persistence](#configuration-and-persistence)
- [Resolution algorithm](#resolution-algorithm)
- [DHCPv4 option application](#dhcpv4-option-application)
- [HTTP and UI integration](#http-and-ui-integration)
- [Validation and failure handling](#validation-and-failure-handling)
- [Testing strategy](#testing-strategy)
- [Implementation sequence](#implementation-sequence)
- [Future work](#future-work)

## Design summary

Smart DHCP is a small control-plane module that resolves a DHCPv4 client's MAC
to a DHCP Client Template, or reports that no policy matches so the global
DHCP options stand. It does not inspect or modify leases, send network probes,
forward user traffic, or change host routing. The DHCP server owns packet
construction; `internal/smartdhcp` owns configuration validation, canonical
MAC indexing, and template resolution.

The current DHCPv4 server assembles its normal options in
`internal/dhcpd/v4_unix.go:updateOptions`. The Smart DHCP adapter runs at the
end of that method, after implicit and explicit global options have been
assembled, and updates only Options 3, 6, and 51 for OFFER and ACK responses.

## Repository integration points

The repository has two DHCP implementations in transition:

- **Production DHCP server:** `internal/dhcpd` is the first integration target
  and owns packet construction.
- **Future DHCP server:** `internal/dhcpsvc` reuses the manager and the
  option-application pattern when it becomes production code.
- **Configuration:** `internal/dhcpd/config.go` owns the `dhcp.smart` subtree;
  `internal/home` reads and writes it through the existing configuration
  modifier.
- **Lease model:** `internal/dhcpsvc/lease.go` remains unchanged. Smart DHCP
  is independent of reservations: the manager rebuilds only when the Smart
  DHCP configuration changes.
- **HTTP contract:** `openapi/openapi.yaml` is the source for generated
  `client_v2` API calls.
- **Frontend:** `client_v2` provides template and policy administration UI.
- **Lease persistence:** `data/leases.json` remains reserved for lease and
  DHCP Reservation data.

Do not rename upstream DHCP types or move policy lookup into either DHCP
package. This keeps the integration small and makes the later
`internal/dhcpsvc` transition a consumer change.

## Module boundary

### Public package surface

`internal/smartdhcp` has one concrete production entry point. An exported
consumer-owned interface is unnecessary: there is one implementation, and
adding an interface would make the boundary shallower without replacing a real
dependency. A DHCP package may define a private local interface in tests if
that makes its adapter easier to isolate.

A minimal package surface is:

```go
package smartdhcp

import (
    "net"
    "net/netip"
    "slices"
    "time"
)

type TemplateID string
type MACKey string

type Config struct {
    Enabled   bool                `yaml:"enabled"`
    Templates []ClientTemplate    `yaml:"templates"`
    Policies  []DeviceDHCPPolicy `yaml:"policies"`
}

type ClientTemplate struct {
    ID             TemplateID   `yaml:"id"`
    DNSServers     []netip.Addr `yaml:"dns_servers"`
    DefaultGateway netip.Addr   `yaml:"default_gateway"`
    LeaseDuration  time.Duration `yaml:"lease_duration"`
}

type DeviceDHCPPolicy struct {
    MAC      string     `yaml:"mac"`
    Template TemplateID `yaml:"template"`
}

type Resolution struct {
    DefaultGateway netip.Addr
    DNSServers     []netip.Addr
    LeaseDuration  time.Duration
}

type Manager struct {
    enabled   bool
    templates map[TemplateID]ClientTemplate
    policies  map[MACKey]TemplateID
}

func New(c *Config) (*Manager, error) { /* validates and indexes c */ }

func (m *Manager) Resolve(mac net.HardwareAddr) (Resolution, bool) { /* map lookup */ }
```

`New` validates an enabled configuration, clones the template DNS slices, and
indexes policies by canonical MAC key. A disabled configuration produces an
inert manager. `Resolve` performs a single map lookup and returns `false` for
an unmapped MAC, a disabled manager, or an unparseable MAC, so the caller
preserves global DHCP behavior. The returned DNS slice is a copy. The concrete
`Manager` is immutable and has no workers, sockets, counters, or
`Start`/`Shutdown` methods.

`CanonicalMAC` parses a raw MAC string with `net.ParseMAC`, validates it with
the repository's existing `netutil.ValidateMAC`, and uses
`HardwareAddr.String()` so equivalent spellings collapse to one lowercase,
colon-separated key.

### Package layout

Keep the package shallow and boring:

```text
internal/smartdhcp/
├── config.go       # Config, template and policy types, validation
├── manager.go      # Manager construction and Resolve
└── smartdhcp_test.go
```

The package must not import `internal/dhcpd` or `internal/dhcpsvc`.
DHCP-specific option code stays in the consuming DHCP package.

## Configuration and persistence

Store administrator intent under the optional `dhcp.smart` subtree:

```yaml
dhcp:
  enabled: true
  interface_name: eth0
  dhcpv4:
    gateway_ip: 192.168.1.1
    subnet_mask: 255.255.255.0
    range_start: 192.168.1.100
    range_end: 192.168.1.200
    lease_duration: 86400
    options: []
  smart:
    enabled: true
    templates:
      - id: vpn
        dns_servers: [192.168.1.10, 192.168.1.11]
        default_gateway: 192.168.1.2
        lease_duration: 120s
    policies:
      - mac: aa:bb:cc:dd:ee:ff
        template: vpn
```

The exact parent field follows the existing `ServerConfig` layout. The
runtime-only `*smartdhcp.Manager` reference uses `yaml:"-" json:"-"` semantics
by living outside the serialized configuration.

`dhcp.smart` is absent or `enabled: false` by default. A disabled
configuration must not require templates or policies and must not change
existing DHCP behavior. Enabled configuration requires unique IDs, complete
templates, and valid policies with unique canonical MAC keys.

Policies are persisted with Smart DHCP configuration, not in `leases.json`.
The `Lease` type remains the existing MAC, IP, hostname, expiry, and static
flag model. Reservation changes never trigger manager rebuilds or policy
validation; the manager rebuilds only when `applySmartConfig` installs a new
Smart DHCP configuration.

Runtime installation is all-or-nothing: validate the candidate, build its
complete immutable index, and then publish it through an atomic pointer. The
existing `agh.ConfigModifier.Apply(ctx)` remains responsible for configuration
persistence. It returns no error and logs write failures, so this design does
not promise persistence rollback or I/O atomicity without a separate upstream
change.

## Resolution algorithm

For an enabled, valid manager:

1. Canonicalize the request MAC by parsing it and using
   `HardwareAddr.String()`.
1. Look up the MAC in the policy index.
1. If a policy exists, return copies of its template's three option values.
1. Otherwise report no resolution; the caller keeps the global response.

An unmapped MAC receives the global DHCP options whether or not it has a DHCP
Reservation. Device identity for policy matching is the MAC address alone.

## DHCPv4 option application

### Runtime manager lifecycle

The current DHCP server owns the runtime pointer. Use an atomic pointer so the
packet path never observes a partially built manager:

```go
type v4Server struct {
    smartConf    *smartdhcp.Config
    smartManager atomic.Pointer[smartdhcp.Manager]
    smartValid   bool // under leasesLock; reports last rebuild outcome
}
```

`v4Create` builds the initial manager, so the server starts with either a
valid manager or global behavior. `applySmartConfig` validates a candidate
configuration, installs it under the leases lock, and rebuilds the manager; a
semantic failure logs the error and leaves the previous manager and
configuration in place. The implementation imports `sync/atomic` in the DHCP
package; Smart DHCP itself remains independent of DHCP types.

### Current `internal/dhcpd` path

In `internal/dhcpd/v4_unix.go`, `handle` calls `s.updateOptions(req, resp)`
after a successful DISCOVER or REQUEST handler. The handler sets the response
message type to OFFER or ACK. `updateOptions` assembles the global lease
duration, requested implicit options, and explicit configured options, then
appends the Smart DHCP adapter:

```go
func (s *v4Server) updateOptions(req, resp *dhcpv4.DHCPv4) {
    // Existing global option assembly remains first.
    // ...

    manager := s.smartManager.Load()
    if manager == nil || !isOfferOrAck(resp) {
        return
    }
    resolution, ok := manager.Resolve(req.ClientHWAddr)
    if !ok {
        return
    }
    applySmartOptions(resp, resolution)
}
```

`isOfferOrAck` inspects the response DHCP message type and accepts only
`dhcpv4.MessageTypeOffer` and `dhcpv4.MessageTypeAck`. This check is
intentional even though the current NAK path returns before `updateOptions`:
it protects the adapter if call order changes and makes the invariant
testable.

The DHCP-specific adapter converts the `netip.Addr` values to the forms
required by `dhcpv4` and uses `UpdateOption`:

```go
func applySmartOptions(resp *dhcpv4.DHCPv4, r smartdhcp.Resolution) {
    resp.UpdateOption(dhcpv4.OptRouter(r.DefaultGateway.AsSlice()))
    dns := make([]net.IP, 0, len(r.DNSServers))
    for _, addr := range r.DNSServers {
        dns = append(dns, net.IP(addr.AsSlice()))
    }
    resp.UpdateOption(dhcpv4.OptDNS(dns...))
    resp.UpdateOption(dhcpv4.OptIPAddressLeaseTime(r.LeaseDuration))
}
```

`UpdateOption` replaces the existing option code, so the final response has
one Option 3, one Option 6, and one Option 51. It does not touch other
options.

### Future `internal/dhcpsvc` reuse

When `internal/dhcpsvc` becomes the production implementation, inject the same
concrete manager (or a consumer-owned test interface) and call it after that
server has assembled its global DHCPv4 options. Reuse the same three-option
adapter and OFFER/ACK guard. Do not copy MAC indexing, policy validation, or
template selection into `internal/dhcpsvc`.

### Precedence table

| Layer                         | Options 3, 6, and 51                      |
| ----------------------------- | ----------------------------------------- |
| Selected DHCP Client Template | Highest; replaces the existing option.    |
| Global DHCP settings          | Used for every client without a policy.   |

## HTTP and UI integration

Keep Smart DHCP operations separate from static lease CRUD. Add them to
`openapi/openapi.yaml` and regenerate the `client_v2` client with the
repository's orval command. Do not hand-write generated calls or add direct
`fetch` calls in the UI.

The authenticated API has two operations:

- `GET /control/dhcp/smart/status` returns the installed configuration and
  validation state.
- `POST /control/dhcp/smart/set_config` validates and installs a complete
  configuration subtree, rejecting invalid submissions atomically.

The UI edits templates and policies against its local state and installs the
full configuration through `set_config`. A rejected edit surfaces the server's
validation error and the store resynchronizes from the status endpoint. The UI
needs a template list/editor and a policy assignment control; it must not add
a template field to the existing static lease CRUD request.

## Validation and failure handling

Validate enabled configuration before constructing a manager:

- Template IDs are non-empty and unique.
- DNS servers and default gateways are valid IPv4 addresses.
- DNS server lists are non-empty and contain no duplicates.
- Lease durations are positive whole-second values representable by the
  existing DHCPv4 lease duration field.
- Policy MACs parse as valid hardware addresses and canonical keys are unique.
- Policy template IDs exist.

An invalid or unavailable manager is never installed over a valid one.
Existing DHCP continues with global options. No Smart DHCP code may enable
forwarding or NAT, modify route tables, or forward device traffic.

## Testing strategy

### `internal/smartdhcp` tests

Test validation and resolution without sleeps or network dependencies:

- duplicate and empty template IDs;
- invalid IPv4 values and lease durations;
- duplicate policies, unknown templates, and invalid MACs;
- equivalent MAC spellings resolving to one policy;
- policy selection versus unmapped returning no resolution;
- disabled manager returning no resolution; and
- mutation of a returned DNS slice not changing manager state.

### DHCP packet tests

Extend `internal/dhcpd` tests to verify:

- global options are assembled before Smart DHCP values;
- a policy template replaces Options 3, 6, and 51;
- an unmapped MAC keeps global options;
- each replaced code appears once;
- unrelated options remain unchanged;
- disabled, invalid, or unavailable Smart DHCP preserves global behavior; and
- only OFFER and ACK are changed, with NAK explicitly covered.

Add the same focused adapter test when `internal/dhcpsvc` is integrated.

### API and UI tests

Test authenticated status and set-config round trips, atomic rejection of
semantically invalid updates, persistence, generated API usage, and the UI's
invalid banner state. Existing static lease CRUD regression tests must
continue to pass unchanged.

## Implementation sequence

1. Add `internal/smartdhcp` configuration types, canonical MAC handling,
   validation, manager, and unit tests.
1. Add the optional `dhcp.smart` configuration subtree and a runtime-only
   manager reference without changing `Lease`.
1. Add the `internal/dhcpd` adapter at the end of `updateOptions`, with packet
   tests for precedence and message types.
1. Add the OpenAPI operations and regenerate the client.
1. Add the template and policy UI, then test persistence and disabled
   behavior.
1. Add the same thin adapter to `internal/dhcpsvc` only when that server is
   activated.

## Future work

Automatic health probing, automatic failover/failback, Gateway Group state,
DHCPv6, and FORCERENEW are explicitly outside Phase 1. A future feature would
need a separate accepted requirements document and must not be represented by
Phase 1 fields, manager state, or integration seams.
