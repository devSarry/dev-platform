import { Link, router, useForm } from '@inertiajs/react';
import { Cloud, FileCode2, GitBranch, KeyRound, MonitorSmartphone, Network, Settings2 } from 'lucide-react';
import { useEffect, useState } from 'react';
import type { FormEvent, ReactNode } from 'react';

import { StatusDot } from '../../components/ui/StatusDot';
import { Button, Field, Input, Select, Sheet, Switch, Textarea } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { ApplicationDetail, EnvVar, SecretRow, TenantRef } from '../../types';

interface EnvironmentSettings {
    name: string;
    tier: string;
    cluster: string;
    deploy_trigger: string;
    scale_to_zero: boolean | null;
    secrets_generation?: number;
}

interface Props {
    tenant: TenantRef;
    application: ApplicationDetail;
    environment: EnvironmentSettings;
    section: string;
    variables?: EnvVar[];
    secrets?: SecretRow[];
    can_manage?: boolean;
}

const environmentSections = [
    { key: 'general', label: 'General' },
    { key: 'variables', label: 'Variables' },
    { key: 'deployments', label: 'Deployments' },
    { key: 'network', label: 'Network' },
    { key: 'preview-environments', label: 'Preview environments' },
];

const applicationSections = [{ key: 'application', label: 'General' }];

export default function Settings({ tenant, application, environment, section, variables, secrets, can_manage }: Props) {
    const base = `/tenants/${tenant.slug}/apps/${application.slug}`;
    const envPath = `${base}/envs/${environment.name}`;
    const settingsPath = `${envPath}/settings`;

    return (
        <AppLayout title={`Settings · ${environment.name}`}>
            <div className="grid gap-10 lg:grid-cols-[220px_minmax(0,1fr)]">
                <aside>
                    <h1 className="text-lg font-medium text-zinc-900">Settings</h1>

                    <p className="mt-6 text-[13px] font-medium text-zinc-500">Environment</p>
                    <nav className="mt-2 space-y-0.5">
                        {environmentSections.map((item) => (
                            <SubNavItem
                                key={item.key}
                                href={sectionHref(settingsPath, item.key)}
                                active={section === item.key}
                            >
                                {item.label}
                            </SubNavItem>
                        ))}
                    </nav>

                    <p className="mt-6 text-[13px] font-medium text-zinc-500">Application</p>
                    <nav className="mt-2 space-y-0.5">
                        {applicationSections.map((item) => (
                            <SubNavItem
                                key={item.key}
                                href={sectionHref(settingsPath, item.key)}
                                active={section === item.key}
                            >
                                {item.label}
                            </SubNavItem>
                        ))}
                    </nav>
                </aside>

                <div className="min-w-0">
                    {section === 'variables' ? (
                        <VariablesSection
                            variables={variables ?? []}
                            secrets={secrets ?? []}
                            canManage={can_manage ?? false}
                            settingsPath={settingsPath}
                        />
                    ) : (
                        <SettingsSection
                            tenant={tenant}
                            application={application}
                            environment={environment}
                            section={section}
                            envPath={envPath}
                        />
                    )}
                </div>
            </div>
        </AppLayout>
    );
}

function sectionHref(settingsPath: string, section: string): string {
    return section === 'general' ? settingsPath : `${settingsPath}/${section}`;
}

function SubNavItem({ href, active, children }: { href: string; active: boolean; children: ReactNode }) {
    return (
        <Link
            href={href}
            className={`block rounded-md px-3 py-1.5 text-[13px] transition-colors ${
                active ? 'bg-zinc-100 font-medium text-zinc-900' : 'text-zinc-600 hover:bg-zinc-50 hover:text-zinc-900'
            }`}
        >
            {children}
        </Link>
    );
}

function SectionCard({
    title,
    description,
    action,
    children,
}: {
    title: string;
    description?: ReactNode;
    action?: ReactNode;
    children: ReactNode;
}) {
    return (
        <section className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
            <div className="flex items-start justify-between gap-4 border-b border-zinc-200 bg-zinc-50 px-5 py-4">
                <div className="min-w-0">
                    <h2 className="text-[15px] font-medium text-zinc-900">{title}</h2>
                    {description && <div className="mt-1 text-[13px] text-zinc-500">{description}</div>}
                </div>
                {action}
            </div>
            <div className="bg-white">{children}</div>
        </section>
    );
}

