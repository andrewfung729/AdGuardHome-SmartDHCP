package smartdhcp

import (
	"net"
	"slices"

	"github.com/AdguardTeam/golibs/errors"
)

// Manager is an immutable, concurrency-safe Smart DHCP resolver.  It owns the
// canonical MAC policy index and the selected Default DHCP Client Template.  A
// new Manager is built when configuration or DHCP Reservation membership
// changes; the packet path never observes a partially built Manager.
type Manager struct {
	enabled         bool
	defaultTemplate ClientTemplate
	templates       map[TemplateID]ClientTemplate
	policies        map[MACKey]TemplateID
}

// New builds a Manager from c and the currently known DHCP Reservation MACs.
// Policies whose canonical MAC has no matching reservation are returned in the
// BuildReport as orphans and are excluded from the index.  A disabled
// configuration produces an inert Manager that never resolves.  A nil
// configuration is rejected.  An enabled but semantically invalid
// configuration is rejected without replacing any existing Manager.
func New(c *Config, reservationMACs []net.HardwareAddr) (m *Manager, report BuildReport, err error) {
	if c == nil {
		return nil, report, errors.Error("nil configuration")
	}

	if !c.Enabled {
		return &Manager{}, report, nil
	}

	if err = c.Validate(); err != nil {
		return nil, report, err
	}

	reservationKeys := make(map[MACKey]struct{}, len(reservationMACs))
	for _, mac := range reservationMACs {
		if key, kerr := CanonicalMAC(mac.String()); kerr == nil {
			reservationKeys[key] = struct{}{}
		}
	}

	m = &Manager{
		enabled:   true,
		templates: make(map[TemplateID]ClientTemplate, len(c.Templates)),
		policies:  make(map[MACKey]TemplateID, len(c.Policies)),
	}

	for _, t := range c.Templates {
		t.DNSServers = slices.Clone(t.DNSServers)
		m.templates[t.ID] = t
	}

	m.defaultTemplate = m.templates[c.DefaultTemplate]

	for _, p := range c.Policies {
		key, kerr := CanonicalMAC(p.MAC)
		if kerr != nil {
			return nil, report, kerr
		}

		if _, active := reservationKeys[key]; !active {
			report.OrphanPolicies = append(report.OrphanPolicies, p)
			continue
		}

		m.policies[key] = p.Template
	}

	return m, report, nil
}

// Resolve returns the DHCP Client Template values selected for mac.  An
// unmapped MAC receives the Default DHCP Client Template.  An orphan policy is
// treated as unmapped.  A disabled or nil Manager returns ok == false so the
// caller preserves global DHCP behavior.
func (m *Manager) Resolve(mac net.HardwareAddr) (r Resolution, ok bool) {
	if m == nil || !m.enabled {
		return Resolution{}, false
	}

	key, err := CanonicalMAC(mac.String())
	if err != nil {
		return Resolution{}, false
	}

	template := m.defaultTemplate
	if id, matched := m.policies[key]; matched {
		template = m.templates[id]
	}

	return Resolution{
		DefaultGateway: template.DefaultGateway,
		DNSServers:     slices.Clone(template.DNSServers),
		LeaseDuration:  template.LeaseDuration,
	}, true
}
