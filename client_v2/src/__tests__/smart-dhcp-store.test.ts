import { describe, it, expect, vi, beforeEach } from 'vitest';

const mocks = vi.hoisted(() => ({
    dhcpSmartStatus: vi.fn(),
    dhcpSmartSetConfig: vi.fn(),
    getDhcpStatus: vi.fn(),
    addErrorToast: vi.fn(),
    addSuccessToast: vi.fn(),
}));

vi.mock('panel/api/generated', () => ({
    dhcpSmartStatus: mocks.dhcpSmartStatus,
    dhcpSmartSetConfig: mocks.dhcpSmartSetConfig,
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
    templates: [
        {
            id: 'home',
            dns_servers: ['192.168.1.1'],
            default_gateway: '192.168.1.1',
            lease_duration: 86400,
        },
    ],
    policies: [{ mac: 'aa:bb:cc:dd:ee:ff', template: 'home' }],
};

describe('getSmartDhcpStatus', () => {
    beforeEach(() => vi.clearAllMocks());

    it('populates state from the status endpoint', async () => {
        mocks.dhcpSmartStatus.mockResolvedValue(STATUS_OK);
        mocks.getDhcpStatus.mockResolvedValue(undefined);
        await getSmartDhcpStatus();
        expect(smartDhcpState.enabled).toBe(true);
        expect(smartDhcpState.valid).toBe(true);
        expect(smartDhcpState.templates).toHaveLength(1);
        expect(smartDhcpState.policies).toHaveLength(1);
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
        await setSmartDhcpGlobal(false);
        expect(mocks.dhcpSmartSetConfig).toHaveBeenCalledWith(
            expect.objectContaining({
                enabled: false,
                templates: STATUS_OK.templates,
                policies: STATUS_OK.policies,
            }),
        );
    });

    it('reloads smart and dhcp status after a successful write', async () => {
        await setSmartDhcpGlobal(true);
        expect(mocks.dhcpSmartStatus).toHaveBeenCalled();
        expect(mocks.getDhcpStatus).toHaveBeenCalled();
        expect(mocks.addSuccessToast).toHaveBeenCalled();
    });

    it('toasts an error and resynchronizes on failure', async () => {
        mocks.dhcpSmartSetConfig.mockRejectedValue(new Error('invalid'));
        await setSmartDhcpGlobal(true);
        expect(mocks.addErrorToast).toHaveBeenCalled();
        expect(mocks.dhcpSmartStatus).toHaveBeenCalled();
        expect(mocks.getDhcpStatus).not.toHaveBeenCalled();
    });
});

describe('template operations install the full next config', () => {
    beforeEach(() => {
        vi.clearAllMocks();
        mocks.dhcpSmartSetConfig.mockResolvedValue(undefined);
        mocks.dhcpSmartStatus.mockResolvedValue(STATUS_OK);
        mocks.getDhcpStatus.mockResolvedValue(undefined);
    });

    it('addTemplate appends the template', async () => {
        const tpl = {
            id: 'iot',
            dns_servers: ['1.1.1.1'],
            default_gateway: '10.0.0.1',
            lease_duration: 3600,
        };
        await addTemplate(tpl);
        expect(mocks.dhcpSmartSetConfig).toHaveBeenCalledWith(
            expect.objectContaining({
                templates: [...STATUS_OK.templates, tpl],
                policies: STATUS_OK.policies,
            }),
        );
        expect(mocks.dhcpSmartStatus).toHaveBeenCalled();
    });

    it('updateTemplate replaces the template by id', async () => {
        const tpl = {
            id: 'home',
            dns_servers: ['192.168.1.1'],
            default_gateway: '192.168.1.1',
            lease_duration: 43200,
        };
        await updateTemplate('home', tpl);
        expect(mocks.dhcpSmartSetConfig).toHaveBeenCalledWith(
            expect.objectContaining({ templates: [tpl] }),
        );
    });

    it('deleteTemplate filters the template out', async () => {
        await deleteTemplate('home');
        expect(mocks.dhcpSmartSetConfig).toHaveBeenCalledWith(
            expect.objectContaining({ templates: [] }),
        );
    });

    it('a rejected template edit toasts an error and resynchronizes', async () => {
        mocks.dhcpSmartSetConfig.mockRejectedValue(new Error('dup'));
        await addTemplate({
            id: 'home',
            dns_servers: ['1.1.1.1'],
            default_gateway: '10.0.0.1',
            lease_duration: 3600,
        });
        expect(mocks.addErrorToast).toHaveBeenCalled();
        expect(mocks.dhcpSmartStatus).toHaveBeenCalled();
    });
});

describe('policy operations install the full next config', () => {
    beforeEach(() => {
        vi.clearAllMocks();
        mocks.dhcpSmartSetConfig.mockResolvedValue(undefined);
        mocks.dhcpSmartStatus.mockResolvedValue(STATUS_OK);
        mocks.getDhcpStatus.mockResolvedValue(undefined);
    });

    it('addPolicy appends the policy', async () => {
        const policy = { mac: '11:22:33:44:55:66', template: 'home' };
        await addPolicy(policy);
        expect(mocks.dhcpSmartSetConfig).toHaveBeenCalledWith(
            expect.objectContaining({
                policies: [...STATUS_OK.policies, policy],
            }),
        );
    });

    it('deletePolicy filters the policy out by mac', async () => {
        await deletePolicy('aa:bb:cc:dd:ee:ff');
        expect(mocks.dhcpSmartSetConfig).toHaveBeenCalledWith(
            expect.objectContaining({ policies: [] }),
        );
    });
});