function SettingsSection({
    tenant,
    application,
    environment,
    section,
    envPath,
}: {
    tenant: TenantRef;
    application: ApplicationDetail;
    environment: EnvironmentSettings;
    section: string;
    envPath: string;
}) {
    switch (section) {
        case 'deployments':
            return (
                <PlaceholderCard
                    title="Deployments"
                    description="Manage how this environment receives new builds."
                    heading="Deploy hook and CI integration arrive in a later wave"
                    body="Until then, use the Deploy button on the environment page to pin an image by digest."
                    icon={<Cloud className="size-5" />}
                />
            );
        case 'network':
            return (
                <PlaceholderCard
                    title="Network"
                    description="Domains, certificates and edge settings."
                    heading="Network settings arrive in a later wave"
                    body="The environment currently uses the platform cloud domain."
                    icon={<Network className="size-5" />}
                />
            );
        case 'preview-environments':
            return (
                <PlaceholderCard
                    title="Preview environments"
                    description="A live environment for every pull request."
                    heading="Preview environments arrive in a later wave"
                    body="They will be created automatically for labelled pull requests."
                    icon={<MonitorSmartphone className="size-5" />}
                />
            );
        case 'application':
            return <ApplicationGeneral application={application} />;
        default:
            return (
                <GeneralSection tenant={tenant} application={application} environment={environment} envPath={envPath} />
            );
    }
}

function GeneralSection({
    tenant,
    application,
    environment,
    envPath,
}: {
    tenant: TenantRef;
    application: ApplicationDetail;
    environment: EnvironmentSettings;
    envPath: string;
}) {
    const form = useForm({
        deploy_trigger: environment.deploy_trigger,
        scale_to_zero: environment.scale_to_zero ?? false,
    });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.put(envPath);
    }

    return (
        <form onSubmit={submit}>
            <SectionCard title="General" description="The environment's name, tier and deploy trigger.">
                <div className="space-y-5 p-5">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Field label="Name" hint="Environment names cannot change. Create a new environment instead.">
                            <Input value={environment.name} readOnly className="bg-zinc-50 text-zinc-500" />
                        </Field>

                        <Field label="Tier">
                            <Input value={environment.tier} readOnly className="bg-zinc-50 text-zinc-500" />
                        </Field>
                    </div>

                    <Field label="Deploy trigger" htmlFor="deploy_trigger" error={form.errors.deploy_trigger}>
                        <Select
                            id="deploy_trigger"
                            value={form.data.deploy_trigger}
                            onChange={(event) => form.setData('deploy_trigger', event.target.value)}
                        >
                            <option value="auto">auto</option>
                            <option value="ci">ci</option>
                            <option value="manual">manual</option>
                        </Select>
                    </Field>

                    {environment.tier === 'staging' && (
                        <div className="rounded-lg border border-zinc-200 px-4 py-3">
                            <Switch
                                label="Scale to zero"
                                description="Let staging sleep when idle."
                                checked={form.data.scale_to_zero}
                                onCheckedChange={(checked) => form.setData('scale_to_zero', checked)}
                            />
                        </div>
                    )}
                </div>

                <div className="flex items-center justify-between gap-3 border-t border-zinc-200 px-5 py-3">
                    <p className="text-xs text-zinc-500">Changes to deploy settings apply on the next deployment.</p>
                    <Button type="submit" disabled={form.processing}>
                        {form.processing ? 'Saving…' : 'Save environment'}
                    </Button>
                </div>
            </SectionCard>

            <p className="mt-4 text-xs text-zinc-500">
                Looking for environment variables? They live on the{' '}
                <Link href={`${envPath}/settings/variables`} className="font-medium text-blue-600 hover:underline">
                    Variables
                </Link>{' '}
                page.
            </p>

            <div className="mt-6 flex items-center gap-2 text-xs text-zinc-400">
                <Settings2 className="size-3.5" />
                {tenant.slug} / {application.slug} / {environment.name}
            </div>
        </form>
    );
}

type SheetState = { mode: 'add' } | { mode: 'set' | 'rotate'; name: string } | null;

