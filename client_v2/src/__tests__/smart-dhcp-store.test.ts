import { describe, it, expect, vi, beforeEach } from 'vitest';

const mocks = vi.hoisted(() => ({
    dhcpSmartStatus: vi.fn(),
    dhcpSmartSetConfig: vi.fn(),
    dhcpSmartAddTemplate: vi.fn(),
    dhcpSmartUpdateTemplate: vi.fn(),
    dhcpSmartDeleteTemplate: vi.fn(),
    dhcpSmartAddPolicy: vi.fn(),
    dhcpSmartDeletePolicy: vi.fn(),
    getDhcpStatus: vi.fn(),
    addErrorToast: vi.fn(),
    addSuccessToast: vi.fn(),
}));

vi.mock('panel/api/generated', () => ({
    dhcpSmartStatus: mocks.dhcpSmartStatus,
    dhcpSmartSetConfig: mocks.dhcpSmartSetConfig,
    dhcpSmartAddTemplate: mocks.dhcpSmartAddTemplate,
    dhcpSmartUpdateTemplate: mocks.dhcpSmartUpdateTemplate,
    dhcpSmartDeleteTemplate: mocks.dhcpSmartDeleteTemplate,
    dhcpSmartAddPolicy: mocks.dhcpSmartAddPolicy,
    dhcpSmartDeletePolicy: mocks.dhcpSmartDeletePolicy,
}));
vi.mock('panel/stores/dhcp', () => ({
    getDhcpStatus: mocks.getDhcpStatus,
}));
vi.mock('panel/stores/toasts', () => ({
    addErrorToast: mocks.addErrorToast,
    addSuccessToast: mocks.addSuccessToast,
}));

import {
    smartDhcpState,
    getSmartDhcpStatus,
    setSmartDhcpGlobal,
    addTemplate,
    updateTemplate,
    deleteTemplate,
    addPolicy,
    deletePolicy,
} from 'panel/stores/smartDhcp';

const STATUS_OK = {
    enabled: true,
    valid: true,
    default_template: 'home',
    templates: [
        {
            id: 'home',
            dns_servers: ['192.168.1.1'],
            default_gateway: '192.168.1.1',
            lease_duration: 86400,
        },
    ],
    policies: [{ mac: 'aa:bb:cc:dd:ee:ff', template: 'home', active: true }],
    orphan_policies: [] as Array<{ mac: string; template: string; active?: boolean }>,
};

describe('getSmartDhcpStatus', () => {
    beforeEach(() => vi.clearAllMocks());

    it('populates state from the status endpoint', async () => {
        mocks.dhcpSmartStatus.mockResolvedValue(STATUS_OK);
        mocks.getDhcpStatus.mockResolvedValue(undefined);
        await getSmartDhcpStatus();
        expect(smartDhcpState.enabled).toBe(true);
        expect(smartDhcpState.valid).toBe(true);
        expect(smartDhcpState.defaultTemplate).toBe('home');
        expect(smartDhcpState.templates).toHaveLength(1);
        expect(smartDhcpState.policies).toHaveLength(1);
        expect(smartDhcpState.orphanPolicies).toEqual([]);
        expect(smartDhcpState.processingStatus).toBe(false);
    });

    it('surfaces an error toast on failure and clears processing', async () => {
        mocks.dhcpSmartStatus.mockRejectedValue(new Error('boom'));
        await getSmartDhcpStatus();
        expect(mocks.addErrorToast).toHaveBeenCalled();
        expect(smartDhcpState.processingStatus).toBe(false);
    });
});

describe('setSmartDhcpGlobal', () => {
    beforeEach(() => {
        vi.clearAllMocks();
        mocks.dhcpSmartSetConfig.mockResolvedValue(undefined);
        mocks.dhcpSmartStatus.mockResolvedValue(STATUS_OK);
        mocks.getDhcpStatus.mockResolvedValue(undefined);
    });

    it('sends the full config with the toggled enabled flag', async () => {
        await setSmartDhcpGlobal({ enabled: false, defaultTemplate: 'home' });
        expect(mocks.dhcpSmartSetConfig).toHaveBeenCalledWith(
            expect.objectContaining({
                enabled: false,
                default_template: 'home',
                templates: STATUS_OK.templates,
                policies: STATUS_OK.policies,
            }),
        );
    });

    it('reloads smart and dhcp status after a successful write', async () => {
        await setSmartDhcpGlobal({ enabled: true });
        expect(mocks.dhcpSmartStatus).toHaveBeenCalled();
        expect(mocks.getDhcpStatus).toHaveBeenCalled();
        expect(mocks.addSuccessToast).toHaveBeenCalled();
    });

    it('does not reload status and toasts an error on failure', async () => {
        mocks.dhcpSmartSetConfig.mockRejectedValue(new Error('invalid'));
        await setSmartDhcpGlobal({ enabled: true });
        expect(mocks.dhcpSmartStatus).not.toHaveBeenCalled();
        expect(mocks.getDhcpStatus).not.toHaveBeenCalled();
        expect(mocks.addErrorToast).toHaveBeenCalled();
    });
});

