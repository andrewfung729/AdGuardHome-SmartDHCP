# Smart DHCP technical design

- Status: Accepted Phase 1 design
- Scope: DHCPv4 DHCP Client Templates
- Last updated: 2026-08-30
- Requirements: [Smart DHCP product requirements](smart-dhcp-requirements.md)
- Domain language: [Smart DHCP context](./CONTEXT.md)
- Architecture decision: [Keep Smart DHCP out of the data
  plane](adr/0001-keep-smart-dhcp-out-of-the-data-plane.md)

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
to a complete DHCP Client Template. It does not inspect or modify leases, send
network probes, forward user traffic, or change host routing. The DHCP server
owns packet construction; `internal/smartdhcp` owns configuration validation,
canonical MAC indexing, and template resolution.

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
- **Configuration:** `internal/home/config.go` and
  `internal/dhcpd/config.go` own the `dhcp.smart` subtree and runtime-only
  manager reference.
- **Lease model:** `internal/dhcpsvc/lease.go` remains unchanged. A Reservation
  is evidence for policy administration, not policy storage.
- **HTTP contract:** `openapi/openapi.yaml` is the source for generated
  `client_v2` API calls.
- **Frontend:** `client_v2` provides template and policy administration UI.
- **Lease persistence:** `data/leases.json` remains reserved for lease and
  Reservation data.

Do not rename upstream DHCP types or move policy lookup into either DHCP
package. This keeps the integration small and makes the later
`internal/dhcpsvc` transition a consumer change.

## Module boundary

### Public package surface

`internal/smartdhcp` should have one concrete production entry point. An
exported consumer-owned interface is unnecessary: there is one implementation,
and adding an interface would make the boundary shallower without replacing a
real dependency. A DHCP package may define a private local interface in tests
if that makes its adapter easier to isolate.

A minimal package surface is:

```go
package smartdhcp

import (
    "fmt"
    "net"
    "net/netip"
    "slices"
    "time"

    "github.com/AdguardTeam/golibs/netutil"
)

type TemplateID string
type macKey string

type Config struct {
    Enabled         bool                `yaml:"enabled"`
    DefaultTemplate TemplateID          `yaml:"default_template"`
    Templates       []ClientTemplate    `yaml:"templates"`
    Policies        []DeviceDHCPPolicy `yaml:"policies"`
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

type BuildReport struct {
    OrphanPolicies []DeviceDHCPPolicy
}

type Manager struct {
    enabled         bool
    defaultTemplate ClientTemplate
    templates       map[TemplateID]ClientTemplate
    policies        map[macKey]TemplateID
}

func New(c *Config, reservationMACs []net.HardwareAddr) (
    *Manager, BuildReport, error,
) {
    var report BuildReport
    if c == nil {
        return nil, report, fmt.Errorf("nil configuration")
    }
    if !c.Enabled {
        return &Manager{}, report, nil
    }
    if err := c.Validate(); err != nil {
        return nil, report, err
    }

    reservationKeys := make(map[macKey]struct{}, len(reservationMACs))
    for _, mac := range reservationMACs {
        if key, err := canonicalMAC(mac.String()); err == nil {
            reservationKeys[key] = struct{}{}
        }
    }

    m := &Manager{
        enabled:   true,
        templates: make(map[TemplateID]ClientTemplate, len(c.Templates)),
        policies:  make(map[macKey]TemplateID, len(c.Policies)),
    }
    for _, t := range c.Templates {
        t.DNSServers = slices.Clone(t.DNSServers)
        m.templates[t.ID] = t
    }
    m.defaultTemplate = m.templates[c.DefaultTemplate]
    for _, p := range c.Policies {
        key, err := canonicalMAC(p.MAC)
        if err != nil {
            return nil, report, err
        }
        if _, active := reservationKeys[key]; !active {
            report.OrphanPolicies = append(report.OrphanPolicies, p)
            continue
        }
        m.policies[key] = p.Template
    }

    return m, report, nil
}

func (m *Manager) Resolve(mac net.HardwareAddr) (Resolution, bool) {
    if m == nil || !m.enabled {
        return Resolution{}, false
    }
    key, err := canonicalMAC(mac.String())
    if err != nil {
        return Resolution{}, false
    }
    template := m.defaultTemplate
    if id, ok := m.policies[key]; ok {
        template = m.templates[id]
    }

    return Resolution{
        DefaultGateway: template.DefaultGateway,
        DNSServers:     slices.Clone(template.DNSServers),
        LeaseDuration:  template.LeaseDuration,
    }, true
}

func canonicalMAC(raw string) (macKey, error) {
    mac, err := net.ParseMAC(raw)
    if err != nil {
        return "", fmt.Errorf("invalid MAC %q: %w", raw, err)
    }
    if err := netutil.ValidateMAC(mac); err != nil {
        return "", fmt.Errorf("invalid MAC %q: %w", raw, err)
    }
    return macKey(mac.String()), nil
}
```