function VariablesSection({
    variables,
    secrets,
    canManage,
    settingsPath,
}: {
    variables: EnvVar[];
    secrets: SecretRow[];
    canManage: boolean;
    settingsPath: string;
}) {
    const form = useForm({ env: variables });
    const [sheet, setSheet] = useState<SheetState>(null);
    const errors = form.errors as Record<string, string | undefined>;

    function submit(event: FormEvent) {
        event.preventDefault();
        form.put(settingsPath);
    }

    function updateVariable(index: number, key: keyof EnvVar, value: string) {
        form.setData(
            'env',
            form.data.env.map((variable, position) => (position === index ? { ...variable, [key]: value } : variable)),
        );
    }

    function removeSecret(name: string) {
        if (!window.confirm(`Delete the stored value for ${name}? The app will report it as missing.`)) {
            return;
        }

        router.delete(`${settingsPath}/secrets/${encodeURIComponent(name)}`, { preserveScroll: true });
    }

    return (
        <div className="space-y-6">
            <SectionCard
                title="Environment variables"
                description="Plain overrides for this environment. They are rendered into the app's ConfigMap and applied on the next deployment."
            >
                <form onSubmit={submit}>
                    <div className="divide-y divide-zinc-100">
                        {form.data.env.length === 0 && (
                            <p className="px-5 py-6 text-sm text-zinc-500">No environment-level variables yet.</p>
                        )}

                        {form.data.env.map((variable, index) => (
                            <div key={index} className="flex items-start gap-2 px-5 py-3">
                                <Field className="flex-1" error={errors[`env.${index}.key`]}>
                                    <Input
                                        value={variable.key}
                                        onChange={(event) => updateVariable(index, 'key', event.target.value)}
                                        placeholder="DJANGO_ALLOWED_HOSTS"
                                        className="font-mono"
                                        disabled={!canManage}
                                    />
                                </Field>
                                <Field className="flex-1">
                                    <Input
                                        value={variable.value}
                                        onChange={(event) => updateVariable(index, 'value', event.target.value)}
                                        placeholder="*"
                                        disabled={!canManage}
                                    />
                                </Field>
                                {canManage && (
                                    <Button
                                        type="button"
                                        variant="ghost"
                                        size="sm"
                                        onClick={() =>
                                            form.setData(
                                                'env',
                                                form.data.env.filter((_, position) => position !== index),
                                            )
                                        }
                                    >
                                        Remove
                                    </Button>
                                )}
                            </div>
                        ))}
                    </div>

                    {canManage && (
                        <div className="flex items-center justify-between gap-3 border-t border-zinc-200 px-5 py-3">
                            <Button
                                type="button"
                                variant="secondary"
                                size="sm"
                                onClick={() => form.setData('env', [...form.data.env, { key: '', value: '' }])}
                            >
                                Add variable
                            </Button>
                            <Button type="submit" disabled={form.processing}>
                                {form.processing ? 'Saving…' : 'Save variables'}
                            </Button>
                        </div>
                    )}
                </form>
            </SectionCard>

            <SectionCard
                title="Secrets"
                description={
                    <>
                        Values are write-only and never enter Git. Changing a secret takes effect immediately; it does
                        not wait for the next deployment.
                    </>
                }
                action={
                    canManage ? (
                        <Button type="button" variant="secondary" size="sm" onClick={() => setSheet({ mode: 'add' })}>
                            + Add secret
                        </Button>
                    ) : undefined
                }
            >
                <div className="divide-y divide-zinc-100">
                    {secrets.length === 0 && (
                        <p className="px-5 py-6 text-sm text-zinc-500">
                            This application does not request any secrets.
                        </p>
                    )}

                    {secrets.map((secret) => (
                        <div
                            key={secret.name}
                            className="flex flex-wrap items-center justify-between gap-3 px-5 py-3.5"
                        >
                            <div className="min-w-0">
                                <p className="truncate font-mono text-[13px] text-zinc-900">{secret.name}</p>
                                <div className="mt-1">
                                    {secret.set ? (
                                        <StatusDot
                                            status="Enabled"
                                            label={`Set · updated ${timeAgo(secret.updated_at)}${
                                                secret.updated_by ? ` by ${secret.updated_by}` : ''
                                            }`}
                                        />
                                    ) : (
                                        <StatusDot status="Failed" label="Missing" />
                                    )}
                                </div>
                            </div>

                            {canManage && (
                                <div className="flex shrink-0 items-center gap-2">
                                    <Button
                                        type="button"
                                        variant="secondary"
                                        size="sm"
                                        onClick={() =>
                                            setSheet({
                                                mode: secret.set ? 'rotate' : 'set',
                                                name: secret.name,
                                            })
                                        }
                                    >
                                        {secret.set ? 'Rotate' : 'Set value'}
                                    </Button>
                                    {secret.set && (
                                        <Button
                                            type="button"
                                            variant="ghost"
                                            size="sm"
                                            onClick={() => removeSecret(secret.name)}
                                        >
                                            Delete value
                                        </Button>
                                    )}
                                </div>
                            )}
                        </div>
                    ))}
                </div>
            </SectionCard>

            <SecretSheet open={sheet} onClose={() => setSheet(null)} settingsPath={settingsPath} />
        </div>
    );
}

