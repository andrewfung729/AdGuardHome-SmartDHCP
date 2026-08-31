// Package smartdhcp owns Smart DHCP configuration validation, canonical MAC
// indexing, and DHCP Client Template resolution.  It must not import the
// existing DHCP packages; DHCP-specific option application stays in the
// consuming DHCP package.
package smartdhcp

import (
	"fmt"
	"net"
	"net/netip"
	"time"

	"github.com/AdguardTeam/golibs/errors"
	"github.com/AdguardTeam/golibs/netutil"
)

// TemplateID identifies a DHCP Client Template within a Smart DHCP
// configuration.
type TemplateID string

// MACKey is the canonical, lowercase, colon-separated form of a MAC address
// used as the policy index key.
type MACKey string

// Config is the administrator-facing Smart DHCP configuration subtree stored
// under dhcp.smart.
type Config struct {
	// Enabled switches Smart DHCP on.  A disabled configuration must not
	// require templates or policies and must not change existing DHCP
	// behavior.
	Enabled bool `yaml:"enabled" json:"enabled"`

	// DefaultTemplate names the DHCP Client Template applied to any MAC that
	// is not matched by an active Device DHCP Policy.  It must reference an
	// existing template when Enabled is true.
	DefaultTemplate TemplateID `yaml:"default_template" json:"default_template"`

	// Templates is the list of named DHCP Client Templates.
	Templates []ClientTemplate `yaml:"templates" json:"templates"`

	// Policies maps canonical MAC addresses to DHCP Client Templates.  The
	// policy table is persisted separately from DHCP Reservations and leases.
	Policies []DeviceDHCPPolicy `yaml:"policies" json:"policies"`
}

// ClientTemplate is a named, reusable set of DHCPv4 option values: DNS Server
// Override, Gateway, and Lease Duration.
type ClientTemplate struct {
	// ID is the unique, non-empty template identifier.
	ID TemplateID `yaml:"id" json:"id"`

	// DNSServers is the non-empty, duplicate-free list of IPv4 DNS server
	// overrides advertised as DHCP Option 6.
	DNSServers []netip.Addr `yaml:"dns_servers" json:"dns_servers"`

	// DefaultGateway is the IPv4 default gateway advertised as DHCP Option 3.
	DefaultGateway netip.Addr `yaml:"default_gateway" json:"default_gateway"`

	// LeaseDuration is the positive whole-second lease duration advertised as
	// DHCP Option 51.
	LeaseDuration time.Duration `yaml:"lease_duration" json:"lease_duration"`
}

// DeviceDHCPPolicy maps a canonical MAC address to a DHCP Client Template.
type DeviceDHCPPolicy struct {
	// MAC is the raw MAC address string.  It is canonicalized before indexing.
	MAC string `yaml:"mac" json:"mac"`

	// Template is the referenced DHCP Client Template ID.
	Template TemplateID `yaml:"template" json:"template"`
}

// Resolution is the complete set of DHCPv4 option values selected for a
// client.  The DNS slice is a copy and may be mutated by the caller without
// affecting Manager state.
type Resolution struct {
	DefaultGateway netip.Addr
	DNSServers     []netip.Addr
	LeaseDuration  time.Duration
}

// BuildReport describes the result of building a Manager, including policies
// that could not be applied because their MAC has no matching DHCP Reservation.
type BuildReport struct {
	// OrphanPolicies lists Device DHCP Policies whose canonical MAC has no
	// matching DHCP Reservation.  They are excluded from the index and never
	// resolved.
	OrphanPolicies []DeviceDHCPPolicy
}