The example uses `net.ParseMAC` before `HardwareAddr.String()`, so equivalent
input spellings produce one lowercase, colon-separated `macKey`. `netutil` is
the repository's existing MAC validator. `New` receives only standard-library
MAC values for the currently known DHCP Reservations. It puts only policies
whose canonical MAC is in that reservation set into the immutable index and
returns the other policies in `BuildReport.OrphanPolicies`.

`Resolve` performs only a map lookup; it does not consult a lease database or
perform I/O. The returned DNS slice is a copy. The concrete `Manager` is
immutable and has no workers, sockets, counters, or `Start`/`Shutdown` methods.
A new manager is built when configuration or reservation membership changes.

The manager construction boundary is deliberately outside the DHCP package's
lease types:

```go
func buildSmartManager(
    conf *smartdhcp.Config,
    reservationMACs []net.HardwareAddr,
) (*smartdhcp.Manager, smartdhcp.BuildReport, error) {
    return smartdhcp.New(conf, reservationMACs)
}
```

The caller obtains `reservationMACs` from the current static Reservations after
lease loading. The Smart DHCP package only sees `[]net.HardwareAddr`.

### Package layout

Keep the package shallow and boring:

```text
internal/smartdhcp/
├── config.go       # Config, template and policy types, validation
├── manager.go      # Manager construction and Resolve
└── smartdhcp_test.go
```

The package must not import `internal/dhcpd` or `internal/dhcpsvc`.
DHCP-specific
option code stays in the consuming DHCP package.

## Configuration and persistence

Store administrator intent under the optional `dhcp.smart` subtree. The
following illustrates the complete Phase 1 shape:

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
    default_template: home
    templates:
      - id: home
        dns_servers: [192.168.1.1]
        default_gateway: 192.168.1.1
        lease_duration: 86400s
      - id: vpn
        dns_servers: [192.168.1.10, 192.168.1.11]
        default_gateway: 192.168.1.2
        lease_duration: 120s
    policies:
      - mac: aa:bb:cc:dd:ee:ff
        template: vpn