describe('addTemplate', () => {
    beforeEach(() => {
        vi.clearAllMocks();
        mocks.dhcpSmartAddTemplate.mockResolvedValue(undefined);
        mocks.dhcpSmartStatus.mockResolvedValue(STATUS_OK);
        mocks.getDhcpStatus.mockResolvedValue(undefined);
    });

    it('posts the template and reloads status', async () => {
        const tpl = {
            id: 'iot',
            dns_servers: ['1.1.1.1'],
            default_gateway: '10.0.0.1',
            lease_duration: 3600,
        };
        await addTemplate(tpl);
        expect(mocks.dhcpSmartAddTemplate).toHaveBeenCalledWith(tpl);
        expect(mocks.dhcpSmartStatus).toHaveBeenCalled();
        expect(mocks.addSuccessToast).toHaveBeenCalled();
    });

    it('toasts an error and does not reload on failure', async () => {
        mocks.dhcpSmartAddTemplate.mockRejectedValue(new Error('dup'));
        await addTemplate({
            id: 'iot',
            dns_servers: ['1.1.1.1'],
            default_gateway: '10.0.0.1',
            lease_duration: 3600,
        });
        expect(mocks.addErrorToast).toHaveBeenCalled();
        expect(mocks.dhcpSmartStatus).not.toHaveBeenCalled();
    });
});

describe('updateTemplate', () => {
    beforeEach(() => {
        vi.clearAllMocks();
        mocks.dhcpSmartUpdateTemplate.mockResolvedValue(undefined);
        mocks.dhcpSmartStatus.mockResolvedValue(STATUS_OK);
        mocks.getDhcpStatus.mockResolvedValue(undefined);
    });

    it('puts the template by id and reloads status', async () => {
        const tpl = {
            id: 'home',
            dns_servers: ['192.168.1.1'],
            default_gateway: '192.168.1.1',
            lease_duration: 43200,
        };
        await updateTemplate('home', tpl);
        expect(mocks.dhcpSmartUpdateTemplate).toHaveBeenCalledWith('home', tpl);
        expect(mocks.dhcpSmartStatus).toHaveBeenCalled();
    });
});

describe('deleteTemplate', () => {
    beforeEach(() => {
        vi.clearAllMocks();
        mocks.dhcpSmartDeleteTemplate.mockResolvedValue(undefined);
        mocks.dhcpSmartStatus.mockResolvedValue(STATUS_OK);
        mocks.getDhcpStatus.mockResolvedValue(undefined);
    });

    it('deletes the template by id and reloads status', async () => {
        await deleteTemplate('iot');
        expect(mocks.dhcpSmartDeleteTemplate).toHaveBeenCalledWith('iot');
        expect(mocks.dhcpSmartStatus).toHaveBeenCalled();
    });

    it('toasts an error on failure', async () => {
        mocks.dhcpSmartDeleteTemplate.mockRejectedValue(new Error('referenced'));
        await deleteTemplate('home');
        expect(mocks.addErrorToast).toHaveBeenCalled();
        expect(mocks.dhcpSmartStatus).not.toHaveBeenCalled();
    });
});

describe('addPolicy', () => {
    beforeEach(() => {
        vi.clearAllMocks();
        mocks.dhcpSmartAddPolicy.mockResolvedValue(undefined);
        mocks.dhcpSmartStatus.mockResolvedValue(STATUS_OK);
        mocks.getDhcpStatus.mockResolvedValue(undefined);
    });

    it('posts the policy and reloads status', async () => {
        const policy = { mac: 'aa:bb:cc:dd:ee:ff', template: 'home' };
        await addPolicy(policy);
        expect(mocks.dhcpSmartAddPolicy).toHaveBeenCalledWith(policy);
        expect(mocks.dhcpSmartStatus).toHaveBeenCalled();
    });
});

describe('deletePolicy', () => {
    beforeEach(() => {
        vi.clearAllMocks();
        mocks.dhcpSmartDeletePolicy.mockResolvedValue(undefined);
        mocks.dhcpSmartStatus.mockResolvedValue(STATUS_OK);
        mocks.getDhcpStatus.mockResolvedValue(undefined);
    });

    it('deletes the policy by canonical mac and reloads status', async () => {
        await deletePolicy('aa:bb:cc:dd:ee:ff');
        expect(mocks.dhcpSmartDeletePolicy).toHaveBeenCalledWith('aa:bb:cc:dd:ee:ff');
        expect(mocks.dhcpSmartStatus).toHaveBeenCalled();
    });
});
