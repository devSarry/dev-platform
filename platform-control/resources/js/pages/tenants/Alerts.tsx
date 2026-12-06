import { router, useForm } from '@inertiajs/react';
import { BellRing, Plus } from 'lucide-react';
import { useState } from 'react';
import type { FormEvent } from 'react';

import { Badge } from '../../components/ui/Badge';
import { Button, Field, Input, Select, Sheet, Switch } from '../../components/ui';
import { TenantSettingsLayout } from '../../components/tenant/TenantSettingsLayout';
import AppLayout from '../../layouts/AppLayout';
import type { AlertGroup, AlertRuleView, ChannelOption, TenantRef } from '../../types';

interface Props {
    tenant: TenantRef;
    groups: AlertGroup[];
    channels: ChannelOption[];
    can: { manageAlerts: boolean };
}

export default function Alerts({ tenant, groups, channels, can }: Props) {
    const [editing, setEditing] = useState<{ group: AlertGroup; rule: AlertRuleView } | null>(null);
    const [adding, setAdding] = useState(false);
    const actionable = groups.filter((group) => group.can_edit);

    function toggleRule(group: AlertGroup, rule: AlertRuleView, enabled: boolean) {
        router.put(
            `/tenants/${tenant.slug}/settings/alerts/${rule.id}`,
            {
                threshold: rule.threshold,
                for_duration: rule.for_duration,
                severity: rule.severity,
                enabled,
                mute_for: '',
                channel_ids: group.channel_ids,
            },
            { preserveScroll: true },
        );
    }

    return (
        <AppLayout title="Alerts">
            <TenantSettingsLayout tenant={tenant} active="alerts">
                <div className="mb-8 flex flex-wrap items-start justify-between gap-4">
                    <div>
                        <h1 className="text-xl font-semibold tracking-[-0.01em] text-zinc-900">Alerts</h1>
                        <p className="mt-1 text-[13px] text-zinc-500">
                            Default rules per environment, with thresholds you control. Rules render to Prometheus or
                            Cloud Monitoring through Git.
                        </p>
                    </div>
                    {can.manageAlerts && actionable.length > 0 && (
                        <Button type="button" onClick={() => setAdding(true)}>
                            <Plus className="size-4" /> Custom rule
                        </Button>
                    )}
                </div>

                {groups.length === 0 ? (
                    <div className="rounded-xl border border-zinc-200 bg-white px-6 py-12 text-center shadow-sm">
                        <BellRing className="mx-auto size-5 text-zinc-400" />
                        <p className="mt-3 text-[13px] font-medium text-zinc-900">No environments yet</p>
                        <p className="mt-1 text-[12px] text-zinc-500">
                            Create an application and environment to get default alert rules.
                        </p>
                    </div>
                ) : (
                    <div className="space-y-6">
                        {groups.map((group) => (
                            <section
                                key={`${group.application.slug}-${group.environment.name}`}
                                className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm"
                            >
                                <div className="flex flex-wrap items-center justify-between gap-3 border-b border-zinc-200 bg-zinc-50 px-5 py-3.5">
                                    <div className="flex min-w-0 items-center gap-2">
                                        <h2 className="truncate text-[14px] font-medium text-zinc-900">
                                            {group.application.name}
                                            <span className="text-zinc-400"> · </span>
                                            <span className="text-zinc-600">{group.environment.name}</span>
                                        </h2>
                                        <Badge tone="neutral">{group.environment.tier}</Badge>
                                        {group.prod && <Badge tone="warning">Owner only</Badge>}
                                    </div>
                                    <p className="truncate text-[12px] text-zinc-500">
                                        {group.channel_names.length > 0
                                            ? `Channels: ${group.channel_names.join(', ')}`
                                            : 'No channels routed'}
                                    </p>
                                </div>

                                <table className="w-full border-collapse text-left">
                                    <thead>
                                        <tr className="border-b border-zinc-100">
                                            <th className="px-5 py-2.5 text-[12px] font-medium text-zinc-500">Rule</th>
                                            <th className="px-5 py-2.5 text-[12px] font-medium text-zinc-500">
                                                Condition
                                            </th>
                                            <th className="w-28 px-5 py-2.5 text-[12px] font-medium text-zinc-500">
                                                Severity
                                            </th>
                                            <th className="w-24 px-5 py-2.5 text-[12px] font-medium text-zinc-500">
                                                Enabled
                                            </th>
                                            <th className="w-32 px-5 py-2.5 text-[12px] font-medium text-zinc-500">
                                                Muted
                                            </th>
                                        </tr>
                                    </thead>
                                    <tbody>
                                        {group.rules.map((rule) => (
                                            <tr
                                                key={rule.id}
                                                onClick={() => group.can_edit && setEditing({ group, rule })}
                                                className={`border-b border-zinc-100 last:border-0 ${
                                                    group.can_edit ? 'cursor-pointer hover:bg-zinc-50' : ''
                                                }`}
                                            >
                                                <td className="px-5 py-3 text-[13px] text-zinc-900">
                                                    {rule.name}
                                                    {rule.custom && (
                                                        <span className="ml-2 text-[11px] text-zinc-400">custom</span>
                                                    )}
                                                </td>
                                                <td className="max-w-0 px-5 py-3">
                                                    <p
                                                        className="truncate font-mono text-[12px] text-zinc-600"
                                                        title={rule.condition}
                                                    >
                                                        {rule.condition}
                                                    </p>
                                                </td>
                                                <td className="px-5 py-3">
                                                    <Badge
                                                        tone={rule.severity === 'critical' ? 'danger' : 'warning'}
                                                        dot
                                                    >
                                                        {rule.severity}
                                                    </Badge>
                                                </td>
                                                <td className="px-5 py-3" onClick={(event) => event.stopPropagation()}>
                                                    <Switch
                                                        label="Enabled"
                                                        checked={rule.enabled}
                                                        disabled={!group.can_edit}
                                                        onCheckedChange={(value) => toggleRule(group, rule, value)}
                                                    />
                                                </td>
                                                <td className="px-5 py-3 text-[12px] text-zinc-500">
                                                    {rule.muted_until ? mutedLabel(rule.muted_until) : '—'}
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </section>
                        ))}
                    </div>
                )}
            </TenantSettingsLayout>

            {editing && (
                <EditRuleSheet
                    key={editing.rule.id}
                    tenant={tenant}
                    group={editing.group}
                    rule={editing.rule}
                    channels={channels}
                    onClose={() => setEditing(null)}
                />
            )}

            {adding && (
                <CustomRuleSheet
                    tenant={tenant}
                    groups={actionable}
                    channels={channels}
                    onClose={() => setAdding(false)}
                />
            )}
        </AppLayout>
    );
}

function EditRuleSheet({
    tenant,
    group,
    rule,
    channels,
    onClose,
}: {
    tenant: TenantRef;
    group: AlertGroup;
    rule: AlertRuleView;
    channels: ChannelOption[];
    onClose: () => void;
}) {
    const [channelIDs, setChannelIDs] = useState<number[]>(group.channel_ids);
    const form = useForm({
        threshold: rule.threshold,
        for_duration: rule.for_duration,
        severity: rule.severity,
        enabled: rule.enabled,
        mute_for: '',
        custom: rule.custom,
        mute_mode: '',
    });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.transform((data) => ({
            threshold: data.threshold,
            for_duration: data.for_duration,
            severity: data.severity,
            enabled: data.enabled,
            mute_for: data.mute_mode,
            channel_ids: channelIDs,
        }));
        form.put(`/tenants/${tenant.slug}/settings/alerts/${rule.id}`, {
            preserveScroll: true,
            onSuccess: onClose,
        });
    }

    return (
        <Sheet
            open
            onClose={onClose}
            title={rule.name}
            description={`${group.application.name} · ${group.environment.name}`}
            footer={
                <>
                    <Button type="button" variant="ghost" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button type="submit" form="edit-rule" disabled={form.processing}>
                        {form.processing ? 'Saving…' : 'Save rule'}
                    </Button>
                </>
            }
        >
            <form id="edit-rule" onSubmit={submit} className="space-y-5">
                <p className="rounded-lg bg-zinc-50 px-3 py-2 font-mono text-[12px] break-all text-zinc-600">
                    {rule.condition}
                </p>

                {!rule.custom && (
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Field label="Threshold" htmlFor="threshold" error={form.errors.threshold}>
                            <Input
                                id="threshold"
                                type="number"
                                step="any"
                                value={form.data.threshold}
                                onChange={(event) => form.setData('threshold', Number(event.target.value))}
                            />
                        </Field>
                        <Field label="For" htmlFor="for_duration" error={form.errors.for_duration}>
                            <Input
                                id="for_duration"
                                value={form.data.for_duration}
                                onChange={(event) => form.setData('for_duration', event.target.value)}
                                placeholder="5m"
                            />
                        </Field>
                    </div>
                )}

                {rule.custom && (
                    <Field label="For" htmlFor="for_duration" error={form.errors.for_duration}>
                        <Input
                            id="for_duration"
                            value={form.data.for_duration}
                            onChange={(event) => form.setData('for_duration', event.target.value)}
                        />
                    </Field>
                )}

                <Field label="Severity" htmlFor="severity">
                    <Select
                        id="severity"
                        value={form.data.severity}
                        onChange={(event) => form.setData('severity', event.target.value)}
                    >
                        <option value="critical">Critical</option>
                        <option value="warning">Warning</option>
                    </Select>
                </Field>

                <Field label="Mute" htmlFor="mute_mode" hint="Muted rules stop rendering until the mute ends.">
                    <Select
                        id="mute_mode"
                        value={form.data.mute_mode}
                        onChange={(event) => form.setData('mute_mode', event.target.value)}
                    >
                        <option value="">Keep current</option>
                        <option value="1h">For 1 hour</option>
                        <option value="4h">For 4 hours</option>
                        <option value="24h">For 24 hours</option>
                        <option value="unmute">Unmute now</option>
                    </Select>
                </Field>

                <Switch
                    checked={form.data.enabled}
                    onCheckedChange={(value) => form.setData('enabled', value)}
                    label="Enabled"
                    description="Turn the rule off without deleting it."
                />

                <ChannelPicker channels={channels} selected={channelIDs} onChange={setChannelIDs} />
            </form>
        </Sheet>
    );
}

function CustomRuleSheet({
    tenant,
    groups,
    channels,
    onClose,
}: {
    tenant: TenantRef;
    groups: AlertGroup[];
    channels: ChannelOption[];
    onClose: () => void;
}) {
    const first = groups[0];
    const [channelIDs, setChannelIDs] = useState<number[]>(first?.channel_ids ?? []);
    const form = useForm({
        application_slug: first?.application.slug ?? '',
        environment_name: first?.environment.name ?? '',
        name: '',
        expr: '',
        for_duration: '5m',
        severity: 'warning',
    });

    function environmentLabel(group: AlertGroup): string {
        return `${group.application.name} · ${group.environment.name}`;
    }

    function submit(event: FormEvent) {
        event.preventDefault();
        form.transform((data) => ({ ...data, channel_ids: channelIDs }));
        form.post(`/tenants/${tenant.slug}/settings/alerts`, {
            preserveScroll: true,
            onSuccess: onClose,
        });
    }

    return (
        <Sheet
            open
            onClose={onClose}
            title="Custom alert rule"
            description="A PromQL expression, validated against Prometheus before it renders."
            footer={
                <>
                    <Button type="button" variant="ghost" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button type="submit" form="custom-rule" disabled={form.processing}>
                        {form.processing ? 'Creating…' : 'Create rule'}
                    </Button>
                </>
            }
        >
            <form id="custom-rule" onSubmit={submit} className="space-y-5">
                <Field label="Environment" htmlFor="scope">
                    <Select
                        id="scope"
                        value={`${form.data.application_slug}|${form.data.environment_name}`}
                        onChange={(event) => {
                            const group = groups.find(
                                (item) => `${item.application.slug}|${item.environment.name}` === event.target.value,
                            );
                            if (group) {
                                form.setData('application_slug', group.application.slug);
                                form.setData('environment_name', group.environment.name);
                                setChannelIDs(group.channel_ids);
                            }
                        }}
                    >
                        {groups.map((group) => (
                            <option
                                key={`${group.application.slug}-${group.environment.name}`}
                                value={`${group.application.slug}|${group.environment.name}`}
                            >
                                {environmentLabel(group)}
                            </option>
                        ))}
                    </Select>
                </Field>

                <Field label="Name" htmlFor="rule-name" required error={form.errors.name}>
                    <Input
                        id="rule-name"
                        value={form.data.name}
                        onChange={(event) => form.setData('name', event.target.value)}
                        placeholder="Queue backlog"
                        required
                    />
                </Field>

                <Field
                    label="PromQL expression"
                    htmlFor="expr"
                    required
                    hint="The expression should return the series that should alert."
                    error={form.errors.expr}
                >
                    <textarea
                        id="expr"
                        value={form.data.expr}
                        onChange={(event) => form.setData('expr', event.target.value)}
                        rows={4}
                        className="w-full rounded-md border border-zinc-300 bg-white px-3 py-2 font-mono text-[12px] text-zinc-900 shadow-sm focus:border-zinc-400 focus:ring-2 focus:ring-blue-500/20 focus:outline-none"
                        placeholder='sum(rate(http_server_request_duration_seconds_count{namespace="…"}[5m])) > 10'
                        required
                    />
                </Field>

                <div className="grid gap-4 sm:grid-cols-2">
                    <Field label="For" htmlFor="custom-for" error={form.errors.for_duration}>
                        <Input
                            id="custom-for"
                            value={form.data.for_duration}
                            onChange={(event) => form.setData('for_duration', event.target.value)}
                        />
                    </Field>
                    <Field label="Severity" htmlFor="custom-severity">
                        <Select
                            id="custom-severity"
                            value={form.data.severity}
                            onChange={(event) => form.setData('severity', event.target.value)}
                        >
                            <option value="warning">Warning</option>
                            <option value="critical">Critical</option>
                        </Select>
                    </Field>
                </div>

                <ChannelPicker channels={channels} selected={channelIDs} onChange={setChannelIDs} />
            </form>
        </Sheet>
    );
}

function ChannelPicker({
    channels,
    selected,
    onChange,
}: {
    channels: ChannelOption[];
    selected: number[];
    onChange: (ids: number[]) => void;
}) {
    return (
        <div className="rounded-lg border border-zinc-200 bg-zinc-50 p-4">
            <p className="text-[12px] font-medium text-zinc-900">Notification channels for this app</p>
            {channels.length === 0 ? (
                <p className="mt-2 text-[12px] text-zinc-500">
                    No channels yet. Add one under Settings → Notifications.
                </p>
            ) : (
                <div className="mt-3 space-y-2">
                    {channels.map((channel) => (
                        <label key={channel.id} className="flex cursor-pointer items-center gap-2.5 text-[13px]">
                            <input
                                type="checkbox"
                                className="size-4 accent-blue-600"
                                checked={selected.includes(channel.id)}
                                onChange={(event) => {
                                    if (event.target.checked) {
                                        onChange([...selected, channel.id]);
                                    } else {
                                        onChange(selected.filter((id) => id !== channel.id));
                                    }
                                }}
                            />
                            <span className="text-zinc-900">{channel.name}</span>
                            <span className="text-[11px] text-zinc-400">{channel.kind}</span>
                        </label>
                    ))}
                </div>
            )}
        </div>
    );
}

function mutedLabel(value: string): string {
    const until = new Date(value);
    if (until.getTime() <= Date.now()) {
        return '—';
    }

    return `Until ${until.toLocaleString([], { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' })}`;
}