```

The exact parent field follows the existing `ServerConfig` layout. The
runtime-only `*smartdhcp.Manager` reference must use `yaml:"-" json:"-"` and
must not be serialized.

`dhcp.smart` is absent or `enabled: false` by default. A disabled configuration
must not require templates or policies and must not change existing DHCP
behavior. Enabled configuration requires a non-empty default template, unique
IDs, complete templates, valid policies, and unique canonical MAC keys.

Policies are persisted with Smart DHCP configuration, not in `leases.json`.
The `Lease` type remains the existing MAC, IP, hostname, expiry, and static flag
model. A policy's MAC must be cross-validated against the current DHCP
Reservations by the owning configuration/API layer:

- `internal/smartdhcp` validates syntax and template references without
  importing lease code.
- The policy API rejects a MAC that has no DHCP Reservation.
- A policy loaded after its reservation was removed is reported in the
  `BuildReport`, excluded from the index, and never resolved.
- Deleting or changing a reservation never changes another policy, including
  when an IP is reused.

The DHCP lifecycle owns a rebuild operation. Before lease data is loaded, the
atomic manager pointer is nil and global options are used. After leases load,
the lifecycle collects current static Reservation MACs and calls
`smartdhcp.New(&config, reservationMACs)`. It logs every orphan in the returned
report and stores the resulting manager. Add, update, and remove Reservation
operations repeat the same rebuild with the new MAC set. A semantic validation
failure leaves the previous manager in place; at startup, no manager means
global behavior.

Runtime installation is all-or-nothing: validate the candidate, cross-check
Reservations, build its complete immutable index, and then publish it. The
existing `agh.ConfigModifier.Apply(ctx)` remains responsible for configuration
persistence. It returns no error and logs write failures, so this design does
not promise persistence rollback or I/O atomicity without a separate upstream
change.

## Resolution algorithm

For an enabled, valid manager:

1. Canonicalize the request MAC by parsing it and using
   `HardwareAddr.String()`.
1. Look up the MAC in the policy index.
1. If an active policy exists, select its referenced template.
1. Otherwise select the configured Default DHCP Client Template.
1. Return copies of the selected template's DNS values and its three option
   values.

An unmapped MAC receives the default template even when it has no reservation.
The reservation restriction applies to creating Device DHCP Policies, not to
using the default template. An orphan policy is treated as unmapped.

## DHCPv4 option application

### Runtime manager lifecycle

The current DHCP server owns the runtime pointer. Use an atomic pointer so the
packet path never observes a partially built manager:

```go
type v4Server struct {
    smartManager atomic.Pointer[smartdhcp.Manager]
}

