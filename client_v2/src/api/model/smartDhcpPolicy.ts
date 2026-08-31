/**
 * A Device DHCP Policy mapping a canonical MAC address to a DHCP Client Template.  The MAC must have a matching DHCP Reservation to be active.
 */
export interface SmartDhcpPolicy {
    /** Canonical MAC address of the device. */
    mac: string;
    /** The referenced DHCP Client Template ID. */
    template: string;
    /** Whether the policy has a matching DHCP Reservation.  Read-only; absent policies are reported as orphans in the status endpoint. */
    active?: boolean;
}
