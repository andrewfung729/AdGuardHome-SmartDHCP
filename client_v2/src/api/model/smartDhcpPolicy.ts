/**
 * A Device DHCP Policy mapping a MAC address to a DHCP Client Template.
 */
export interface SmartDhcpPolicy {
    /** Canonical MAC address of the device. */
    mac: string;
    /** The referenced DHCP Client Template ID. */
    template: string;
}
