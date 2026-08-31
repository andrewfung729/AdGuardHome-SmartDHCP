import { createSignal, Show } from 'solid-js';
import cn from 'clsx';

import intl from 'panel/common/intl';
import theme from 'panel/lib/theme';
import { ConfirmDialog } from 'panel/common/ui/ConfirmDialog';
import { PlusButton } from 'panel/common/ui/PlusButton';
import { Tooltip } from 'panel/common/ui/Tooltip';
import { StaticLeasesTable } from './StaticLeasesTable';
import { AssignPolicyModal } from './AssignPolicyModal';
import { dhcpState, removeStaticLease, toggleLeaseModal, getDhcpStatus } from 'panel/stores/dhcp';
import {
    smartDhcpState,
    addPolicy,
    deletePolicy,
} from 'panel/stores/smartDhcp';

import s from './LeasesPage.module.pcss';

type LeaseData = {
    mac: string;
    ip: string;
    hostname: string;
    template?: string;
};

export const StaticLeasesTab = () => {
    const [confirmDeleteLease, setConfirmDeleteLease] = createSignal<LeaseData | null>(null);
    const [assignLease, setAssignLease] = createSignal<LeaseData | null>(null);
    const [confirmRemovePolicy, setConfirmRemovePolicy] = createSignal<LeaseData | null>(null);

    const isAddDisabled = () => !dhcpState.enabled || !dhcpState.v4?.range_start;

    const hasPolicyForDelete = () => {
        const lease = confirmDeleteLease();
        return lease && smartDhcpState.enabled
            ? smartDhcpState.policies.some((p) => p.mac.toLowerCase() === lease.mac.toLowerCase())
            : false;
    };

    const handleAddStaticLease = () => {
        toggleLeaseModal('ADD_LEASE');
    };

    const handleEditStaticLease = (lease: LeaseData) => {
        toggleLeaseModal('EDIT_LEASE', lease);
    };

    const handleDeleteStaticLease = (lease: LeaseData) => {
        setConfirmDeleteLease(lease);
    };

    const handleConfirmDeleteLease = () => {
        const lease = confirmDeleteLease();
        if (lease) {
            removeStaticLease(lease);
            setConfirmDeleteLease(null);
        }
    };

    const handleRefreshLeases = () => {
        getDhcpStatus();
    };

    const handleAssignTemplate = (lease: LeaseData) => {
        setAssignLease(lease);
    };

    const handleAssignSubmit = (templateId: string) => {
        const lease = assignLease();
        if (lease) {
            addPolicy({ mac: lease.mac, template: templateId });
            setAssignLease(null);
        }
    };

    const handleRemovePolicy = (lease: LeaseData) => {
        setConfirmRemovePolicy(lease);
    };

    const handleConfirmRemovePolicy = () => {
        const lease = confirmRemovePolicy();
        if (lease) {
            deletePolicy(lease.mac);
            setConfirmRemovePolicy(null);
        }
    };

    return (
        <>
            <div class={s.addButton}>
                <Tooltip
                    content={
                        <div class={cn(theme.dropdown.menu, s.tooltipMenu)}>
                            {intl.getMessage('enable_dhcp_leases_notice')}
                        </div>
                    }
                    position="bottomRight"
                    disabled={!isAddDisabled()}
                >
                    <PlusButton onClick={handleAddStaticLease} disabled={isAddDisabled()}>
                        {intl.getMessage('dhcp_add_static_lease')}
                    </PlusButton>
                </Tooltip>
            </div>

            <Show when={dhcpState.staticLeases && dhcpState.staticLeases.length > 0}>
                <StaticLeasesTable
                    staticLeases={dhcpState.staticLeases || []}
                    processingDeleting={!!dhcpState.processingDeleting}
                    processingUpdating={!!dhcpState.processingUpdating}
                    smartPolicies={smartDhcpState.policies}
                    smartEnabled={smartDhcpState.enabled}
                    onEdit={handleEditStaticLease}
                    onDelete={handleDeleteStaticLease}
                    onRefresh={handleRefreshLeases}
                    onAssignTemplate={handleAssignTemplate}
                    onRemovePolicy={handleRemovePolicy}
                />
            </Show>

            <Show when={confirmDeleteLease()}>
                <ConfirmDialog
                    title={intl.getMessage('delete_confirm')}
                    text={
                        <>
                            {intl.getMessage('delete_confirm_desc', {
                                ip: confirmDeleteLease()?.ip,
                            })}
                            <Show when={hasPolicyForDelete()}>
                                <br />
                                {intl.getMessage('dhcp_smart_lease_delete_warning')}
                            </Show>
                        </>
                    }
                    buttonText={intl.getMessage('delete_table_action_confirm')}
                    cancelText={intl.getMessage('cancel')}
                    buttonVariant="danger"
                    onConfirm={handleConfirmDeleteLease}
                    onClose={() => setConfirmDeleteLease(null)}
                />
            </Show>

            <Show when={assignLease()}>
                <AssignPolicyModal
                    open={!!assignLease()}
                    mac={assignLease()?.mac || ''}
                    processing={!!smartDhcpState.processingConfig}
                    onSubmit={handleAssignSubmit}
                    onClose={() => setAssignLease(null)}
                />
            </Show>

            <Show when={confirmRemovePolicy()}>
                <ConfirmDialog
                    title={intl.getMessage('dhcp_smart_policy_delete')}
                    text={intl.getMessage('dhcp_smart_policy_delete_confirm', {
                        mac: confirmRemovePolicy()?.mac,
                    })}
                    buttonText={intl.getMessage('delete_table_action_confirm')}
                    cancelText={intl.getMessage('cancel')}
                    buttonVariant="danger"
                    onConfirm={handleConfirmRemovePolicy}
                    onClose={() => setConfirmRemovePolicy(null)}
                />
            </Show>
        </>
    );
};
