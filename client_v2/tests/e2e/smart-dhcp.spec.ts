import { test, expect, type Page } from '@playwright/test';

import { login } from '../helpers/login';

type MockTemplate = {
    id: string;
    dns_servers: string[];
    default_gateway: string;
    lease_duration: number;
};

type MockPolicy = {
    mac: string;
    template: string;
};

type MockStaticLease = {
    mac: string;
    ip: string;
    hostname: string;
};

type MockSmartDhcpStatus = {
    enabled: boolean;
    valid: boolean;
    templates: MockTemplate[];
    policies: MockPolicy[];
};

const HOME_TEMPLATE: MockTemplate = {
    id: 'home',
    dns_servers: ['192.168.1.1'],
    default_gateway: '192.168.1.1',
    lease_duration: 86400,
};

const GUEST_TEMPLATE: MockTemplate = {
    id: 'guest',
    dns_servers: ['1.1.1.1'],
    default_gateway: '192.168.1.1',
    lease_duration: 3600,
};

const WORK_TEMPLATE: MockTemplate = {
    id: 'work',
    dns_servers: ['8.8.8.8', '8.8.4.4'],
    default_gateway: '192.168.1.254',
    lease_duration: 43200,
};

const BASE_STATUS: MockSmartDhcpStatus = {
    enabled: false,
    valid: true,
    templates: [HOME_TEMPLATE, GUEST_TEMPLATE, WORK_TEMPLATE],
    policies: [{ mac: 'aa:bb:cc:dd:ee:ff', template: 'home' }],
};

const makeDhcpStatusResponse = (staticLeases: MockStaticLease[] = []) => ({
    enabled: true,
    interface_name: 'eth0',
    v4: {
        gateway_ip: '192.168.1.1',
        subnet_mask: '255.255.255.0',
        range_start: '192.168.1.100',
        range_end: '192.168.1.200',
        lease_duration: 86400,
    },
    v6: {
        range_start: '',
        lease_duration: 0,
    },
    leases: [],
    static_leases: staticLeases,
});

type SetupOptions = {
    staticLeases?: MockStaticLease[];
};

const setupSmartDhcpMocks = async (page: Page, options: SetupOptions = {}) => {
    const statusRef = { value: structuredClone(BASE_STATUS) };
    const configPayloadRef: { value: Record<string, unknown> | null } = { value: null };

    const fulfillJson = (route: any, body: Record<string, unknown>) => {
        route.fulfill({
            status: 200,
            contentType: 'application/json',
            body: JSON.stringify(body),
        });
    };

    await page.route('**/control/status', (route) => {
        fulfillJson(route, { dhcp_available: true });
    });

    await page.route('**/control/dhcp/status', (route) => {
        fulfillJson(route, makeDhcpStatusResponse(options.staticLeases));
    });

    await page.route('**/control/dhcp/smart/status', (route) => {
        fulfillJson(route, statusRef.value);
    });

    await page.route('**/control/dhcp/smart/set_config', async (route) => {
        const payload = await route.request().postDataJSON();
        configPayloadRef.value = payload;
        statusRef.value = { ...statusRef.value, ...payload, valid: true };
        fulfillJson(route, {});
    });

    return { statusRef, configPayloadRef };
};

const openSmartDhcpPage = async (page: Page) => {
    await page.goto('/#dhcp/smart');
    await expect(page.getByRole('heading', { name: 'Smart DHCP', level: 1 })).toBeVisible();
};

