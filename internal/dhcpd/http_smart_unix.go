//go:build darwin || freebsd || linux || openbsd

package dhcpd

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"time"

	"github.com/AdguardTeam/AdGuardHome/internal/aghhttp"
	"github.com/AdguardTeam/AdGuardHome/internal/smartdhcp"
	"github.com/AdguardTeam/golibs/errors"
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

// smartDHCPPolicyJSON is the JSON form of a Device DHCP Policy.  Active is
// read-only and reported by the status endpoint only.
type smartDHCPPolicyJSON struct {
	MAC      string `json:"mac"`
	Template string `json:"template"`
	Active   bool   `json:"active,omitempty"`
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
func policyToJSON(p smartdhcp.DeviceDHCPPolicy, active bool) smartDHCPPolicyJSON {
	return smartDHCPPolicyJSON{
		MAC:      p.MAC,
		Template: string(p.Template),
		Active:   active,
	}
}

// smartDHCPConfigJSON is the request body for /control/dhcp/smart/set_config.
type smartDHCPConfigJSON struct {
	Enabled         bool                          `json:"enabled"`
	DefaultTemplate string                        `json:"default_template"`
	Templates       []smartDHCPClientTemplateJSON `json:"templates"`
	Policies        []smartDHCPPolicyJSON         `json:"policies"`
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
		Enabled:         j.Enabled,
		DefaultTemplate: smartdhcp.TemplateID(j.DefaultTemplate),
		Templates:       templates,
		Policies:        policies,
	}
}

// smartDHCPStatusJSON is the response for /control/dhcp/smart/status.
type smartDHCPStatusJSON struct {
	Enabled         bool                          `json:"enabled"`
	Valid           bool                          `json:"valid"`
	DefaultTemplate string                        `json:"default_template"`
	Templates       []smartDHCPClientTemplateJSON `json:"templates"`
	Policies        []smartDHCPPolicyJSON         `json:"policies"`
	OrphanPolicies  []smartDHCPPolicyJSON         `json:"orphan_policies"`
}

// v4ServerSmart is the subset of *v4Server needed by the Smart DHCP handlers.
// It is satisfied by *v4Server on unix builds.
type v4ServerSmart interface {
	// smartSnapshot returns a consistent copy of the installed Smart DHCP
	// configuration, the runtime validity flag, and the active and orphan
	// policies.  It is safe for concurrent use.
	smartSnapshot() smartSnapshot
	// applySmartConfig replaces the installed Smart DHCP configuration with
	// cfg, rebuilds the runtime Manager, and returns the build report.  It is
	// safe for concurrent use.
	applySmartConfig(cfg smartdhcp.Config) (report smartdhcp.BuildReport, err error)
}

