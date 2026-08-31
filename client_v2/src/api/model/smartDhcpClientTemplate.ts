/**
 * A named, reusable DHCP Client Template defining DNS Server Override, Gateway, and Lease Duration.
 */
export interface SmartDhcpClientTemplate {
    /** Unique, non-empty template identifier. */
    id: string;
    /** Non-empty, duplicate-free list of IPv4 DNS Server Overrides advertised as DHCP Option 6. */
    dns_servers: string[];
    /** IPv4 default gateway advertised as DHCP Option 3. */
    default_gateway: string;
    /** Positive whole-second lease duration advertised as DHCP Option 51. */
    lease_duration: number;
}
