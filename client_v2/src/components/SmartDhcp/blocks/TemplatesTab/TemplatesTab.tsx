import { createSignal, Show } from 'solid-js';
import cn from 'clsx';

import intl from 'panel/common/intl';
import theme from 'panel/lib/theme';
import { PlusButton } from 'panel/common/ui/PlusButton';
import { Icon } from 'panel/common/ui/Icon';
import { ConfirmDialog } from 'panel/common/ui/ConfirmDialog';
import { Table, type TableColumn } from 'panel/common/ui/Table';
import {
    smartDhcpState,
    addTemplate,
    updateTemplate,
    deleteTemplate,
} from 'panel/stores/smartDhcp';
import type { Template } from 'panel/stores/smartDhcp';
import { TemplateModal } from '../TemplateModal/TemplateModal';
import s from '../../SmartDhcp.module.pcss';

export const TemplatesTab = () => {
    const [modalOpen, setModalOpen] = createSignal(false);
    const [editing, setEditing] = createSignal<Template | undefined>(undefined);
    const [confirmDelete, setConfirmDelete] = createSignal<Template | null>(null);

    // A template is referenced by any policy, active or orphaned.
    const isReferenced = (id: string) =>
        smartDhcpState.policies.some((p) => p.template === id) ||
        smartDhcpState.orphanPolicies.some((p) => p.template === id);

    const handleAdd = () => {
        setEditing(undefined);
        setModalOpen(true);
    };

    const handleEdit = (template: Template) => {
        setEditing(template);
        setModalOpen(true);
    };

    const handleSubmit = (template: Template) => {
        if (editing()) {
            updateTemplate(template.id, template);
        } else {
            addTemplate(template);
        }
        setModalOpen(false);
    };

    const handleConfirmDelete = () => {
        const t = confirmDelete();
        if (t) deleteTemplate(t.id);
        setConfirmDelete(null);
    };

    const columns = (): TableColumn<Template>[] => [
        {
            key: 'id',
            header: {
                text: intl.getMessage('dhcp_smart_template_id'),
                class: s.headerCell,
            },
            accessor: 'id',
            sortable: true,
            render: (value: string, row: Template) => (
                <div class={theme.table.cell}>
                    <span class={theme.table.cellLabel}>
                        {intl.getMessage('dhcp_smart_template_id')}
                    </span>
                    <div class={theme.table.cellValueText}>
                        <span class={s.templateId}>{value}</span>
                        <Show when={smartDhcpState.defaultTemplate === row.id}>
                            <span class={s.defaultBadge}>
                                {intl.getMessage('dhcp_smart_template_default_badge')}
                            </span>
                        </Show>
                    </div>
                </div>
            ),
        },
        {
            key: 'dns_servers',
            header: {
                text: intl.getMessage('dhcp_smart_template_dns_servers'),
                class: s.headerCell,
            },
            accessor: 'dns_servers',
            sortable: false,
            render: (value: string[]) => (
                <div class={theme.table.cell}>
                    <span class={theme.table.cellLabel}>
                        {intl.getMessage('dhcp_smart_template_dns_servers')}
                    </span>
                    <div class={theme.table.cellValueText}>
                        <span>{value.join(', ')}</span>
                    </div>
                </div>
            ),
        },
        {
            key: 'default_gateway',
            header: {
                text: intl.getMessage('dhcp_smart_template_gateway'),
                class: s.headerCell,
            },
            accessor: 'default_gateway',
            sortable: true,
            render: (value: string) => (
                <div class={theme.table.cell}>
                    <span class={theme.table.cellLabel}>
                        {intl.getMessage('dhcp_smart_template_gateway')}
                    </span>
                    <div class={theme.table.cellValueText}>
                        <span>{value}</span>
                    </div>
                </div>
            ),
        },
        {
            key: 'lease_duration',
            header: {
                text: intl.getMessage('dhcp_smart_template_lease'),
                class: s.headerCell,
            },
            accessor: 'lease_duration',
            sortable: true,
            render: (value: number) => (
                <div class={theme.table.cell}>
                    <span class={theme.table.cellLabel}>
                        {intl.getMessage('dhcp_smart_template_lease')}
                    </span>
                    <div class={theme.table.cellValueText}>
                        <span>{value}</span>
                    </div>
                </div>
            ),
        },
        {
            key: 'actions',
            header: {
                text: '',
                class: s.headerCell,
            },
            accessor: 'id',
            sortable: false,
            width: 96,
            render: (_value: unknown, row: Template) => {
                const isDefault = smartDhcpState.defaultTemplate === row.id;
                const isReferencedByPolicy = isReferenced(row.id);
                const isDeleteDisabled = isDefault || isReferencedByPolicy;
                const deleteTitle = isDeleteDisabled
                    ? isDefault
                        ? intl.getMessage('dhcp_smart_template_delete_default')
                        : intl.getMessage('dhcp_smart_template_delete_referenced')
                    : intl.getMessage('dhcp_smart_template_delete');

                return (
                    <div class={theme.table.cell}>
                        <div class={theme.table.cellValue}>
                            <div class={cn(theme.table.cellActions, s.templateActions)}>
                                <button
                                    type="button"
                                    class={theme.table.action}
                                    onClick={() => handleEdit(row)}
                                    aria-label={intl.getMessage('dhcp_smart_template_edit')}
                                    data-testid={`smart-template-edit-${row.id}`}
                                    data-table-action
                                >
                                    <Icon icon="edit" color="gray" />
                                </button>
                                <button
                                    type="button"
                                    class={cn(theme.table.action, theme.table.action_danger)}
                                    onClick={() => setConfirmDelete(row)}
                                    disabled={isDeleteDisabled}
                                    title={deleteTitle}
                                    aria-label={deleteTitle}
                                    data-testid={`smart-template-delete-${row.id}`}
                                    data-table-action
                                >
                                    <Icon icon="delete" color="red" />
                                </button>
                            </div>
                        </div>
                    </div>
                );
            },
        },
    ];

    return (
        <div>
            <div class={s.tabContent}>
                <PlusButton onClick={handleAdd} testId="smart-template-add">
                    {intl.getMessage('dhcp_smart_template_add')}
                </PlusButton>

                <Show
                    when={smartDhcpState.templates.length > 0}
                    fallback={
                        <div class={s.emptyState}>
                            {intl.getMessage('dhcp_smart_no_templates')}
                        </div>
                    }
                >
                    <Table
                        data={smartDhcpState.templates}
                        columns={columns()}
                        getRowId={(row: Template) => row.id}
                    />
                </Show>
            </div>

            <TemplateModal
                open={modalOpen()}
                template={editing()}
                existingIds={smartDhcpState.templates.map((t) => t.id)}
                processing={!!smartDhcpState.processingTemplate}
                onSubmit={handleSubmit}
                onClose={() => setModalOpen(false)}
            />

            <Show when={confirmDelete()}>
                <ConfirmDialog
                    title={intl.getMessage('dhcp_smart_template_delete')}
                    text={intl.getMessage('dhcp_smart_template_delete_confirm')}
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
