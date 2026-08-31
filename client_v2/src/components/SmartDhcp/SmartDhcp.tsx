import { createMemo, createSignal, onMount, Show } from 'solid-js';
import cn from 'clsx';

import intl from 'panel/common/intl';
import theme from 'panel/lib/theme';
import { Breadcrumbs } from 'panel/common/ui/Breadcrumbs';
import { Tabs } from 'panel/common/ui/Tabs';
import { Banner } from 'panel/common/ui/Banner';
import { SettingRow } from 'panel/common/ui/SettingRow';
import { ConfirmDialog } from 'panel/common/ui/ConfirmDialog';
import { Select } from 'panel/common/controls/Select';
import { PageLoader } from 'panel/common/ui/Loader';
import { RoutePath } from 'panel/components/Routes/Paths';
import {
    smartDhcpState,
    getSmartDhcpStatus,
    setSmartDhcpGlobal,
} from 'panel/stores/smartDhcp';

import { TemplatesTab } from './blocks/TemplatesTab/TemplatesTab';
import { PoliciesTab } from './blocks/PoliciesTab/PoliciesTab';
import { OrphansTab } from './blocks/OrphansTab/OrphansTab';
import s from './SmartDhcp.module.pcss';

const SMART_TABS = {
    TEMPLATES: 'templates',
    POLICIES: 'policies',
    ORPHANS: 'orphans',
} as const;

export const SmartDhcp = () => {
    const [activeTab, setActiveTab] = createSignal<string>(SMART_TABS.TEMPLATES);
    const [confirmEnable, setConfirmEnable] = createSignal(false);

    onMount(() => {
        getSmartDhcpStatus();
    });

    const statusText = createMemo(() => {
        if (!smartDhcpState.enabled) return intl.getMessage('dhcp_smart_status_disabled');
        return smartDhcpState.valid
            ? intl.getMessage('dhcp_smart_status_enabled')
            : intl.getMessage('dhcp_smart_status_invalid');
    });

    const statusChipClass = createMemo(() => {
        if (!smartDhcpState.enabled) return s.statusChip_disabled;
        return smartDhcpState.valid ? s.statusChip_enabled : s.statusChip_invalid;
    });

    const templateOptions = createMemo(() =>
        smartDhcpState.templates.map((t) => ({ value: t.id, label: t.id })),
    );

    const selectedTemplateOption = createMemo(() =>
        templateOptions().find((o) => o.value === smartDhcpState.defaultTemplate),
    );

    const handleToggle = (checked: boolean) => {
        if (checked && !smartDhcpState.enabled) {
            setConfirmEnable(true);
            return;
        }
        setSmartDhcpGlobal({ enabled: checked });
    };

    const handleConfirmEnable = () => {
        setConfirmEnable(false);
        setSmartDhcpGlobal({ enabled: true });
    };

    const handleCancelEnable = () => {
        setConfirmEnable(false);
    };

    const handleDefaultChange = (option: { value: string }) => {
        setSmartDhcpGlobal({
            enabled: smartDhcpState.enabled,
            defaultTemplate: option.value,
        });
    };

    const isLoaded = () => !smartDhcpState.processingStatus;

    return (
        <div class={cn(theme.layout.container, theme.layout.container_compact)}>
            <div class={theme.layout.containerIn}>
                <div class={s.breadcrumbs}>
                    <Breadcrumbs
                        parentLinks={[
                            {
                                path: RoutePath.Dhcp,
                                title: intl.getMessage('dhcp'),
                            },
                        ]}
                        currentTitle={intl.getMessage('dhcp_smart')}
                    />
                </div>

                <Show when={isLoaded()} fallback={<PageLoader />}>
                    <div class={s.header}>
                        <h1
                            class={cn(
                                theme.layout.title,
                                theme.title.h4,
                                theme.title.h3_tablet,
                                s.title,
                            )}
                        >
                            {intl.getMessage('dhcp_smart')}
                        </h1>
                    </div>

                    <Show when={smartDhcpState.enabled && !smartDhcpState.valid}>
                        <div class={s.banner}>
                            <Banner
                                variant="critical"
                                message={intl.getMessage('dhcp_smart_invalid_banner')}
                                data-testid="smart-dhcp-invalid-banner"
                            />
                        </div>
                    </Show>

                    <div class={s.settingsCard}>
                        <SettingRow
                            id="smart_dhcp_enable"
                            variant="switch"
                            title={intl.getMessage('dhcp_smart_enable')}
                            description={intl.getMessage('dhcp_smart_desc')}
                            checked={smartDhcpState.enabled}
                            onChange={handleToggle}
                        />

                        <div class={s.statusRow}>
                            <span class={cn(s.statusChip, statusChipClass())}>
                                {statusText()}
                            </span>
                        </div>

                        <div class={s.defaultRow}>
                            <span class={theme.text.t3}>
                                {intl.getMessage('dhcp_smart_default_template')}
                            </span>
                            <Select
                                options={templateOptions()}
                                value={selectedTemplateOption()}
                                onChange={handleDefaultChange}
                                size="responsive"
                                height="big"
                                isDisabled={!smartDhcpState.enabled}
                            />
                            <span class={cn(theme.text.t3, s.emptyState)}>
                                {intl.getMessage('dhcp_smart_default_template_desc')}
                            </span>
                        </div>
                    </div>

                    <Tabs
                        activeTab={activeTab()}
                        onTabChange={setActiveTab}
                        variant="filled"
                        class={s.tabs}
                        contentClass={s.tabContent}
                        fullWidth
                        tabs={[
                            {
                                id: SMART_TABS.TEMPLATES,
                                label: intl.getMessage('dhcp_smart_templates_tab'),
                                content: <TemplatesTab />,
                            },
                            {
                                id: SMART_TABS.POLICIES,
                                label: intl.getMessage('dhcp_smart_policies_tab'),
                                content: <PoliciesTab />,
                            },
                            {
                                id: SMART_TABS.ORPHANS,
                                label: intl.getMessage('dhcp_smart_orphans_tab'),
                                content: <OrphansTab />,
                            },
                        ]}
                    />

                    <Show when={confirmEnable()}>
                        <ConfirmDialog
                            title={intl.getMessage('dhcp_smart_enable_confirm_title')}
                            text={intl.getMessage('dhcp_smart_enable_confirm_desc')}
                            buttonText={intl.getMessage('enable')}
                            cancelText={intl.getMessage('cancel')}
                            buttonVariant="primary"
                            onConfirm={handleConfirmEnable}
                            onClose={handleCancelEnable}
                        />
                    </Show>
                </Show>
            </div>
        </div>
    );
};