// smartSnapshot is a consistent point-in-time view of the Smart DHCP state,
// captured under the v4Server's leasesLock.
type smartSnapshot struct {
	enabled   bool
	valid     bool
	config    smartdhcp.Config
	orphans   []smartdhcp.DeviceDHCPPolicy
	reservMAC []net.HardwareAddr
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

	orphanKeys := make(map[smartdhcp.MACKey]struct{}, len(snap.orphans))
	for _, p := range snap.orphans {
		if key, err := smartdhcp.CanonicalMAC(p.MAC); err == nil {
			orphanKeys[key] = struct{}{}
		}
	}

	activePolicies := make([]smartDHCPPolicyJSON, 0, len(snap.config.Policies))
	orphanPolicies := make([]smartDHCPPolicyJSON, 0, len(snap.orphans))

	for _, p := range snap.config.Policies {
		key, err := smartdhcp.CanonicalMAC(p.MAC)
		if err != nil {
			// An invalid MAC in the installed config should not happen, since
			// validation rejects it; report it as an orphan for visibility.
			orphanPolicies = append(orphanPolicies, policyToJSON(p, false))

			continue
		}

		if _, isOrphan := orphanKeys[key]; isOrphan {
			orphanPolicies = append(orphanPolicies, policyToJSON(p, false))
		} else {
			activePolicies = append(activePolicies, policyToJSON(p, true))
		}
	}

	return &smartDHCPStatusJSON{
		Enabled:         snap.enabled,
		Valid:           snap.valid,
		DefaultTemplate: string(snap.config.DefaultTemplate),
		Templates:       templates,
		Policies:        activePolicies,
		OrphanPolicies:  orphanPolicies,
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

	if _, err := v4.applySmartConfig(req.toConfig()); err != nil {
		aghhttp.ErrorAndLog(r.Context(), s.conf.Logger, r, w, http.StatusBadRequest, "%s", err)

		return
	}

	s.conf.ConfModifier.Apply(r.Context())
}

// handleSmartDHCPAddTemplate is the handler for POST
// /control/dhcp/smart/template.
func (s *server) handleSmartDHCPAddTemplate(w http.ResponseWriter, r *http.Request) {
	v4, ok := s.requireSmartV4(w, r)
	if !ok {
		return
	}

	req := &smartDHCPClientTemplateJSON{}
	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		aghhttp.ErrorAndLog(
			r.Context(),
			s.conf.Logger,
			r,
			w,
			http.StatusBadRequest,
			"decoding smart dhcp template: %s",
			err,
		)

		return
	}

	tmpl := req.toClientTemplate()
	if err := addTemplate(v4, tmpl); err != nil {
		aghhttp.ErrorAndLog(r.Context(), s.conf.Logger, r, w, http.StatusBadRequest, "%s", err)

		return
	}

	s.conf.ConfModifier.Apply(r.Context())
}

// addTemplate validates tmpl, ensures its ID is not already present, appends it
// to the installed Smart DHCP configuration, and rebuilds the runtime Manager.
func addTemplate(v4 v4ServerSmart, tmpl smartdhcp.ClientTemplate) (err error) {
	snap := v4.smartSnapshot()
	for _, t := range snap.config.Templates {
		if t.ID == tmpl.ID {
			return fmt.Errorf("template %q: %w", tmpl.ID, errors.ErrDuplicated)
		}
	}

	cfg := snap.config
	cfg.Templates = append(cfg.Templates, tmpl)

	if _, err = v4.applySmartConfig(cfg); err != nil {
		return fmt.Errorf("adding template: %w", err)
	}

	return nil
}

// handleSmartDHCPUpdateTemplate is the handler for PUT
// /control/dhcp/smart/template/{id}.
func (s *server) handleSmartDHCPUpdateTemplate(w http.ResponseWriter, r *http.Request) {
	v4, ok := s.requireSmartV4(w, r)
	if !ok {
		return
	}

	id := r.PathValue("id")
	if id == "" {
		aghhttp.ErrorAndLog(r.Context(), s.conf.Logger, r, w, http.StatusBadRequest, "missing template id")

		return
	}

	req := &smartDHCPClientTemplateJSON{}
	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		aghhttp.ErrorAndLog(
			r.Context(),
			s.conf.Logger,
			r,
			w,
			http.StatusBadRequest,
			"decoding smart dhcp template: %s",
			err,
		)

		return
	}

	tmpl := req.toClientTemplate()
	if err := updateTemplate(v4, id, tmpl); err != nil {
		aghhttp.ErrorAndLog(r.Context(), s.conf.Logger, r, w, http.StatusBadRequest, "%s", err)

		return
	}

	s.conf.ConfModifier.Apply(r.Context())
}

// updateTemplate replaces the template with the given id, enforcing that the
// new ID does not collide with another template and that the referenced
// template exists.
func updateTemplate(v4 v4ServerSmart, id string, tmpl smartdhcp.ClientTemplate) (err error) {
	snap := v4.smartSnapshot()

	idx := slices.IndexFunc(snap.config.Templates, func(t smartdhcp.ClientTemplate) bool {
		return string(t.ID) == id
	})
	if idx < 0 {
		return fmt.Errorf("template %q: %w", id, errors.Error("not found"))
	}

	newID := string(tmpl.ID)
	if newID == "" {
		return errors.Error("empty id")
	}

	if err = validateTemplateUpdate(snap.config, idx, id, newID); err != nil {
		return err
	}

	cfg := snap.config
	cfg.Templates[idx] = tmpl

	if _, err = v4.applySmartConfig(cfg); err != nil {
		return fmt.Errorf("updating template: %w", err)
	}

	return nil
}