func (s *v4Server) rebuildSmartManager(
    conf *smartdhcp.Config,
    reservationMACs []net.HardwareAddr,
) {
    manager, report, err := smartdhcp.New(conf, reservationMACs)
    if err != nil {
        log.Error("smart DHCP configuration: %s", err)
        return
    }
    for _, policy := range report.OrphanPolicies {
        log.Warn("smart DHCP policy is orphaned: mac=%s", policy.MAC)
    }
    if !conf.Enabled {
        s.smartManager.Store(nil)
        return
    }
    s.smartManager.Store(manager)
}
```

The server starts with a nil pointer while `leases.json` is loading. After
static Reservations are available, call `rebuildSmartManager`. Call it again
after each Reservation add, update, or removal. A failed rebuild does not
replace the previous manager. The implementation imports `sync/atomic` in the
DHCP package; Smart DHCP itself remains independent of DHCP types.

### Current `internal/dhcpd` path

In `internal/dhcpd/v4_unix.go`, `handle` calls `s.updateOptions(req, resp)`
after a successful DISCOVER or REQUEST handler. The handler sets the response
message type to OFFER or ACK. Error handling returns before `updateOptions` and
`packetHandler` subsequently writes a NAK. `updateOptions` currently:

1. updates the global lease duration;
1. adds requested implicit options; and
1. applies explicit configured options, including deletions.

Append the Smart DHCP adapter after those operations:

```go
func (s *v4Server) updateOptions(req, resp *dhcpv4.DHCPv4) {
    // Existing global option assembly remains first.
    resp.UpdateOption(dhcpv4.OptIPAddressLeaseTime(s.conf.leaseTime))
    for _, code := range req.ParameterRequestList() {
        if val := s.implicitOpts.Get(code); val != nil {
            resp.UpdateOption(dhcpv4.OptGeneric(code, val))
        }
    }
    for code, val := range s.explicitOpts {
        if val != nil {
            resp.Options[code] = val
        } else {
            delete(resp.Options, code)
        }
    }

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

`isOfferOrAck` must inspect the response DHCP message type and accept only
`dhcpv4.MessageTypeOffer` and `dhcpv4.MessageTypeAck`:

```go
func isOfferOrAck(resp *dhcpv4.DHCPv4) bool {
    switch resp.MessageType() {
    case dhcpv4.MessageTypeOffer, dhcpv4.MessageTypeAck:
        return true
    default:
        return false
    }
}
```

This check is intentional even though the current NAK path returns before
`updateOptions`: it protects the adapter if call order changes and makes the
invariant testable.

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

`UpdateOption` replaces the existing option code, so the final response has one
Option 3, one Option 6, and one Option 51. It does not touch other options.
The manager is injected through a runtime-only field on the v4 server
configuration; it is not part of YAML or JSON serialization.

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
| Explicit global DHCP option   | Used only when Smart DHCP is not applied. |
| Implicit AdGuard Home option  | Used only when no higher value exists.    |

There is no separate precedence between policy and default: the policy chooses
the template, and the default is used when no active policy chooses one.

## HTTP and UI integration

Keep Smart DHCP operations separate from static lease CRUD. Add them to
`openapi/openapi.yaml` and regenerate the `client_v2` client with the
repository's orval command. Do not hand-write generated calls or add direct
`fetch` calls in the UI.

The minimal authenticated API needs operations to:

- read, validate, and install Smart DHCP configuration;
- create, update, and delete a DHCP Client Template;
- set and remove a Device DHCP Policy by canonical MAC; and
- report validation status and the effective default template.

The UI needs a template list/editor, a default-template selector, and a policy
assignment control available only for DHCP Reservations. It must show the
policy's effective template and distinguish an unmapped device (default) from
an orphan policy (inactive). Updating a policy must not resubmit or alter the
static lease request/response shape.

## Validation and failure handling

Validate enabled configuration before constructing a manager:

- Template IDs are non-empty and unique.
- `default_template` names an existing template.
- DNS servers and default gateways are valid IPv4 addresses.
- DNS server lists are non-empty and contain no duplicates.
- Lease durations are positive whole-second values representable by the
  existing DHCPv4 lease duration field.
- Policy MACs parse as valid hardware addresses and canonical keys are unique.
- Policy template IDs exist.
- API-created policy MACs have DHCP Reservations.

An invalid or unavailable manager is never installed over a valid one. Existing
DHCP continues with global options. A malformed disabled subtree may be
reported to the configuration UI, but it must not alter the disabled behavior.
No Smart DHCP code may enable forwarding or NAT, modify route tables, or
forward device traffic.

## Testing strategy

### `internal/smartdhcp` tests

Test validation and resolution without sleeps or network dependencies:

- duplicate and empty template IDs;
- missing or invalid default template;
- invalid IPv4 values and lease durations;
- duplicate policies, unknown templates, and invalid MACs;
- equivalent MAC spellings resolving to one policy;
- policy selection versus default selection;
- orphan policies excluded by the cross-validation boundary;
- disabled manager returning no resolution; and
- mutation of a returned DNS slice not changing manager state.

### DHCP packet tests

Extend `internal/dhcpd` tests to verify:

- global options are assembled before Smart DHCP values;
- a policy template replaces Options 3, 6, and 51;
- an unmapped MAC receives the default template;
- each replaced code appears once;
- unrelated options remain unchanged;
- disabled, invalid, or unavailable Smart DHCP preserves global behavior; and
- only OFFER and ACK are changed, with NAK explicitly covered.

Add the same focused adapter test when `internal/dhcpsvc` is integrated.

### API and UI tests

Test authenticated template and policy CRUD, reservation cross-validation,
semantic invalid updates, persistence round trips, generated API usage, and the
UI's default/inactive policy states. Existing static lease CRUD regression tests
must continue to pass unchanged.

## Implementation sequence

1. Add `internal/smartdhcp` configuration types, canonical MAC handling,
   validation, manager, and unit tests.
1. Add the optional `dhcp.smart` configuration subtree and a runtime-only
   manager reference without changing `Lease`.
1. Add the `internal/dhcpd` adapter at the end of `updateOptions`, with packet
   tests for precedence and message types.
1. Add authenticated OpenAPI operations and regenerate the client.
1. Add the mandatory template and reservation-policy UI, then test persistence
   and disabled behavior.
1. Add the same thin adapter to `internal/dhcpsvc` only when that server is
   activated.

## Future work

Automatic health probing, automatic failover/failback, Gateway Group state,
DHCPv6, and FORCERENEW are explicitly outside Phase 1. A future feature would
need a separate accepted requirements document and must not be represented by
Phase 1 fields, manager state, or integration seams.
