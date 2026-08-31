import { createStore } from 'solid-js/store';
import { untrack } from 'solid-js';
import {
    dhcpSmartStatus,
    dhcpSmartSetConfig,
    dhcpSmartAddTemplate,
    dhcpSmartUpdateTemplate,
    dhcpSmartDeleteTemplate,
    dhcpSmartAddPolicy,
    dhcpSmartDeletePolicy,
} from 'panel/api/generated';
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
    processingTemplate: boolean;
    processingPolicy: boolean;
    enabled: boolean;
    valid: boolean;
    defaultTemplate: string;
    templates: Template[];
    policies: Policy[];
    orphanPolicies: Policy[];
};

const initialState: SmartDhcpState = {
    processingStatus: true,
    processingConfig: false,
    processingTemplate: false,
    processingPolicy: false,
    enabled: false,
    valid: true,
    defaultTemplate: '',
    templates: [],
    policies: [],
    orphanPolicies: [],
};

const [state, setState] = createStore<SmartDhcpState>(initialState);

const reloadStatus = async () => {
    setState('processingStatus', true);
    try {
        const data = await dhcpSmartStatus();
        setState({
            enabled: data.enabled ?? false,
            valid: data.valid ?? false,
            defaultTemplate: data.default_template ?? '',
            templates: data.templates ?? [],
            policies: data.policies ?? [],
            orphanPolicies: data.orphan_policies ?? [],
            processingStatus: false,
        });
    } catch (error) {
        addErrorToast({ error });
        setState('processingStatus', false);
    }
};

export const getSmartDhcpStatus = reloadStatus;

export const setSmartDhcpGlobal = async (values: {
    enabled: boolean;
    defaultTemplate?: string;
}) => {
    setState('processingConfig', true);
    try {
        const cur = untrack(() => state);
        const payload = {
            enabled: values.enabled,
            default_template: values.defaultTemplate ?? cur.defaultTemplate,
            templates: cur.templates,
            policies: cur.policies,
        };
        await dhcpSmartSetConfig(payload);
        await reloadStatus();
        await getDhcpStatus();
        addSuccessToast(intl.getMessage('dhcp_config_saved'));
        setState('processingConfig', false);
    } catch (error) {
        addErrorToast({ error });
        setState('processingConfig', false);
    }
};

export const addTemplate = async (template: Template) => {
    setState('processingTemplate', true);
    try {
        await dhcpSmartAddTemplate(template);
        await reloadStatus();
        await getDhcpStatus();
        addSuccessToast(intl.getMessage('dhcp_smart_template_added'));
        setState('processingTemplate', false);
    } catch (error) {
        addErrorToast({ error });
        setState('processingTemplate', false);
    }
};

export const updateTemplate = async (id: string, template: Template) => {
    setState('processingTemplate', true);
    try {
        await dhcpSmartUpdateTemplate(id, template);
        await reloadStatus();
        await getDhcpStatus();
        addSuccessToast(intl.getMessage('dhcp_smart_template_updated'));
        setState('processingTemplate', false);
    } catch (error) {
        addErrorToast({ error });
        setState('processingTemplate', false);
    }
};

export const deleteTemplate = async (id: string) => {
    setState('processingTemplate', true);
    try {
        await dhcpSmartDeleteTemplate(id);
        await reloadStatus();
        await getDhcpStatus();
        addSuccessToast(intl.getMessage('dhcp_smart_template_deleted'));
        setState('processingTemplate', false);
    } catch (error) {
        addErrorToast({ error });
        setState('processingTemplate', false);
    }
};

export const addPolicy = async (policy: Policy) => {
    setState('processingPolicy', true);
    try {
        await dhcpSmartAddPolicy(policy);
        await reloadStatus();
        await getDhcpStatus();
        addSuccessToast(intl.getMessage('dhcp_smart_policy_added'));
        setState('processingPolicy', false);
    } catch (error) {
        addErrorToast({ error });
        setState('processingPolicy', false);
    }
};

export const deletePolicy = async (mac: string) => {
    setState('processingPolicy', true);
    try {
        await dhcpSmartDeletePolicy(mac);
        await reloadStatus();
        await getDhcpStatus();
        addSuccessToast(intl.getMessage('dhcp_smart_policy_deleted'));
        setState('processingPolicy', false);
    } catch (error) {
        addErrorToast({ error });
        setState('processingPolicy', false);
    }
};

export { state as smartDhcpState };