// Validate returns an error if an enabled configuration is semantically
// invalid.  A disabled configuration returns nil; the caller treats a disabled
// configuration as valid-but-inert.
func (c *Config) Validate() (err error) {
	if c == nil {
		return errors.Error("nil configuration")
	}

	if !c.Enabled {
		return nil
	}

	defer func() { err = errors.Annotate(err, "smart dhcp: %w") }()

	if c.DefaultTemplate == "" {
		return errors.Error("default template is empty")
	}

	templates, err := c.validateTemplates()
	if err != nil {
		return err
	}

	if _, ok := templates[c.DefaultTemplate]; !ok {
		return fmt.Errorf("default template %q: %w", c.DefaultTemplate, errors.Error("not found"))
	}

	return c.validatePolicies(templates)
}

// validateTemplates validates each template and returns a map indexed by ID.
func (c *Config) validateTemplates() (templates map[TemplateID]ClientTemplate, err error) {
	templates = make(map[TemplateID]ClientTemplate, len(c.Templates))
	for _, t := range c.Templates {
		if err = validateTemplate(t); err != nil {
			return nil, fmt.Errorf("template %q: %w", t.ID, err)
		}

		if _, dup := templates[t.ID]; dup {
			return nil, fmt.Errorf("template %q: %w", t.ID, errors.ErrDuplicated)
		}

		templates[t.ID] = t
	}

	return templates, nil
}

// validatePolicies validates policies against the supplied template map.
func (c *Config) validatePolicies(templates map[TemplateID]ClientTemplate) (err error) {
	policyMACs := make(map[MACKey]struct{}, len(c.Policies))
	for i, p := range c.Policies {
		key, perr := CanonicalMAC(p.MAC)
		if perr != nil {
			return fmt.Errorf("policy %d: %w", i, perr)
		}

		if _, ok := templates[p.Template]; !ok {
			return fmt.Errorf("policy %d: template %q: %w", i, p.Template, errors.Error("not found"))
		}

		if _, dup := policyMACs[key]; dup {
			return fmt.Errorf("policy %d: mac %q: %w", i, p.MAC, errors.ErrDuplicated)
		}

		policyMACs[key] = struct{}{}
	}

	return nil
}

// validateTemplate returns an error if t is not a valid DHCP Client Template.
func validateTemplate(t ClientTemplate) (err error) {
	if t.ID == "" {
		return errors.Error("empty id")
	}

	if len(t.DNSServers) == 0 {
		return errors.Error("dns servers are empty")
	}

	seen := make(map[netip.Addr]struct{}, len(t.DNSServers))
	for i, addr := range t.DNSServers {
		if err = ensureV4(addr, "dns server"); err != nil {
			return fmt.Errorf("dns server %d: %w", i, err)
		}

		if _, dup := seen[addr]; dup {
			return fmt.Errorf("dns server %d: %w", i, errors.ErrDuplicated)
		}

		seen[addr] = struct{}{}
	}

	if err = ensureV4(t.DefaultGateway, "default gateway"); err != nil {
		return err
	}

	if t.LeaseDuration <= 0 {
		return errors.Error("lease duration must be positive")
	}

	if t.LeaseDuration%time.Second != 0 {
		return errors.Error("lease duration must be a whole number of seconds")
	}

	return nil
}

// ensureV4 returns an error if addr is not a valid IPv4 address.
func ensureV4(addr netip.Addr, kind string) (err error) {
	a := addr.Unmap()
	if !a.IsValid() || !a.Is4() {
		return fmt.Errorf("%s %s is not an IPv4 address", kind, addr)
	}

	return nil
}

// CanonicalMAC parses raw and returns its canonical lowercase colon-separated
// key.  Equivalent input spellings produce one key.
func CanonicalMAC(raw string) (key MACKey, err error) {
	mac, err := net.ParseMAC(raw)
	if err != nil {
		return "", fmt.Errorf("invalid MAC %q: %w", raw, err)
	}

	if err = netutil.ValidateMAC(mac); err != nil {
		return "", fmt.Errorf("invalid MAC %q: %w", raw, err)
	}

	// net.ParseMAC already normalizes to a lowercase, colon-separated form via
	// HardwareAddr.String, so equivalent spellings collapse to one key.
	return MACKey(mac.String()), nil
}
