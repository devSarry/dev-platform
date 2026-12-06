import { router, useForm } from '@inertiajs/react';
import { Mail, MessageSquare, Plus, Send, Trash2, Webhook } from 'lucide-react';
import { useState } from 'react';
import type { FormEvent, ReactNode } from 'react';

import { Badge } from '../../components/ui/Badge';
import { Button, Field, Input, Select, Sheet, Textarea } from '../../components/ui';
import { TenantSettingsLayout } from '../../components/tenant/TenantSettingsLayout';
import AppLayout from '../../layouts/AppLayout';
import type { NotificationCategories, NotificationChannelView, TenantRef } from '../../types';

interface Props {
    tenant: TenantRef;
    channels: NotificationChannelView[];
    can: { manageChannels: boolean };
}

const defaultCategories: NotificationCategories = {
    deployments: 'all',
    alerts: true,
    environment_changes: true,
    resource_changes: true,
};

export default function Notifications({ tenant, channels, can }: Props) {
    const [open, setOpen] = useState(false);

    return (
        <AppLayout title="Notifications">
            <TenantSettingsLayout tenant={tenant} active="notifications">
                <div className="mb-8 flex flex-wrap items-start justify-between gap-4">
                    <div>
                        <h1 className="text-xl font-semibold tracking-[-0.01em] text-zinc-900">Notifications</h1>
                        <p className="mt-1 text-[13px] text-zinc-500">
                            Where {tenant.name} hears about deployments, alerts and environment changes.
                        </p>
                    </div>
                    {can.manageChannels && (
                        <Button type="button" onClick={() => setOpen(true)}>
                            <Plus className="size-4" /> Add channel
                        </Button>
                    )}
                </div>

                <div className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                    {channels.length === 0 ? (
                        <div className="px-6 py-12 text-center">
                            <Webhook className="mx-auto size-5 text-zinc-400" />
                            <p className="mt-3 text-[13px] font-medium text-zinc-900">No notification channels</p>
                            <p className="mt-1 text-[12px] text-zinc-500">
                                Add Slack or email so your team hears about deployments and alerts.
                            </p>
                        </div>
                    ) : (
                        <ul className="divide-y divide-zinc-100">
                            {channels.map((channel) => (
                                <li key={channel.id} className="flex flex-wrap items-center gap-4 px-5 py-4">
                                    <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-zinc-100 text-zinc-600">
                                        {channel.kind === 'slack' ? (
                                            <MessageSquare className="size-4" />
                                        ) : (
                                            <Mail className="size-4" />
                                        )}
                                    </span>

                                    <div className="min-w-0 flex-1">
                                        <div className="flex flex-wrap items-center gap-2">
                                            <p className="truncate text-[13px] font-medium text-zinc-900">
                                                {channel.name}
                                            </p>
                                            {channel.is_default && <Badge tone="cloud">Default</Badge>}
                                        </div>
                                        <p className="mt-0.5 truncate text-[12px] text-zinc-500">{channel.target}</p>
                                    </div>

                                    <div className="flex flex-wrap items-center gap-1.5">
                                        {channel.categories.deployments !== 'off' && (
                                            <Badge tone="neutral">
                                                {channel.categories.deployments === 'all'
                                                    ? 'All deployments'
                                                    : 'Failed deploys'}
                                            </Badge>
                                        )}
                                        {channel.categories.alerts && <Badge tone="neutral">Alerts</Badge>}
                                        {channel.categories.environment_changes && (
                                            <Badge tone="neutral">Environment changes</Badge>
                                        )}
                                        {channel.categories.resource_changes && (
                                            <Badge tone="neutral">Resource changes</Badge>
                                        )}
                                    </div>

                                    {can.manageChannels && (
                                        <div className="flex items-center gap-1.5">
                                            <Button
                                                type="button"
                                                variant="secondary"
                                                size="sm"
                                                onClick={() =>
                                                    router.post(
                                                        `/tenants/${tenant.slug}/settings/notifications/${channel.id}/test`,
                                                        {},
                                                        { preserveScroll: true },
                                                    )
                                                }
                                            >
                                                <Send className="size-3.5" /> Send test
                                            </Button>
                                            <Button
                                                type="button"
                                                variant="ghost"
                                                size="sm"
                                                aria-label={`Delete ${channel.name}`}
                                                onClick={() => {
                                                    if (confirm(`Delete the channel ${channel.name}?`)) {
                                                        router.delete(
                                                            `/tenants/${tenant.slug}/settings/notifications/${channel.id}`,
                                                            { preserveScroll: true },
                                                        );
                                                    }
                                                }}
                                            >
                                                <Trash2 className="size-3.5" />
                                            </Button>
                                        </div>
                                    )}
                                </li>
                            ))}
                        </ul>
                    )}
                </div>

                <p className="mt-3 text-[12px] text-zinc-500">
                    Alert rules in every environment use this tenant&apos;s default channels unless an application
                    routes them elsewhere.
                </p>
            </TenantSettingsLayout>

            {can.manageChannels && <AddChannelSheet open={open} onClose={() => setOpen(false)} tenant={tenant} />}
        </AppLayout>
    );
}

