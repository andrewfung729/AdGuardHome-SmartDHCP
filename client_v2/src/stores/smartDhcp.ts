import { createStore } from 'solid-js/store';
import { untrack } from 'solid-js';
import { dhcpSmartStatus, dhcpSmartSetConfig } from 'panel/api/generated';
import { addErrorToast, addSuccessToast } from './toasts';
import { getDhcpStatus } from './dhcp';
import intl from 'panel/common/intl';

import type { SmartDhcpClientTemplate } from 'panel/api/model/smartDhcpClientTemplate';
import type { SmartDhcpPolicy } from 'panel/api/model/smartDhcpPolicy';

export type Template = SmartDhcpClientTemplate;
export type Policy = SmartDhcpPolicy;

type SmartDhcpState = {
    processingStatus: boolean;
    processingConfig: boolean;
    enabled: boolean;
    valid: boolean;
    templates: Template[];
    policies: Policy[];
};

const initialState: SmartDhcpState = {
    processingStatus: true,
    processingConfig: false,
    enabled: false,
    valid: true,
    templates: [],
    policies: [],
};

const [state, setState] = createStore<SmartDhcpState>(initialState);

const reloadStatus = async () => {
    setState('processingStatus', true);
    try {
        const data = await dhcpSmartStatus();
        setState({
            enabled: data.enabled ?? false,
            valid: data.valid ?? false,
            templates: data.templates ?? [],
            policies: data.policies ?? [],
            processingStatus: false,
        });
    } catch (error) {
        addErrorToast({ error });
        setState('processingStatus', false);
    }
};

export const getSmartDhcpStatus = reloadStatus;

// applyConfig installs the next full Smart DHCP configuration.  The server
// rejects a semantically invalid configuration and leaves the previous one in
// place, so a rejected edit is resynchronized from the status endpoint.
const applyConfig = async (next: {
    enabled: boolean;
    templates: Template[];
    policies: Policy[];
}) => {
    setState('processingConfig', true);
    try {
        await dhcpSmartSetConfig(next);
        await reloadStatus();
        await getDhcpStatus();
        addSuccessToast(intl.getMessage('dhcp_config_saved'));
    } catch (error) {
        addErrorToast({ error });
        await reloadStatus();
    } finally {
        setState('processingConfig', false);
    }
};

export const setSmartDhcpGlobal = async (enabled: boolean) => {
    const cur = untrack(() => state);

    await applyConfig({ enabled, templates: cur.templates, policies: cur.policies });
};

export const addTemplate = async (template: Template) => {
    const cur = untrack(() => state);

    await applyConfig({
        enabled: cur.enabled,
        templates: [...cur.templates, template],
        policies: cur.policies,
    });
};

export const updateTemplate = async (id: string, template: Template) => {
    const cur = untrack(() => state);

    await applyConfig({
        enabled: cur.enabled,
        templates: cur.templates.map((t) => (t.id === id ? template : t)),
        policies: cur.policies,
    });
};

export const deleteTemplate = async (id: string) => {
    const cur = untrack(() => state);

    await applyConfig({
        enabled: cur.enabled,
        templates: cur.templates.filter((t) => t.id !== id),
        policies: cur.policies,
    });
};

export const addPolicy = async (policy: Policy) => {
    const cur = untrack(() => state);

    const policies = cur.policies.some((p) => p.mac === policy.mac)
        ? cur.policies
        : [...cur.policies, policy];

    await applyConfig({ enabled: cur.enabled, templates: cur.templates, policies });
};

export const deletePolicy = async (mac: string) => {
    const cur = untrack(() => state);

    await applyConfig({
        enabled: cur.enabled,
        templates: cur.templates,
        policies: cur.policies.filter((p) => p.mac !== mac),
    });
};

export { state as smartDhcpState };
