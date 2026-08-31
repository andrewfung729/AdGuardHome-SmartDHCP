import { createSignal, createEffect, Show } from 'solid-js';

import intl from 'panel/common/intl';
import theme from 'panel/lib/theme';
import { Dialog } from 'panel/common/ui/Dialog';
import { Button } from 'panel/common/ui/Button';
import { Select } from 'panel/common/controls/Select';
import { smartDhcpState } from 'panel/stores/smartDhcp';

type Props = {
    open: boolean;
    mac: string;
    processing: boolean;
    onSubmit: (templateId: string) => void;
    onClose: () => void;
};

export const AssignPolicyModal = (props: Props) => {
    const [templateId, setTemplateId] = createSignal('');

    createEffect(() => {
        if (props.open) {
            const existing = smartDhcpState.policies.find((p) => p.mac === props.mac);
            setTemplateId(existing?.template ?? smartDhcpState.defaultTemplate ?? '');
        }
    });

    const templateOptions = () =>
        smartDhcpState.templates.map((t) => ({ value: t.id, label: t.id }));

    const selectedOption = () =>
        templateOptions().find((o) => o.value === templateId());

    const handleSubmit = () => {
        if (templateId()) props.onSubmit(templateId());
    };

    return (
        <Dialog
            visible={props.open}
            title={intl.getMessage('dhcp_smart_policy_assign')}
            onClose={props.onClose}
            wrapClass="rc-dialog-update"
        >
            <div class={theme.form.group}>
                <div class={theme.form.input}>
                    <div class={theme.text.t3}>
                        {intl.getMessage('dhcp_smart_policy_assign_desc')}
                    </div>
                </div>
                <div class={theme.form.input}>
                    <div class={theme.text.t3}>
                        {intl.getMessage('dhcp_smart_policy_mac')}: {props.mac}
                    </div>
                </div>
                <Show when={templateOptions().length > 0}>
                    <div class={theme.form.input}>
                        <div class={theme.text.t3}>
                            {intl.getMessage('dhcp_smart_policy_template')}
                        </div>
                        <Select
                            options={templateOptions()}
                            value={selectedOption()}
                            onChange={(option: { value: string }) => setTemplateId(option.value)}
                            size="responsive"
                            height="big"
                        />
                    </div>
                </Show>
                <Show when={templateOptions().length === 0}>
                    <div class={theme.form.input}>
                        {intl.getMessage('dhcp_smart_no_templates')}
                    </div>
                </Show>
            </div>
            <div class={theme.dialog.footer}>
                <Button
                    variant="primary"
                    size="small"
                    disabled={props.processing || !templateId()}
                    class={theme.dialog.button}
                    onClick={handleSubmit}
                    data-testid="assign-policy-submit"
                >
                    {intl.getMessage('save')}
                </Button>
                <Button
                    variant="secondary"
                    size="small"
                    onClick={props.onClose}
                    disabled={props.processing}
                    class={theme.dialog.button}
                >
                    {intl.getMessage('cancel')}
                </Button>
            </div>
        </Dialog>
    );
};
