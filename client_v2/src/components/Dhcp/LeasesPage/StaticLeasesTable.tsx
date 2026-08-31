import { createSignal, Show } from 'solid-js';
import cn from 'clsx';

import intl from 'panel/common/intl';
import theme from 'panel/lib/theme';
import { Table, type TableColumn } from 'panel/common/ui/Table';
import { Icon } from 'panel/common/ui/Icon';
import { Dropdown } from 'panel/common/ui/Dropdown';

import s from './LeasesTable.module.pcss';

type StaticLease = {
    mac: string;
    ip: string;
    hostname: string;
};

type SmartPolicy = { mac: string; template: string; active?: boolean };

type Props = {
    staticLeases: StaticLease[];
    processingDeleting: boolean;
    processingUpdating: boolean;
    smartPolicies?: SmartPolicy[];
    smartEnabled?: boolean;
    onEdit: (lease: StaticLease) => void;
    onDelete: (lease: StaticLease) => void;
    onRefresh: () => void;
    onAssignTemplate?: (lease: StaticLease) => void;
    onRemovePolicy?: (lease: StaticLease) => void;
};

export const StaticLeasesTable = (props: Props) => {
    const [openMenuId, setOpenMenuId] = createSignal<string | null>(null);

    const handleEdit = (row: StaticLease) => {
        props.onEdit(row);
        setOpenMenuId(null);
    };

    const handleRefresh = () => {
        props.onRefresh();
        setOpenMenuId(null);
    };

    const handleDelete = (row: StaticLease) => {
        props.onDelete(row);
        setOpenMenuId(null);
    };

    const handleAssign = (row: StaticLease) => {
        props.onAssignTemplate?.(row);
        setOpenMenuId(null);
    };

    const handleRemovePolicy = (row: StaticLease) => {
        props.onRemovePolicy?.(row);
        setOpenMenuId(null);
    };

    const policyFor = (row: StaticLease) =>
        props.smartPolicies?.find((p) => p.mac.toLowerCase() === row.mac.toLowerCase());

    const showSmartColumn = () => !!props.smartEnabled;

    const columns = (): TableColumn<StaticLease>[] => {
        const base: TableColumn<StaticLease>[] = [
            {
                key: 'mac',
                header: {
                    text: intl.getMessage('dhcp_table_mac_address'),
                    class: s.headerCell,
                },
                accessor: 'mac',
                sortable: true,
                render: (value: string) => (
                    <div class={theme.table.cell}>
                        <span class={theme.table.cellLabel}>
                            {intl.getMessage('dhcp_table_mac_address')}
                        </span>
                        <div class={theme.table.cellValueText}>
                            <span class={theme.common.textOverflow}>{value}</span>
                        </div>
                    </div>
                ),
            },
            {
                key: 'ip',
                header: {
                    text: intl.getMessage('dhcp_table_ip_address'),
                    class: s.headerCell,
                },
                accessor: 'ip',
                sortable: true,
                render: (value: string) => (
                    <div class={theme.table.cell}>
                        <span class={theme.table.cellLabel}>
                            {intl.getMessage('dhcp_table_ip_address')}
                        </span>
                        <div class={theme.table.cellValueText}>
                            <span>{value}</span>
                        </div>
                    </div>
                ),
            },
            {
                key: 'hostname',
                header: {
                    text: intl.getMessage('dhcp_table_hostname'),
                    class: s.headerCell,
                },
                accessor: 'hostname',
                sortable: true,
                render: (value: string) => (
                    <div class={theme.table.cell}>
                        <span class={theme.table.cellLabel}>
                            {intl.getMessage('dhcp_table_hostname')}
                        </span>
                        <div class={theme.table.cellValueText}>
                            <span class={theme.common.twoRowsOverflow}>{value}</span>
                        </div>
                    </div>
                ),
            },
        ];

        if (showSmartColumn()) {
            base.push({
                key: 'smart_dhcp',
                header: {
                    text: intl.getMessage('dhcp_smart_lease_column'),
                    class: s.headerCell,
                },
                accessor: 'mac',
                sortable: false,
                render: (_value: unknown, row: StaticLease) => {
                    const policy = policyFor(row);
                    return (
                        <div class={theme.table.cell}>
                            <span class={theme.table.cellLabel}>
                                {intl.getMessage('dhcp_smart_lease_column')}
                            </span>
                            <div class={theme.table.cellValueText}>
                                <span data-testid={`static-lease-smart-${row.mac}`}>
                                    {policy ? policy.template : '—'}
                                </span>
                            </div>
                        </div>
                    );
                },
            });
        }

        base.push({
            key: 'actions',
            header: {
                text: '',
                class: s.headerCell,
            },
            accessor: 'mac',
            sortable: false,
            width: 48,
            render: (_value: unknown, row: StaticLease) => {
                const rowId = `${row.mac}-${row.ip}`;
                const hasPolicy = !!policyFor(row);
                return (
                    <div class={theme.table.cell}>
                        <div class={theme.table.cellValue}>
                            <div class={cn(theme.table.cellActions, s.mobileActions)}>
                                <button
                                    type="button"
                                    onClick={() => props.onEdit(row)}
                                    disabled={props.processingUpdating}
                                    class={theme.table.action}
                                    title={intl.getMessage('edit_table_action')}
                                    aria-label={intl.getMessage('edit_table_action')}
                                    data-testid="static-lease-edit-button"
                                    data-table-action
                                >
                                    <Icon icon="edit" color="gray" />
                                    <span class={theme.table.actionLabel}>
                                        {intl.getMessage('edit_table_action')}
                                    </span>
                                </button>

                                <button
                                    type="button"
                                    onClick={() => props.onRefresh()}
                                    class={theme.table.action}
                                    title={intl.getMessage('refresh_btn')}
                                    aria-label={intl.getMessage('refresh_btn')}
                                    data-testid="static-lease-refresh-button"
                                    data-table-action
                                >
                                    <Icon icon="refresh" color="gray" />
                                    <span class={theme.table.actionLabel}>
                                        {intl.getMessage('refresh_btn')}
                                    </span>
                                </button>

                                <button
                                    type="button"
                                    onClick={() => props.onDelete(row)}
                                    disabled={props.processingDeleting}
                                    class={cn(theme.table.action, theme.table.action_danger)}
                                    title={intl.getMessage('delete_table_action')}
                                    aria-label={intl.getMessage('delete_table_action')}
                                    data-testid="static-lease-delete-button"
                                    data-table-action
                                >
                                    <Icon icon="delete" color="red" />
                                    <span class={theme.table.actionLabel}>
                                        {intl.getMessage('delete_table_action')}
                                    </span>
                                </button>
                            </div>

                            <div class={s.desktopActions}>
                                <Dropdown
                                    menu={
                                        <div class={theme.dropdown.menu}>
                                            <button
                                                type="button"
                                                class={theme.dropdown.item}
                                                onClick={() => handleEdit(row)}
                                            >
                                                {intl.getMessage('edit_table_action')}
                                            </button>
                                            <button
                                                type="button"
                                                class={theme.dropdown.item}
                                                onClick={handleRefresh}
                                            >
                                                {intl.getMessage('refresh_btn')}
                                            </button>
                                            <Show when={showSmartColumn()}>
                                                <button
                                                    type="button"
                                                    class={theme.dropdown.item}
                                                    onClick={() => handleAssign(row)}
                                                >
                                                    {intl.getMessage(
                                                        'dhcp_smart_assign_template',
                                                    )}
                                                </button>
                                                <Show when={hasPolicy}>
                                                    <button
                                                        type="button"
                                                        class={theme.dropdown.item}
                                                        onClick={() => handleRemovePolicy(row)}
                                                    >
                                                        {intl.getMessage(
                                                            'dhcp_smart_remove_policy',
                                                        )}
                                                    </button>
                                                </Show>
                                            </Show>
                                            <button
                                                type="button"
                                                class={cn(
                                                    theme.dropdown.item,
                                                    theme.dropdown.item_danger,
                                                )}
                                                onClick={() => handleDelete(row)}
                                            >
                                                {intl.getMessage('delete_table_action')}
                                            </button>
                                        </div>
                                    }
                                    position="bottomRight"
                                    noIcon
                                    open={openMenuId() === rowId}
                                    onOpenChange={(isOpen: boolean) =>
                                        setOpenMenuId(isOpen ? rowId : null)
                                    }
                                >
                                    <button
                                        type="button"
                                        class={cn(theme.table.action, s.actionButton)}
                                        data-testid="static-lease-actions-dropdown"
                                        data-table-action
                                    >
                                        <Icon icon="bullets" color="gray" />
                                    </button>
                                </Dropdown>
                            </div>
                        </div>
                    </div>
                );
            },
        });

        return base;
    };

    return (
        <Table
            data={props.staticLeases}
            class={s.staticTable}
            columns={columns()}
            getRowId={(row: StaticLease) => `${row.mac}-${row.ip}`}
        />
    );
};
