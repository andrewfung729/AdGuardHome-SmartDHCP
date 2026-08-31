//go:build darwin || freebsd || linux || openbsd

package dhcpd

import (
	"encoding/json"
	"net/http"
	"net/netip"
	"slices"
	"time"

	"github.com/AdguardTeam/AdGuardHome/internal/aghhttp"
	"github.com/AdguardTeam/AdGuardHome/internal/smartdhcp"
)

// smartDHCPClientTemplateJSON is the JSON form of a DHCP Client Template.  The
// lease duration is expressed in whole seconds on the wire.
type smartDHCPClientTemplateJSON struct {
	ID             string       `json:"id"`
	DNSServers     []netip.Addr `json:"dns_servers"`
	DefaultGateway netip.Addr   `json:"default_gateway"`
	LeaseDuration  uint32       `json:"lease_duration"`
}

// toClientTemplate converts the JSON form to the Smart DHCP configuration type.
func (j *smartDHCPClientTemplateJSON) toClientTemplate() smartdhcp.ClientTemplate {
	if j == nil {
		return smartdhcp.ClientTemplate{}
	}

	return smartdhcp.ClientTemplate{
		ID:             smartdhcp.TemplateID(j.ID),
		DNSServers:     slices.Clone(j.DNSServers),
		DefaultGateway: j.DefaultGateway,
		LeaseDuration:  time.Duration(j.LeaseDuration) * time.Second,
	}
}

// clientTemplateToJSON converts a Smart DHCP Client Template to its JSON form.
func clientTemplateToJSON(t smartdhcp.ClientTemplate) smartDHCPClientTemplateJSON {
	return smartDHCPClientTemplateJSON{
		ID:             string(t.ID),
		DNSServers:     slices.Clone(t.DNSServers),
		DefaultGateway: t.DefaultGateway,
		LeaseDuration:  uint32(t.LeaseDuration / time.Second),
	}
}

// smartDHCPPolicyJSON is the JSON form of a Device DHCP Policy.
type smartDHCPPolicyJSON struct {
	MAC      string `json:"mac"`
	Template string `json:"template"`
}

// toDeviceDHCPPolicy converts the JSON form to the Smart DHCP configuration
// type.
func (j *smartDHCPPolicyJSON) toDeviceDHCPPolicy() smartdhcp.DeviceDHCPPolicy {
	if j == nil {
		return smartdhcp.DeviceDHCPPolicy{}
	}

	return smartdhcp.DeviceDHCPPolicy{
		MAC:      j.MAC,
		Template: smartdhcp.TemplateID(j.Template),
	}
}

// policyToJSON converts a Smart DHCP Device DHCP Policy to its JSON form.
func policyToJSON(p smartdhcp.DeviceDHCPPolicy) smartDHCPPolicyJSON {
	return smartDHCPPolicyJSON{
		MAC:      p.MAC,
		Template: string(p.Template),
	}
}

// smartDHCPConfigJSON is the request body for /control/dhcp/smart/set_config.
type smartDHCPConfigJSON struct {
	Enabled   bool                          `json:"enabled"`
	Templates []smartDHCPClientTemplateJSON `json:"templates"`
	Policies  []smartDHCPPolicyJSON         `json:"policies"`
}

// toConfig converts the JSON form to the Smart DHCP configuration type.
func (j *smartDHCPConfigJSON) toConfig() smartdhcp.Config {
	if j == nil {
		return smartdhcp.Config{}
	}

	templates := make([]smartdhcp.ClientTemplate, 0, len(j.Templates))
	for _, t := range j.Templates {
		templates = append(templates, t.toClientTemplate())
	}

	policies := make([]smartdhcp.DeviceDHCPPolicy, 0, len(j.Policies))
	for _, p := range j.Policies {
		policies = append(policies, p.toDeviceDHCPPolicy())
	}

	return smartdhcp.Config{
		Enabled:   j.Enabled,
		Templates: templates,
		Policies:  policies,
	}
}