function SecretSheet({ open, onClose, settingsPath }: { open: SheetState; onClose: () => void; settingsPath: string }) {
    const form = useForm({ name: '', value: '' });

    useEffect(() => {
        if (!open) {
            return;
        }

        form.setData(open.mode === 'add' ? { name: '', value: '' } : { name: open.name, value: '' });
        form.clearErrors();
        // Reset only when a different secret or mode opens the sheet.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [open]);

    if (!open) {
        return null;
    }

    const state = open;
    const adding = state.mode === 'add';
    const rotating = state.mode === 'rotate';

    function submit(event: FormEvent) {
        event.preventDefault();

        if (adding) {
            form.post(`${settingsPath}/secrets`, { preserveScroll: true, onSuccess: onClose });
            return;
        }

        form.put(`${settingsPath}/secrets/${encodeURIComponent(state.name)}`, {
            preserveScroll: true,
            onSuccess: onClose,
        });
    }

    const errors = form.errors as Record<string, string | undefined>;

    return (
        <Sheet
            open
            onClose={onClose}
            title={adding ? 'Add secret' : rotating ? `Rotate ${state.name}` : `Set ${state.name}`}
            description="The value is written to the secret store and never shown again."
            footer={
                <>
                    <Button type="button" variant="secondary" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button type="submit" form="secret-form" disabled={form.processing}>
                        {form.processing ? 'Saving…' : adding ? 'Add secret' : rotating ? 'Rotate' : 'Save value'}
                    </Button>
                </>
            }
        >
            <form id="secret-form" onSubmit={submit} className="space-y-4">
                {adding && (
                    <Field
                        label="Name"
                        htmlFor="secret-name"
                        hint="Uppercase letters, numbers and underscores."
                        error={errors.name}
                    >
                        <Input
                            id="secret-name"
                            value={form.data.name}
                            onChange={(event) => form.setData('name', event.target.value.toUpperCase())}
                            placeholder="STRIPE_API_KEY"
                            className="font-mono"
                            autoComplete="off"
                            spellCheck={false}
                        />
                    </Field>
                )}

                {!adding && <p className="font-mono text-[13px] text-zinc-900">{state.name}</p>}

                <Field label="Value" htmlFor="secret-value" error={errors.value}>
                    <Textarea
                        id="secret-value"
                        value={form.data.value}
                        onChange={(event) => form.setData('value', event.target.value)}
                        placeholder="Paste the new value"
                        className="min-h-32 font-mono [-webkit-text-security:disc]"
                        autoComplete="new-password"
                        spellCheck={false}
                    />
                </Field>
            </form>
        </Sheet>
    );
}

function PlaceholderCard({
    title,
    description,
    heading,
    body,
    icon,
}: {
    title: string;
    description: string;
    heading: string;
    body: string;
    icon: ReactNode;
}) {
    return (
        <SectionCard title={title} description={description}>
            <div className="flex flex-col items-center justify-center px-6 py-16 text-center">
                <div className="flex size-10 items-center justify-center rounded-lg border border-zinc-200 bg-zinc-50 text-zinc-400">
                    {icon}
                </div>
                <p className="mt-4 text-sm font-medium text-zinc-900">{heading}</p>
                <p className="mt-1 max-w-sm text-[13px] text-zinc-500">{body}</p>
            </div>
        </SectionCard>
    );
}

function ApplicationGeneral({ application }: { application: ApplicationDetail }) {
    return (
        <SectionCard title="General" description="The application this environment belongs to.">
            <dl className="divide-y divide-zinc-100">
                <ReadOnlyRow label="Name" value={application.name} />
                <ReadOnlyRow label="Slug" value={application.slug} mono />
                <ReadOnlyRow label="Runtime" value={application.runtime} />
                <ReadOnlyRow
                    label="Repository"
                    value={
                        <span className="inline-flex items-center gap-1.5">
                            <GitBranch className="size-3.5 text-zinc-400" />
                            <span className="truncate font-mono text-[12px]">
                                {application.repository_url ?? 'No repository'}
                            </span>
                        </span>
                    }
                />
            </dl>
            <div className="flex items-center gap-2 border-t border-zinc-100 px-5 py-3 text-xs text-zinc-500">
                <FileCode2 className="size-3.5" />
                Application settings are managed from the application's Settings tab.
                <KeyRound className="ml-auto size-3.5" />
                <span>Secret values never leave the platform.</span>
            </div>
        </SectionCard>
    );
}

function ReadOnlyRow({ label, value, mono }: { label: string; value: ReactNode; mono?: boolean }) {
    return (
        <div className="flex items-center justify-between gap-4 px-5 py-3.5">
            <dt className="text-[13px] text-zinc-500">{label}</dt>
            <dd className={`min-w-0 truncate text-right text-[13px] text-zinc-900 ${mono ? 'font-mono' : ''}`}>
                {value}
            </dd>
        </div>
    );
}

function timeAgo(value: string | null): string {
    if (!value) {
        return 'just now';
    }

    const seconds = Math.max(0, Math.round((Date.now() - new Date(value).getTime()) / 1000));
    if (seconds < 45) {
        return 'just now';
    }

    const minutes = Math.round(seconds / 60);
    if (minutes < 60) {
        return `${minutes} minute${minutes === 1 ? '' : 's'} ago`;
    }

    const hours = Math.round(minutes / 60);
    if (hours < 24) {
        return `${hours} hour${hours === 1 ? '' : 's'} ago`;
    }

    const days = Math.round(hours / 24);
    return `${days} day${days === 1 ? '' : 's'} ago`;
}
