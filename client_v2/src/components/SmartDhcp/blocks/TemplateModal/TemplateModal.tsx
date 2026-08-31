import { createSignal, createEffect, Show, For } from 'solid-js';
import cn from 'clsx';

import intl from 'panel/common/intl';
import theme from 'panel/lib/theme';
import { ConfigDialog } from 'panel/common/ui/ConfigDialog';
import { Input } from 'panel/common/controls/Input';
import { PlusButton } from 'panel/common/ui/PlusButton';
import { Icon } from 'panel/common/ui/Icon';
import {
    validateRequiredValue,
    validateIpv4,
    validateLeaseTime,
    validateIpNotDuplicate,
} from 'panel/helpers/validators';

import type { Template } from 'panel/stores/smartDhcp';
import s from './TemplateModal.module.pcss';

type Props = {
    open: boolean;
    template?: Template;
    existingIds: string[];
    processing: boolean;
    onSubmit: (template: Template) => void;
    onClose: () => void;
};

// Validate one DNS server entry: required, IPv4, and unique within the list.
const validateDnsEntry = (servers: string[], index: number): string | undefined => {
    const value = servers[index]?.trim();
    const err =
        validateRequiredValue(value) ||
        validateIpv4(value) ||
        validateIpNotDuplicate(
            servers.map((s, i) => ({ ip: i === index ? '' : s.trim() })),
        )(value);
    return err;
};

export const TemplateModal = (props: Props) => {
    const [id, setId] = createSignal('');
    const [dnsServers, setDnsServers] = createSignal<string[]>(['']);
    const [gateway, setGateway] = createSignal('');
    const [lease, setLease] = createSignal('86400');
    const [idError, setIdError] = createSignal('');
    const [dnsErrors, setDnsErrors] = createSignal<(string | undefined)[]>([]);
    const [gatewayError, setGatewayError] = createSignal('');
    const [leaseError, setLeaseError] = createSignal('');

    createEffect(() => {
        if (props.open) {
            const t = props.template;
            setId(t?.id ?? '');
            setDnsServers(t?.dns_servers?.length ? [...t.dns_servers] : ['']);
            setGateway(t?.default_gateway ?? '');
            setLease(t?.lease_duration ? String(t.lease_duration) : '86400');
            setIdError('');
            setDnsErrors([]);
            setGatewayError('');
            setLeaseError('');
        }
    });

    const validateId = () => {
        const trimmed = id().trim();
        const err = validateRequiredValue(trimmed);
        if (err) {
            setIdError(err);
            return;
        }
        const isEdit = !!props.template && props.template.id === trimmed;
        if (!isEdit && props.existingIds.some((x) => x === trimmed)) {
            setIdError(intl.getMessage('dhcp_smart_template_id_duplicate'));
            return;
        }
        setIdError('');
    };

    const validateDns = (index: number) => {
        const err = validateDnsEntry(dnsServers(), index);
        setDnsErrors((prev) => {
            const next = [...prev];
            next[index] = err;
            return next;
        });
    };

    const validateAllDns = () => {
        const servers = dnsServers();
        const errs = servers.map((_, index) => validateDnsEntry(servers, index));
        setDnsErrors(errs);
        return errs.every((e) => !e);
    };

    const validateGateway = () => {
        const err = validateRequiredValue(gateway()) || validateIpv4(gateway());
        setGatewayError(err || '');
    };

    const validateLease = () => {
        const err = validateLeaseTime(lease());
        setLeaseError(err || '');
    };

    const handleAddDns = () => setDnsServers((prev) => [...prev, '']);
    const handleRemoveDns = (index: number) =>
        setDnsServers((prev) => {
            const next = prev.filter((_, i) => i !== index);
            return next.length ? next : [''];
        });
    const handleDnsChange = (index: number, value: string) => {
        setDnsServers((prev) => {
            const next = [...prev];
            next[index] = value;
            return next;
        });
        setDnsErrors((prev) => {
            const next = [...prev];
            next[index] = undefined;
            return next;
        });
    };

    const handleSave = () => {
        validateId();
        const dnsOk = validateAllDns();
        validateGateway();
        validateLease();
        if (idError() || !dnsOk || gatewayError() || leaseError()) return;
        props.onSubmit({
            id: id().trim(),
            dns_servers: dnsServers().map((s) => s.trim()).filter(Boolean),
            default_gateway: gateway().trim(),
            lease_duration: Number(lease().trim()),
        });
    };

    return (
        <ConfigDialog
            open={props.open}
            title={
                props.template
                    ? intl.getMessage('dhcp_smart_template_edit')
                    : intl.getMessage('dhcp_smart_template_add')
            }
            onClose={props.onClose}
            onSubmit={handleSave}
            processing={props.processing}
        >
            <div class={theme.form.input}>
                <Input
                    value={id()}
                    onChange={(e: Event) => setId((e.target as HTMLInputElement).value)}
                    onBlur={validateId}
                    id="smart_template_id"
                    label={intl.getMessage('dhcp_smart_template_id')}
                    disabled={!!props.template}
                    errorMessage={idError()}
                    size="large"
                />
            </div>

            <div class={s.dnsField}>
                <span class={cn(theme.text.t3, s.dnsLabel)}>
                    {intl.getMessage('dhcp_smart_template_dns_servers')}
                </span>
                <div class={s.dnsList}>
                    <For each={dnsServers()}>
                        {(server, index) => (
                            <div class={s.dnsRow}>
                                <Input
                                    value={server}
                                    onChange={(e: Event) =>
                                        handleDnsChange(
                                            index(),
                                            (e.target as HTMLInputElement).value,
                                        )
                                    }
                                    onBlur={() => validateDns(index())}
                                    id={`smart_template_dns_${index()}`}
                                    placeholder={intl.getMessage('dhcp_smart_dns_placeholder')}
                                    errorMessage={dnsErrors()[index()]}
                                    size="large"
                                />
                                <Show when={dnsServers().length > 1}>
                                    <button
                                        type="button"
                                        class={cn(theme.table.action, s.dnsRemove)}
                                        onClick={() => handleRemoveDns(index())}
                                        aria-label={intl.getMessage('delete_table_action')}
                                        data-testid={`smart-template-dns-remove-${index()}`}
                                    >
                                        <Icon icon="delete" color="red" />
                                    </button>
                                </Show>
                            </div>
                        )}
                    </For>
                </div>
                <PlusButton
                    onClick={handleAddDns}
                    class={s.addDnsButton}
                    testId="smart-template-dns-add"
                >
                    {intl.getMessage('add')}
                </PlusButton>
            </div>

            <div class={theme.form.input}>
                <Input
                    value={gateway()}
                    onChange={(e: Event) => setGateway((e.target as HTMLInputElement).value)}
                    onBlur={validateGateway}
                    id="smart_template_gateway"
                    label={intl.getMessage('dhcp_smart_template_gateway')}
                    placeholder={intl.getMessage('dhcp_smart_gateway_placeholder')}
                    errorMessage={gatewayError()}
                    size="large"
                />
            </div>

            <div class={theme.form.input}>
                <Input
                    value={lease()}
                    onChange={(e: Event) => setLease((e.target as HTMLInputElement).value)}
                    onBlur={validateLease}
                    id="smart_template_lease"
                    type="number"
                    label={intl.getMessage('dhcp_smart_template_lease')}
                    inputError={leaseError()}
                    size="large"
                />
            </div>
        </ConfigDialog>
    );
};

export type { Template };
