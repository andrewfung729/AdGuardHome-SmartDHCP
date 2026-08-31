# Mission

## Why

This fork, `AdGuardHome-SmartDHCP`, extends
[AdGuard Home](https://github.com/AdguardTeam/AdGuardHome) with **Smart DHCP**.
The first goal is to understand the project structure and design philosophy;
the eventual goal is to implement the **Smart DHCP** features described in the
`smart-dhcp-*.md` documents.

## What success looks like

- Be able to explain the relationship and differences between `internal/dhcpd`
  and `internal/dhcpsvc`.
- Know where to add the `internal/smartdhcp` module without making future merges
  into upstream AdGuard Home harder.
- Understand the core design principle:
  **control plane only / keep out of the data plane**.
- Be able to modify, build, and test this fork independently, producing code
  that fits the existing style.

## Scope update

Phase 1 focuses on the **DHCPv4 DHCP Client Template system**:

- Define a **DHCP Client Template** containing a **DNS Server Override**, a
  static default **Gateway**, and a **lease duration**.
- Devices without a Device DHCP Policy keep the existing global DHCP IPv4
  settings; there is no Default DHCP Client Template.
- Use a separate **Device DHCP Policy** (MAC → template) to select a template
  for a device. This table does not change the reservation or the lease, and
  does not require a reservation.
- Do not implement automatic health probing, automatic failover, Gateway Group
  state machines, DHCPv6, or FORCERENEW in Phase 1.

## Constraints

- Stay compatible with upstream AdGuard Home to minimize future merge conflicts.
- Do not turn AdGuard Home into a router: Smart DHCP advertises options through
  DHCP only. It does not forward user traffic, perform NAT, or modify the host
  routing table.
- Design and test primarily for **Linux / Docker host networking** environments.

## Initial focus

Start with the overall architecture: understand the backend, frontend, and build
system, then gradually dive into the DHCP modules and the design and
implementation of Smart DHCP.
