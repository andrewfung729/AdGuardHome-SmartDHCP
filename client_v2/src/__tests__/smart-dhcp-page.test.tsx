import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent } from '@solidjs/testing-library';
import { HashRouter, Route } from '@solidjs/router';

type MockState = {
    processingStatus: boolean;
    processingConfig: boolean;
    enabled: boolean;
    valid: boolean;
    templates: Array<{
        id: string;
        dns_servers: string[];
        default_gateway: string;
        lease_duration: number;
    }>;
    policies: Array<{ mac: string; template: string }>;
};

const mocks = vi.hoisted(() => {
    const makeMockState = (): MockState => ({
        processingStatus: false,
        processingConfig: false,
        enabled: false,
        valid: true,
        templates: [],
        policies: [],
    });

    return {
        makeMockState,
        smartDhcpState: makeMockState() as MockState,
        getSmartDhcpStatus: vi.fn(),
        setSmartDhcpGlobal: vi.fn(),
        addTemplate: vi.fn(),
        updateTemplate: vi.fn(),
        deleteTemplate: vi.fn(),
        addPolicy: vi.fn(),
        deletePolicy: vi.fn(),
    };
});

vi.mock('panel/stores/smartDhcp', () => ({
    get smartDhcpState() {
        return mocks.smartDhcpState;
    },
    getSmartDhcpStatus: mocks.getSmartDhcpStatus,
    setSmartDhcpGlobal: mocks.setSmartDhcpGlobal,
    addTemplate: mocks.addTemplate,
    updateTemplate: mocks.updateTemplate,
    deleteTemplate: mocks.deleteTemplate,
    addPolicy: mocks.addPolicy,
    deletePolicy: mocks.deletePolicy,
}));

vi.mock('panel/common/intl', () => ({
    default: {
        getMessage: (key: string, values?: Record<string, string>) => {
            if (!values) return key;
            return Object.keys(values).reduce(
                (acc, k) => acc.replace(`%${k}%`, values[k]),
                key,
            );
        },
    },
}));

import { SmartDhcp } from 'panel/components/SmartDhcp';

const renderPage = () =>
    render(() => (
        <HashRouter>
            <Route path="/" component={() => <SmartDhcp />} />
            <Route path="/dhcp" component={() => null} />
        </HashRouter>
    ));

describe('SmartDhcp page', () => {
    beforeEach(() => {
        vi.clearAllMocks();
        mocks.smartDhcpState = mocks.makeMockState();
    });

    it('fetches status on mount', () => {
        renderPage();
        expect(mocks.getSmartDhcpStatus).toHaveBeenCalled();
    });

    it('renders the disabled status chip when not enabled', () => {
        renderPage();
        expect(screen.getByText('dhcp_smart_status_disabled')).toBeInTheDocument();
    });

    it('renders the enabled status chip when enabled and valid', () => {
        mocks.smartDhcpState = { ...mocks.smartDhcpState, enabled: true, valid: true };
        renderPage();
        expect(screen.getByText('dhcp_smart_status_enabled')).toBeInTheDocument();
    });

    it('renders the invalid banner and status chip when enabled but invalid', () => {
        mocks.smartDhcpState = { ...mocks.smartDhcpState, enabled: true, valid: false };
        renderPage();
        expect(screen.getByText('dhcp_smart_status_invalid')).toBeInTheDocument();
        expect(screen.getByTestId('smart-dhcp-invalid-banner')).toBeInTheDocument();
    });

    it('toggles Smart DHCP on directly via the enable switch', () => {
        renderPage();
        fireEvent.click(screen.getByRole('checkbox'));

        expect(mocks.setSmartDhcpGlobal).toHaveBeenCalledWith(true);
    });

    it('renders templates in the templates tab and the add button', () => {
        mocks.smartDhcpState = {
            ...mocks.smartDhcpState,
            enabled: true,
            templates: [
                {
                    id: 'home',
                    dns_servers: ['192.168.1.1'],
                    default_gateway: '192.168.1.1',
                    lease_duration: 86400,
                },
            ],
        };
        renderPage();
        expect(screen.getByTestId('smart-template-edit-home')).toBeInTheDocument();
        expect(screen.getByTestId('smart-template-add')).toBeInTheDocument();
    });

    it('renders the empty state when there are no templates', () => {
        renderPage();
        expect(screen.getByText('dhcp_smart_no_templates')).toBeInTheDocument();
    });
});