// smartDHCPStatusJSON is the response for /control/dhcp/smart/status.
type smartDHCPStatusJSON struct {
	Enabled   bool                          `json:"enabled"`
	Valid     bool                          `json:"valid"`
	Templates []smartDHCPClientTemplateJSON `json:"templates"`
	Policies  []smartDHCPPolicyJSON         `json:"policies"`
}

// v4ServerSmart is the subset of *v4Server needed by the Smart DHCP handlers.
// It is satisfied by *v4Server on unix builds.
type v4ServerSmart interface {
	// smartSnapshot returns a consistent copy of the installed Smart DHCP
	// configuration and the runtime validity flag.  It is safe for concurrent
	// use.
	smartSnapshot() smartSnapshot
	// applySmartConfig replaces the installed Smart DHCP configuration with
	// cfg and rebuilds the runtime Manager.  It is safe for concurrent use.
	applySmartConfig(cfg smartdhcp.Config) (err error)
}

// smartSnapshot is a consistent point-in-time view of the Smart DHCP state,
// captured under the v4Server's leasesLock.
type smartSnapshot struct {
	enabled bool
	valid   bool
	config  smartdhcp.Config
}

// smartV4 returns the *v4Server behind s.srv4 as a v4ServerSmart, or false if
// the running DHCPv4 server does not support Smart DHCP (for example, on
// Windows).
func (s *server) smartV4() (v4 v4ServerSmart, ok bool) {
	v4, ok = s.srv4.(v4ServerSmart)
	return v4, ok
}

// requireSmartV4 writes a 501 response and returns false when the running
// DHCPv4 server does not support Smart DHCP.  Otherwise it returns the
// v4ServerSmart and true.
func (s *server) requireSmartV4(
	w http.ResponseWriter,
	r *http.Request,
) (v4 v4ServerSmart, ok bool) {
	v4, ok = s.smartV4()
	if !ok {
		aghhttp.ErrorAndLog(
			r.Context(),
			s.conf.Logger,
			r,
			w,
			http.StatusNotImplemented,
			"smart dhcp is not supported on this platform",
		)

		return nil, false
	}

	return v4, true
}

// handleSmartDHCPStatus is the handler for GET /control/dhcp/smart/status.
func (s *server) handleSmartDHCPStatus(w http.ResponseWriter, r *http.Request) {
	v4, ok := s.requireSmartV4(w, r)
	if !ok {
		return
	}

	snap := v4.smartSnapshot()
	resp := smartStatusFromSnapshot(snap)

	aghhttp.WriteJSONResponseOK(r.Context(), s.conf.Logger, w, r, resp)
}

// smartStatusFromSnapshot builds the JSON status response from a snapshot.
func smartStatusFromSnapshot(snap smartSnapshot) *smartDHCPStatusJSON {
	templates := make([]smartDHCPClientTemplateJSON, 0, len(snap.config.Templates))
	for _, t := range snap.config.Templates {
		templates = append(templates, clientTemplateToJSON(t))
	}

	policies := make([]smartDHCPPolicyJSON, 0, len(snap.config.Policies))
	for _, p := range snap.config.Policies {
		policies = append(policies, policyToJSON(p))
	}

	return &smartDHCPStatusJSON{
		Enabled:   snap.enabled,
		Valid:     snap.valid,
		Templates: templates,
		Policies:  policies,
	}
}

// handleSmartDHCPSetConfig is the handler for POST
// /control/dhcp/smart/set_config.
func (s *server) handleSmartDHCPSetConfig(w http.ResponseWriter, r *http.Request) {
	v4, ok := s.requireSmartV4(w, r)
	if !ok {
		return
	}

	req := &smartDHCPConfigJSON{}
	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		aghhttp.ErrorAndLog(
			r.Context(),
			s.conf.Logger,
			r,
			w,
			http.StatusBadRequest,
			"decoding smart dhcp config: %s",
			err,
		)

		return
	}

	if err := v4.applySmartConfig(req.toConfig()); err != nil {
		aghhttp.ErrorAndLog(r.Context(), s.conf.Logger, r, w, http.StatusBadRequest, "%s", err)

		return
	}

	s.conf.ConfModifier.Apply(r.Context())
}