test.describe('Smart DHCP Page', () => {
    test.beforeEach(async ({ page }) => {
        await login(page);
    });

    test('loads and shows the disabled state', async ({ page }) => {
        await setupSmartDhcpMocks(page);
        await openSmartDhcpPage(page);

        await expect(page.getByText('Disabled', { exact: true })).toBeVisible();

        const templatesTab = page.getByRole('button', { name: 'Templates', exact: true });
        await expect(templatesTab).toBeVisible();

        await expect(page.getByTestId('smart-template-edit-home')).toBeVisible();
        await expect(page.getByTestId('smart-template-edit-guest')).toBeVisible();
        await expect(page.getByTestId('smart-template-edit-work')).toBeVisible();
    });

    test('shows the invalid-state banner when enabled but invalid', async ({ page }) => {
        const { statusRef } = await setupSmartDhcpMocks(page);
        statusRef.value.enabled = true;
        statusRef.value.valid = false;

        await openSmartDhcpPage(page);

        await expect(page.getByTestId('smart-dhcp-invalid-banner')).toBeVisible();
        await expect(
            page.getByText('Enabled, invalid — global DHCP in use', { exact: true }),
        ).toBeVisible();
    });

    test('switches between templates and policies', async ({ page }) => {
        await setupSmartDhcpMocks(page);
        await openSmartDhcpPage(page);

        await page.getByRole('button', { name: 'Policies', exact: true }).click();
        await expect(page.getByTestId('smart-policy-row')).toHaveCount(1);
        await expect(page.getByTestId('smart-policy-delete-aa:bb:cc:dd:ee:ff')).toBeVisible();

        await page.getByRole('button', { name: 'Templates', exact: true }).click();
        await expect(page.getByTestId('smart-template-edit-home')).toBeVisible();
    });

    test('disables delete for referenced templates', async ({ page }) => {
        await setupSmartDhcpMocks(page);
        await openSmartDhcpPage(page);

        const homeDelete = page.getByTestId('smart-template-delete-home');
        await expect(homeDelete).toBeDisabled();

        const guestDelete = page.getByTestId('smart-template-delete-guest');
        await expect(guestDelete).toBeEnabled();

        const workDelete = page.getByTestId('smart-template-delete-work');
        await expect(workDelete).toBeEnabled();
    });

    test('enables Smart DHCP and sends the full config', async ({ page }) => {
        const { configPayloadRef } = await setupSmartDhcpMocks(page);
        await openSmartDhcpPage(page);

        await expect(page.getByText('Disabled', { exact: true })).toBeVisible();

        await page.locator('label[for="smart_dhcp_enable"]').click();

        await expect(page.getByText('Enabled, applying', { exact: true })).toBeVisible();

        await expect.poll(() => configPayloadRef.value).not.toBeNull();
        expect(configPayloadRef.value?.enabled).toBe(true);
    });

    test('adds a DHCP Client Template through the modal', async ({ page }) => {
        const { statusRef, configPayloadRef } = await setupSmartDhcpMocks(page);
        await openSmartDhcpPage(page);

        await page.getByTestId('smart-template-add').click();

        await expect(page.getByRole('heading', { name: 'Add template' })).toBeVisible();

        await page.locator('#smart_template_id').fill('iot');
        await page.locator('#smart_template_dns_0').fill('192.168.1.10');
        await page.locator('#smart_template_gateway').fill('192.168.1.1');
        await page.locator('#smart_template_lease').fill('7200');

        await page.getByTestId('config-dialog-save').click();

        await expect(page.getByTestId('smart-template-delete-iot')).toBeVisible({
            timeout: 15_000,
        });

        const iotTemplate = statusRef.value.templates.find((t) => t.id === 'iot');
        expect(iotTemplate).toBeDefined();
        expect(iotTemplate?.dns_servers).toEqual(['192.168.1.10']);
        expect(iotTemplate?.default_gateway).toBe('192.168.1.1');
        expect(iotTemplate?.lease_duration).toBe(7200);
        expect(configPayloadRef.value?.templates).toHaveLength(4);
    });
});

test.describe('Smart DHCP Static Leases integration', () => {
    test.beforeEach(async ({ page }) => {
        await login(page);
    });

    test('warns before deleting a DHCP Reservation that has a matching Device DHCP Policy', async ({
        page,
    }) => {
        const mac = 'AA:BB:CC:DD:EE:FF';

        const { statusRef } = await setupSmartDhcpMocks(page, {
            staticLeases: [{ mac, ip: '192.168.1.51', hostname: 'test-device' }],
        });
        statusRef.value.enabled = true;
        statusRef.value.policies = [{ mac: mac.toLowerCase(), template: 'home' }];

        await page.goto('/#dhcp/leases');
        await expect(page.getByRole('heading', { name: 'DHCP leases', level: 1 })).toBeVisible();
        await page.getByTestId('static-lease-actions-dropdown').click();
        await page.getByRole('button', { name: 'Remove', exact: true }).click();

        await expect(
            page.getByText('A Smart DHCP policy for this MAC address', { exact: false }),
        ).toBeVisible();
    });

    test('does not warn when the reservation has no matching Device DHCP Policy', async ({
        page,
    }) => {
        const mac = '00:11:22:33:44:55';

        const { statusRef } = await setupSmartDhcpMocks(page, {
            staticLeases: [{ mac, ip: '192.168.1.52', hostname: 'other-device' }],
        });
        statusRef.value.enabled = true;
        statusRef.value.policies = [{ mac: 'aa:bb:cc:dd:ee:ff', template: 'home' }];

        await page.goto('/#dhcp/leases');
        await expect(page.getByRole('heading', { name: 'DHCP leases', level: 1 })).toBeVisible();
        await page.getByTestId('static-lease-actions-dropdown').click();
        await page.getByRole('button', { name: 'Remove', exact: true }).click();

        await expect(
            page.getByText('A Smart DHCP policy for this MAC address', { exact: false }),
        ).not.toBeVisible();
    });
});