// validateTemplateUpdate rejects a template update whose new ID collides with
// another template, or whose rename would orphan a referencing policy or the
// default template reference.
func validateTemplateUpdate(
	cfg smartdhcp.Config,
	idx int,
	id,
	newID string,
) (err error) {
	for i, t := range cfg.Templates {
		if i == idx {
			continue
		}

		if string(t.ID) == newID {
			return fmt.Errorf("template %q: %w", newID, errors.ErrDuplicated)
		}
	}

	if newID == id {
		return nil
	}

	// Renaming a referenced template is rejected to avoid silently orphaning
	// policies or the default template reference.
	for _, p := range cfg.Policies {
		if string(p.Template) == id {
			return fmt.Errorf(
				"template %q: %w",
				id,
				errors.Error("referenced by a policy; rename not allowed"),
			)
		}
	}

	if string(cfg.DefaultTemplate) == id {
		return fmt.Errorf(
			"template %q: %w",
			id,
			errors.Error("is the default template; rename not allowed"),
		)
	}

	return nil
}

// handleSmartDHCPDeleteTemplate is the handler for DELETE
// /control/dhcp/smart/template/{id}.
func (s *server) handleSmartDHCPDeleteTemplate(w http.ResponseWriter, r *http.Request) {
	v4, ok := s.requireSmartV4(w, r)
	if !ok {
		return
	}

	id := r.PathValue("id")
	if id == "" {
		aghhttp.ErrorAndLog(r.Context(), s.conf.Logger, r, w, http.StatusBadRequest, "missing template id")

		return
	}

	if err := deleteTemplate(v4, id); err != nil {
		aghhttp.ErrorAndLog(r.Context(), s.conf.Logger, r, w, http.StatusBadRequest, "%s", err)

		return
	}

	s.conf.ConfModifier.Apply(r.Context())
}

// deleteTemplate removes the template with the given id, rejecting deletion of
// the default template or a template referenced by a policy.
func deleteTemplate(v4 v4ServerSmart, id string) (err error) {
	snap := v4.smartSnapshot()

	idx := slices.IndexFunc(snap.config.Templates, func(t smartdhcp.ClientTemplate) bool {
		return string(t.ID) == id
	})
	if idx < 0 {
		return fmt.Errorf("template %q: %w", id, errors.Error("not found"))
	}

	if string(snap.config.DefaultTemplate) == id && snap.config.Enabled {
		return fmt.Errorf("template %q: %w", id, errors.Error("is the default template"))
	}

	for _, p := range snap.config.Policies {
		if string(p.Template) == id {
			return fmt.Errorf("template %q: %w", id, errors.Error("referenced by a policy"))
		}
	}

	cfg := snap.config
	cfg.Templates = slices.Delete(cfg.Templates, idx, idx+1)

	if _, err = v4.applySmartConfig(cfg); err != nil {
		return fmt.Errorf("deleting template: %w", err)
	}

	return nil
}

// handleSmartDHCPAddPolicy is the handler for POST
// /control/dhcp/smart/policy.
func (s *server) handleSmartDHCPAddPolicy(w http.ResponseWriter, r *http.Request) {
	v4, ok := s.requireSmartV4(w, r)
	if !ok {
		return
	}

	req := &smartDHCPPolicyJSON{}
	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		aghhttp.ErrorAndLog(
			r.Context(),
			s.conf.Logger,
			r,
			w,
			http.StatusBadRequest,
			"decoding smart dhcp policy: %s",
			err,
		)

		return
	}

	policy := req.toDeviceDHCPPolicy()
	if err := addPolicy(v4, policy); err != nil {
		aghhttp.ErrorAndLog(r.Context(), s.conf.Logger, r, w, http.StatusBadRequest, "%s", err)

		return
	}

	s.conf.ConfModifier.Apply(r.Context())
}

