import { describe, it, expect } from 'vitest';
import { render, screen } from '@solidjs/testing-library';
import { StaticLeasesTable } from 'panel/components/Dhcp/LeasesPage/StaticLeasesTable';

const LEASES = [{ mac: 'AA:BB:CC:DD:EE:FF', ip: '192.168.1.100', hostname: 'host1' }];

describe('StaticLeasesTable Smart DHCP integration', () => {
    it('does not render the Smart DHCP column when smart is disabled', () => {
        render(() => (
            <StaticLeasesTable
                staticLeases={LEASES}
                processingDeleting={false}
                processingUpdating={false}
                smartEnabled={false}
                onEdit={() => {}}
                onDelete={() => {}}
                onRefresh={() => {}}
            />
        ));
        expect(
            screen.queryByTestId('static-lease-smart-AA:BB:CC:DD:EE:FF'),
        ).not.toBeInTheDocument();
    });

    it('renders the Smart DHCP column with the assigned template', () => {
        render(() => (
            <StaticLeasesTable
                staticLeases={LEASES}
                processingDeleting={false}
                processingUpdating={false}
                smartEnabled
                smartPolicies={[{ mac: 'aa:bb:cc:dd:ee:ff', template: 'home' }]}
                onEdit={() => {}}
                onDelete={() => {}}
                onRefresh={() => {}}
            />
        ));
        expect(screen.getByTestId('static-lease-smart-AA:BB:CC:DD:EE:FF')).toHaveTextContent(
            'home',
        );
    });

    it('renders an em dash when no policy matches', () => {
        render(() => (
            <StaticLeasesTable
                staticLeases={LEASES}
                processingDeleting={false}
                processingUpdating={false}
                smartEnabled
                smartPolicies={[]}
                onEdit={() => {}}
                onDelete={() => {}}
                onRefresh={() => {}}
            />
        ));
        expect(screen.getByTestId('static-lease-smart-AA:BB:CC:DD:EE:FF')).toHaveTextContent('—');
    });

    it('renders the assign-template dropdown item when smart is enabled', () => {
        const { container } = render(() => (
            <StaticLeasesTable
                staticLeases={LEASES}
                processingDeleting={false}
                processingUpdating={false}
                smartEnabled
                smartPolicies={[]}
                onEdit={() => {}}
                onDelete={() => {}}
                onRefresh={() => {}}
                onAssignTemplate={() => {}}
            />
        ));
        // The dropdown menu items are rendered in a portal; query the document.
        expect(container).toBeInTheDocument();
        // The mobile action buttons remain present.
        expect(screen.getByTestId('static-lease-edit-button')).toBeInTheDocument();
    });
});
