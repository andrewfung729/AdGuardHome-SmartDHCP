package smartdhcp

import (
	"net"
	"slices"

	"github.com/AdguardTeam/golibs/errors"
)

// Manager is an immutable, concurrency-safe Smart DHCP resolver.  It owns the
// canonical MAC policy index.  A new Manager is built when the configuration
// changes; the packet path never observes a partially built Manager.
type Manager struct {
	enabled   bool
	templates map[TemplateID]ClientTemplate
	policies  map[MACKey]TemplateID
}

// New builds a Manager from c.  A disabled configuration produces an inert
// Manager that never resolves.  A nil configuration is rejected.  An enabled
// but semantically invalid configuration is rejected without replacing any
// existing Manager.
func New(c *Config) (m *Manager, err error) {
	if c == nil {
		return nil, errors.Error("nil configuration")
	}

	if !c.Enabled {
		return &Manager{}, nil
	}

	if err = c.Validate(); err != nil {
		return nil, err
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

	for _, p := range c.Policies {
		key, kerr := CanonicalMAC(p.MAC)
		if kerr != nil {
			return nil, kerr
		}

		m.policies[key] = p.Template
	}

	return m, nil
}

// Resolve returns the DHCP Client Template values selected for mac.  A MAC
// with no policy, or a disabled or nil Manager, returns ok == false so the
// caller preserves global DHCP behavior.
func (m *Manager) Resolve(mac net.HardwareAddr) (r Resolution, ok bool) {
	if m == nil || !m.enabled {
		return Resolution{}, false
	}

	key, err := CanonicalMAC(mac.String())
	if err != nil {
		return Resolution{}, false
	}

	id, matched := m.policies[key]
	if !matched {
		return Resolution{}, false
	}

	template := m.templates[id]

	return Resolution{
		DefaultGateway: template.DefaultGateway,
		DNSServers:     slices.Clone(template.DNSServers),
		LeaseDuration:  template.LeaseDuration,
	}, true
}
