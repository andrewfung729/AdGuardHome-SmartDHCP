import type { SmartDhcpClientTemplate } from './smartDhcpClientTemplate';
import type { SmartDhcpPolicy } from './smartDhcpPolicy';

/**
 * Smart DHCP configuration subtree.  When enabled and valid, advertises per-device DHCP Client Template values for DNS Server Override, Gateway, and Lease Duration in OFFER and ACK messages.  When absent or disabled, existing global DHCP behavior is unchanged.
 */
export interface SmartDhcpConfig {
    /** Switches Smart DHCP on.  When false, the templates and policies are not applied and global DHCP behavior is preserved. */
    enabled?: boolean;
    /** The ID of the Default DHCP Client Template applied to any MAC that is not matched by an active Device DHCP Policy. */
    default_template?: string;
    templates?: SmartDhcpClientTemplate[];
    policies?: SmartDhcpPolicy[];
}
