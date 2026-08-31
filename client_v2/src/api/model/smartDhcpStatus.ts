import type { SmartDhcpClientTemplate } from './smartDhcpClientTemplate';
import type { SmartDhcpPolicy } from './smartDhcpPolicy';

/**
 * Smart DHCP configuration and runtime status.
 */
export interface SmartDhcpStatus {
    enabled?: boolean;
    /** Whether the installed Smart DHCP configuration is semantically valid.  When false, Smart DHCP is disabled and global DHCP behavior is preserved. */
    valid?: boolean;
    templates?: SmartDhcpClientTemplate[];
    policies?: SmartDhcpPolicy[];
}
