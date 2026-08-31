import { createSignal, Show, For } from 'solid-js';
import cn from 'clsx';

import intl from 'panel/common/intl';
import theme from 'panel/lib/theme';
import { Icon } from 'panel/common/ui/Icon';
import { ConfirmDialog } from 'panel/common/ui/ConfirmDialog';
import { Banner } from 'panel/common/ui/Banner';
import { smartDhcpState, deletePolicy } from 'panel/stores/smartDhcp';
import type { Policy } from 'panel/stores/smartDhcp';
import s from '../../SmartDhcp.module.pcss';

export const OrphansTab = () => {
    const [confirmDelete, setConfirmDelete] = createSignal<Policy | null>(null);

    const handleConfirmDelete = () => {
        const p = confirmDelete();
        if (p) deletePolicy(p.mac);
        setConfirmDelete(null);
    };

    return (
        <div class={s.tabContent}>
            <div class={s.tabDescription}>
                {intl.getMessage('dhcp_smart_orphans_desc')}
            </div>

            <Show when={smartDhcpState.orphanPolicies.length > 0}>
                <Banner
                    variant="warning"
                    message={intl.getMessage('dhcp_smart_orphan_warning')}
                    data-testid="smart-orphans-banner"
                />
            </Show>

            <Show
                when={smartDhcpState.orphanPolicies.length > 0}
                fallback={
                    <div class={s.emptyState}>
                        {intl.getMessage('dhcp_smart_no_orphans')}
                    </div>
                }
            >
                <For each={smartDhcpState.orphanPolicies}>
                    {(policy) => (
                        <div class={s.policyRow} data-testid="smart-orphan-row">
                            <span class={s.policyMac}>{policy.mac}</span>
                            <span>{policy.template}</span>
                            <button
                                type="button"
                                class={cn(theme.table.action, theme.table.action_danger)}
                                onClick={() => setConfirmDelete(policy)}
                                aria-label={intl.getMessage('dhcp_smart_policy_delete')}
                                data-testid={`smart-orphan-delete-${policy.mac}`}
                            >
                                <Icon icon="delete" color="red" />
                            </button>
                        </div>
                    )}
                </For>
            </Show>

            <Show when={confirmDelete()}>
                <ConfirmDialog
                    title={intl.getMessage('dhcp_smart_policy_delete')}
                    text={intl.getMessage('dhcp_smart_policy_delete_confirm', {
                        mac: confirmDelete()?.mac,
                    })}
                    buttonText={intl.getMessage('delete_table_action_confirm')}
                    cancelText={intl.getMessage('cancel')}
                    buttonVariant="danger"
                    onConfirm={handleConfirmDelete}
                    onClose={() => setConfirmDelete(null)}
                />
            </Show>
        </div>
    );
};