function AddChannelSheet({ open, onClose, tenant }: { open: boolean; onClose: () => void; tenant: TenantRef }) {
    const form = useForm({
        kind: 'slack',
        name: '',
        webhook_url: '',
        emails: '',
        is_default: true,
        categories: { ...defaultCategories },
    });

    function setCategory<K extends keyof NotificationCategories>(key: K, value: NotificationCategories[K]) {
        form.setData('categories', { ...form.data.categories, [key]: value });
    }

    function submit(event: FormEvent) {
        event.preventDefault();
        form.transform((data) => ({
            ...data,
            emails: data.emails
                .split(/[\s,]+/)
                .map((email) => email.trim())
                .filter(Boolean),
        }));
        form.post(`/tenants/${tenant.slug}/settings/notifications`, {
            preserveScroll: true,
            onSuccess: () => {
                form.reset();
                onClose();
            },
        });
    }

    return (
        <Sheet
            open={open}
            onClose={onClose}
            title="Add notification channel"
            description="Slack incoming webhooks and email address lists."
            footer={
                <>
                    <Button type="button" variant="ghost" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button type="submit" form="add-channel" disabled={form.processing}>
                        {form.processing ? 'Adding…' : 'Add channel'}
                    </Button>
                </>
            }
        >
            <form id="add-channel" onSubmit={submit} className="space-y-5">
                <Field label="Kind" htmlFor="kind">
                    <Select
                        id="kind"
                        value={form.data.kind}
                        onChange={(event) => form.setData('kind', event.target.value)}
                    >
                        <option value="slack">Slack</option>
                        <option value="email">Email</option>
                    </Select>
                </Field>

                <Field label="Name" htmlFor="name" required error={form.errors.name}>
                    <Input
                        id="name"
                        value={form.data.name}
                        onChange={(event) => form.setData('name', event.target.value)}
                        placeholder="Platform alerts"
                        required
                    />
                </Field>

                {form.data.kind === 'slack' ? (
                    <Field
                        label="Slack webhook URL"
                        htmlFor="webhook_url"
                        required
                        hint="Write-only. Stored in the secret store, never in Git or the database."
                        error={form.errors.webhook_url}
                    >
                        <Input
                            id="webhook_url"
                            value={form.data.webhook_url}
                            onChange={(event) => form.setData('webhook_url', event.target.value)}
                            placeholder="https://hooks.slack.com/services/…"
                            required
                        />
                    </Field>
                ) : (
                    <Field
                        label="Email addresses"
                        htmlFor="emails"
                        required
                        hint="One address per line, or separated by commas."
                        error={form.errors.emails}
                    >
                        <Textarea
                            id="emails"
                            value={form.data.emails}
                            onChange={(event) => form.setData('emails', event.target.value)}
                            placeholder={'team@example.com\noncall@example.com'}
                            required
                        />
                    </Field>
                )}

                <div className="rounded-lg border border-zinc-200 bg-zinc-50 p-4">
                    <p className="text-[12px] font-medium text-zinc-900">Notify me about</p>

                    <div className="mt-3 space-y-3">
                        <Field label="Deployments" htmlFor="category-deployments">
                            <Select
                                id="category-deployments"
                                value={form.data.categories.deployments}
                                onChange={(event) =>
                                    setCategory(
                                        'deployments',
                                        event.target.value as NotificationCategories['deployments'],
                                    )
                                }
                            >
                                <option value="all">All deployments</option>
                                <option value="failures">Failed deployments only</option>
                                <option value="off">Nothing</option>
                            </Select>
                        </Field>

                        <ToggleRow
                            label="Alerts"
                            description="Alert rules firing in any environment."
                            checked={form.data.categories.alerts}
                            onChange={(value) => setCategory('alerts', value)}
                        />
                        <ToggleRow
                            label="Environment changes"
                            description="Created, updated and deleted environments."
                            checked={form.data.categories.environment_changes}
                            onChange={(value) => setCategory('environment_changes', value)}
                        />
                        <ToggleRow
                            label="Resource changes"
                            description="Database, cache and bucket changes."
                            checked={form.data.categories.resource_changes}
                            onChange={(value) => setCategory('resource_changes', value)}
                        />
                    </div>
                </div>

                <ToggleRow
                    label="Default channel"
                    description="Alert rules use default channels unless an app routes elsewhere."
                    checked={form.data.is_default}
                    onChange={(value) => form.setData('is_default', value)}
                />
            </form>
        </Sheet>
    );
}

function ToggleRow({
    label,
    description,
    checked,
    onChange,
}: {
    label: ReactNode;
    description: string;
    checked: boolean;
    onChange: (value: boolean) => void;
}) {
    return (
        <label className="flex cursor-pointer items-center justify-between gap-4">
            <span className="min-w-0">
                <span className="block text-[13px] text-zinc-900">{label}</span>
                <span className="mt-0.5 block text-[12px] text-zinc-500">{description}</span>
            </span>
            <button
                type="button"
                role="switch"
                aria-checked={checked}
                onClick={() => onChange(!checked)}
                className={`relative h-5 w-9 shrink-0 rounded-full transition-colors ${
                    checked ? 'bg-blue-600' : 'bg-zinc-300'
                }`}
            >
                <span
                    className={`absolute top-0.5 size-4 rounded-full bg-white shadow transition-all ${
                        checked ? 'left-[18px]' : 'left-0.5'
                    }`}
                />
            </button>
        </label>
    );
}