// addPolicy validates policy, ensures its canonical MAC is not already present
// and has a matching DHCP Reservation, appends it to the installed Smart DHCP
// configuration, and rebuilds the runtime Manager.
func addPolicy(v4 v4ServerSmart, policy smartdhcp.DeviceDHCPPolicy) (err error) {
	key, err := smartdhcp.CanonicalMAC(policy.MAC)
	if err != nil {
		return err
	}

	snap := v4.smartSnapshot()

	for _, p := range snap.config.Policies {
		existingKey, kerr := smartdhcp.CanonicalMAC(p.MAC)
		if kerr == nil && existingKey == key {
			return fmt.Errorf("policy mac %q: %w", policy.MAC, errors.ErrDuplicated)
		}
	}

	if !hasReservation(snap.reservMAC, key) {
		return fmt.Errorf("policy mac %q: %w", policy.MAC, errors.Error("no matching dhcp reservation"))
	}

	cfg := snap.config
	cfg.Policies = append(cfg.Policies, policy)

	if _, err = v4.applySmartConfig(cfg); err != nil {
		return fmt.Errorf("adding policy: %w", err)
	}

	return nil
}

// handleSmartDHCPDeletePolicy is the handler for DELETE
// /control/dhcp/smart/policy/{mac}.
func (s *server) handleSmartDHCPDeletePolicy(w http.ResponseWriter, r *http.Request) {
	v4, ok := s.requireSmartV4(w, r)
	if !ok {
		return
	}

	mac := r.PathValue("mac")
	if mac == "" {
		aghhttp.ErrorAndLog(r.Context(), s.conf.Logger, r, w, http.StatusBadRequest, "missing policy mac")

		return
	}

	if err := deletePolicy(v4, mac); err != nil {
		aghhttp.ErrorAndLog(r.Context(), s.conf.Logger, r, w, http.StatusBadRequest, "%s", err)

		return
	}

	s.conf.ConfModifier.Apply(r.Context())
}

// deletePolicy removes the policy whose canonical MAC matches mac.  It is not
// an error if the MAC has no matching DHCP Reservation; the policy is removed
// regardless of its active/orphan state.
func deletePolicy(v4 v4ServerSmart, mac string) (err error) {
	key, err := smartdhcp.CanonicalMAC(mac)
	if err != nil {
		return err
	}

	snap := v4.smartSnapshot()

	idx := slices.IndexFunc(snap.config.Policies, func(p smartdhcp.DeviceDHCPPolicy) bool {
		existingKey, kerr := smartdhcp.CanonicalMAC(p.MAC)
		return kerr == nil && existingKey == key
	})
	if idx < 0 {
		return fmt.Errorf("policy mac %q: %w", mac, errors.Error("not found"))
	}

	cfg := snap.config
	cfg.Policies = slices.Delete(cfg.Policies, idx, idx+1)

	if _, err = v4.applySmartConfig(cfg); err != nil {
		return fmt.Errorf("deleting policy: %w", err)
	}

	return nil
}

// hasReservation reports whether key matches any of the DHCP Reservation MACs.
func hasReservation(reservMAC []net.HardwareAddr, key smartdhcp.MACKey) (ok bool) {
	for _, mac := range reservMAC {
		if rk, err := smartdhcp.CanonicalMAC(mac.String()); err == nil && rk == key {
			return true
		}
	}

	return false
}

// rebuildSmartDHCPManager rebuilds the runtime Smart DHCP Manager on the
// DHCPv4 server.  It is a no-op when the running DHCPv4 server does not
// support Smart DHCP.
func (s *server) rebuildSmartDHCPManager() {
	srv, ok := s.srv4.(*v4Server)
	if !ok {
		return
	}

	srv.leasesLock.Lock()
	defer srv.leasesLock.Unlock()

	srv.rebuildSmartManager()
}
