Status: ready-for-agent

# 01: Enable Smart DHCP with a Default DHCP Client Template

**What to build:** A network administrator can enable Smart DHCP, create named DHCP Client Templates, and choose one as the Default DHCP Client Template. When a client whose MAC is not mapped by any Device DHCP Policy sends a DHCP DISCOVER or REQUEST, the resulting OFFER or ACK contains the Default Template's DNS Server Override, Gateway, and Lease Duration. If the Smart DHCP configuration subtree is semantically invalid, Smart DHCP is disabled and existing global DHCP behavior is preserved.

**Blocked by:** None (can start immediately).

- [ ] A valid configuration with at least one DHCP Client Template and a Default Template ID causes unmapped MACs to receive the Default Template's DNS, gateway, and lease values in DHCP OFFER and ACK.
- [ ] A semantically invalid Smart DHCP subtree (for example, an unknown default template or an invalid IP address) disables Smart DHCP and leaves global DHCP OFFER/ACK unchanged.
- [ ] The OpenAPI contract is updated to expose Smart DHCP configuration and status before the backend and frontend are implemented.
- [ ] The frontend allows an administrator to enable Smart DHCP, create a DHCP Client Template, and set the Default DHCP Client Template, with a clear warning that the default template will apply to all unmapped devices.
- [ ] The Smart DHCP module owns validation, MAC canonicalization, template storage, and resolution, and does not import the existing DHCP packages.

## Comments
