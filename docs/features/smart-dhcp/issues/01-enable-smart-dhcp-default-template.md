Status: done

# 01: Enable Smart DHCP with a Default DHCP Client Template

**What to build:** A network administrator can enable Smart DHCP, create named DHCP Client Templates, and choose one as the Default DHCP Client Template. When a client whose MAC is not mapped by any Device DHCP Policy sends a DHCP DISCOVER or REQUEST, the resulting OFFER or ACK contains the Default Template's DNS Server Override, Gateway, and Lease Duration. If the Smart DHCP configuration subtree is semantically invalid, Smart DHCP is disabled and existing global DHCP behavior is preserved.

**Blocked by:** None (can start immediately).

- [x] A valid configuration with at least one DHCP Client Template and a Default Template ID causes unmapped MACs to receive the Default Template's DNS, gateway, and lease values in DHCP OFFER and ACK.
- [x] A semantically invalid Smart DHCP subtree (for example, an unknown default template or an invalid IP address) disables Smart DHCP and leaves global DHCP OFFER/ACK unchanged.
- [x] The OpenAPI contract is updated to expose Smart DHCP configuration and status before the backend and frontend are implemented.
- [x] The Smart DHCP module owns validation, MAC canonicalization, template storage, and resolution, and does not import the existing DHCP packages.

**HTTP handler and frontend UI work for this feature has moved to tickets #05 and #06.**

## Comments

Backend implementation completed in commit `dab1bcb6`.

**Superseded 2026-08-31:** ADR 0003 removed the Default DHCP Client Template. Unmapped MACs now keep the global DHCP settings, and enabling Smart DHCP requires no initial template. See ADR 0003 and the v1.1 requirements.
