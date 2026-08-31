# Smart DHCP Glossary

This document defines the core domain terminology for Smart DHCP. Use these terms when discussing and implementing the feature, and avoid the synonyms marked as "Avoid".

## Smart DHCP

A DHCPv4 extension for AdGuard Home that allows administrators to assign reusable DHCP Client Templates to devices, and to apply a Default Template to unconfigured devices.

## DHCP Reservation

A durable binding between a device MAC address, an IPv4 address, and an optional hostname.

Avoid: static lease, static client, fixed client.

## DHCP Client Template

A named, reusable set of DHCPv4 values: an ordered list of DNS servers, a static default gateway, and a lease duration.

Avoid: profile, group, client configuration.

## Default DHCP Client Template

The template used by all clients that do not match any active Device DHCP Policy when Smart DHCP is enabled and valid.

Avoid: default profile, default group.

## Device DHCP Policy

A mapping from a MAC address to a DHCP Client Template ID, used to select a template for a DHCP Reservation. It is conceptually separate from the reservation and the lease.

Avoid: Smart lease, client configuration.

## Orphan Policy

A Device DHCP Policy that points to a DHCP Reservation that no longer exists. It remains in the configuration but is not applied.

## DNS Server Override

The list of DNS servers from the selected DHCP Client Template, advertised to the client through DHCP Option 6 instead of the global DHCP DNS list.

Avoid: DNS Rewrite.

## Gateway

An IPv4 next hop on the client's local network, advertised through DHCP Option 3.

Avoid: router server, route, system gateway.

## Lease Duration

The DHCPv4 lease lifetime defined by the selected DHCP Client Template, advertised through DHCP Option 51.

Avoid: lease time.

## DNS Rewrite

An AdGuard Home rule that changes the DNS answer for a name. It is a separate concept from a DNS Server Override.

Avoid: DNS Server Override.
