import type { SmartDhcpClientTemplate } from './smartDhcpClientTemplate';
import type { SmartDhcpPolicy } from './smartDhcpPolicy';

/**
 * Smart DHCP configuration and runtime status, including orphan policies and the effective Default DHCP Client Template.
 */
export interface SmartDhcpStatus {
    enabled?: boolean;
    /** Whether the installed Smart DHCP configuration is semantically valid.  When false, Smart DHCP is disabled and global DHCP behavior is preserved. */
    valid?: boolean;
    default_template?: string;
    templates?: SmartDhcpClientTemplate[];
    policies?: SmartDhcpPolicy[];
    /** Device DHCP Policies whose MAC has no matching DHCP Reservation. They are not applied and may be deleted from the UI. */
    orphan_policies?: SmartDhcpPolicy[];
}
