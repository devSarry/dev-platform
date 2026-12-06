import { Link, router, usePage } from '@inertiajs/react';
import {
    Boxes,
    CloudUpload,
    Database,
    GitBranch,
    Globe,
    KeyRound,
    MoreHorizontal,
    Network,
    Scale,
    Server,
    Zap,
} from 'lucide-react';
import type { ReactNode } from 'react';

import { Avatar, EnvSquare } from '../../components/ui/Avatar';
import { Button } from '../../components/ui/Button';
import { Dropdown, DropdownAction, DropdownLink } from '../../components/ui/Dropdown';
import { StatusDot } from '../../components/ui/StatusDot';
import AppLayout from '../../layouts/AppLayout';
import type { ApplicationDetail, EnvironmentDetail, Process, Settings, SharedProps, TenantRef } from '../../types';

interface Props {
    tenant: TenantRef;
    application: ApplicationDetail;
    settings: Settings;
    environment: EnvironmentDetail;
    can: { manage: boolean };
}

const runtimeLabels: Record<string, string> = {
    dotnet: '.NET',
    python: 'Python',
    node: 'Node.js',
    go: 'Go',
    other: 'Other',
};

const triggerLabels: Record<string, string> = {
    auto: 'Auto on push',
    ci: 'CI-gated',
    manual: 'Manual',
};

export default function Show({ tenant, application, settings, environment, can }: Props) {
    const { platform } = usePage<SharedProps>().props;
    const base = `/tenants/${tenant.slug}/apps/${application.slug}`;
    const envPath = `${base}/envs/${environment.name}`;
    const web = settings.processes.find((process) => process.type === 'web') ?? settings.processes[0];
    const others = settings.processes.filter((process) => process !== web);
    const scaleToZero = environment.scale_to_zero ?? (environment.tier !== 'prod' && environment.tier !== 'staging');

    function remove() {
        if (!window.confirm(`Delete the ${environment.name} environment? This cannot be undone.`)) {
            return;
        }

        router.delete(envPath, { preserveScroll: true });
    }

    return (
        <AppLayout title={`${application.name} · ${environment.name}`}>
            <div className="mb-8">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div className="flex items-center gap-3">
                        <Avatar letter={application.name} tone="violet" />
                        <h1 className="text-xl font-medium tracking-[-0.01em]">
                            <span className="text-zinc-900">{application.name}</span>
                            <span className="text-zinc-400"> · </span>
                            <span className="text-zinc-500">{environment.name}</span>
                        </h1>
                    </div>

                    <div className="flex items-center gap-2">
                        <Button
                            type="button"
                            disabled
                            title="Deployments arrive in a later phase"
                            className="cursor-not-allowed"
                        >
                            <CloudUpload className="size-4" />
                            Deploy
                        </Button>

                        {can.manage && (
                            <Dropdown
                                align="right"
                                label={
                                    <span className="flex size-9 items-center justify-center rounded-md border border-zinc-200 bg-white text-zinc-500 hover:bg-zinc-50">
                                        <MoreHorizontal className="size-4" />
                                    </span>
                                }
                            >
                                <DropdownLink href={`${envPath}/settings`}>Edit environment</DropdownLink>
                                <DropdownAction onClick={remove}>
                                    <span className="text-red-600">Delete environment</span>
                                </DropdownAction>
                            </Dropdown>
                        )}
                    </div>
                </div>

                <div className="mt-3 flex flex-wrap items-center gap-5 text-[13px] text-zinc-500">
                    <span className="inline-flex items-center gap-1.5">
                        <Boxes className="size-4" />
                        {runtimeLabels[application.runtime] ?? application.runtime}
                    </span>
                    <span className="inline-flex min-w-0 items-center gap-1.5">
                        <GitBranch className="size-4 shrink-0" />
                        <span className="truncate">{application.repository_url ?? 'No repository'}</span>
                    </span>
                </div>
            </div>

            <div
                className="rounded-xl border border-zinc-200 p-8"
                style={{
                    backgroundColor: '#fafafa',
                    backgroundImage: 'radial-gradient(#d4d4d8 1px, transparent 1px)',
                    backgroundSize: '16px 16px',
                    backgroundPosition: '0 0',
                }}
            >
                <div className="grid gap-4 lg:grid-cols-3">
                    <GroupPanel label="Network" icon={<Network className="size-3.5" />}>
                        <ResourceCard icon={<Globe className="size-4" />} title="Gateway">
                            <CardRow icon={<Network className="size-3.5" />} label="Route">
                                <StatusDot status={environment.status === 'ready' ? 'Enabled' : 'Pending'} />
                            </CardRow>
                            <CardRow icon={<KeyRound className="size-3.5" />} label="TLS">
                                <StatusDot status="Pending" />
                            </CardRow>
                            <CardRow icon={<Zap className="size-3.5" />} label="Scale-from-zero activator">
                                <StatusDot status="Enabled" />
                            </CardRow>
                        </ResourceCard>

                        <ResourceCard icon={<Globe className="size-4" />} title="Domains">
                            <CardRow icon={<Globe className="size-3.5" />} label="Cloud domain">
                                {environment.url ? (
                                    <a
                                        href={environment.url}
                                        className="truncate text-[13px] text-blue-600 hover:underline"
                                    >
                                        {environment.url}
                                    </a>
                                ) : (
                                    <StatusDot status="Pending" />
                                )}
                            </CardRow>
                            <CardRow icon={<Globe className="size-3.5" />} label="Custom domains">
                                <span className="text-[13px] text-zinc-400">+ Add domain</span>
                            </CardRow>
                        </ResourceCard>
                    </GroupPanel>

                    <GroupPanel label={`Cluster · ${environment.cluster}`} icon={<Server className="size-3.5" />}>
                        {web && (
                            <ResourceCard icon={<Server className="size-4" />} title="App cluster">
                                <CardRow icon={<Boxes className="size-3.5" />} label="Compute">
                                    {web.cpu || web.memory ? `${web.cpu || '—'} · ${web.memory || '—'}` : '—'}
                                </CardRow>
                                <CardRow icon={<Scale className="size-3.5" />} label="Autoscaling">
                                    {web.maxScale > 0 ? `${web.minScale}–${web.maxScale}` : 'Disabled'}
                                </CardRow>
                                <CardRow icon={<Zap className="size-3.5" />} label="Scale to zero">
                                    <StatusDot status={scaleToZero ? 'Enabled' : 'Disabled'} />
                                </CardRow>
                            </ResourceCard>
                        )}

                        {others.map((process) => (
                            <ResourceCard
                                key={process.name}
                                icon={<Boxes className="size-4" />}
                                title={process.name}
                                qualifier={process.type}
                            >
                                <CardRow icon={<Zap className="size-3.5" />} label="Trigger">
                                    {triggerSummary(process)}
                                </CardRow>
                                <CardRow icon={<Scale className="size-3.5" />} label="Autoscaling">
                                    {process.maxScale > 0 ? `${process.minScale}–${process.maxScale}` : 'Disabled'}
                                </CardRow>
                            </ResourceCard>
                        ))}

                        <ResourceCard icon={<Server className="size-4" />} title="Namespace">
                            <CardRow icon={<Server className="size-3.5" />} label="Namespace">
                                <span className="truncate font-mono text-[11px]">{environment.namespace}</span>
                            </CardRow>
                            <CardRow icon={<Boxes className="size-3.5" />} label="Tier">
                                <span className="inline-flex items-center gap-1.5">
                                    <EnvSquare tier={environment.tier} />
                                    {environment.tier}
                                </span>
                            </CardRow>
                            <CardRow icon={<CloudUpload className="size-3.5" />} label="Deploy trigger">
                                {triggerLabels[environment.deploy_trigger] ?? environment.deploy_trigger}
                            </CardRow>
                        </ResourceCard>
                    </GroupPanel>

                    <GroupPanel label="Resources" icon={<Database className="size-3.5" />}>
                        {settings.database === 'postgres' && (
                            <ResourceCard
                                icon={<Database className="size-4" />}
                                title="Database"
                                qualifier={environment.tier}
                            >
                                <CardRow icon={<Database className="size-3.5" />} label="Type">
                                    Postgres 17
                                </CardRow>
                                <CardRow icon={<Server className="size-3.5" />} label="Database">
                                    <span className="truncate font-mono text-[11px]">
                                        {tenant.slug}_{application.slug}_{environment.name}
                                    </span>
                                </CardRow>
                                <CardRow icon={<Database className="size-3.5" />} label="Status">
                                    <StatusDot status="Pending" />
                                </CardRow>
                            </ResourceCard>
                        )}

                        <ResourceCard icon={<KeyRound className="size-4" />} title="Secrets">
                            <CardRow icon={<KeyRound className="size-3.5" />} label="Source">
                                <span className="truncate font-mono text-[11px]">{platform.secretStore}</span>
                            </CardRow>
                            {settings.secrets.length === 0 ? (
                                <CardRow icon={<KeyRound className="size-3.5" />} label="Names">
                                    <span className="text-[13px] text-zinc-400">None</span>
                                </CardRow>
                            ) : (
                                settings.secrets.map((secret) => (
                                    <CardRow key={secret} icon={<KeyRound className="size-3.5" />} label="Secret">
                                        <span className="truncate font-mono text-[11px]">{secret}</span>
                                    </CardRow>
                                ))
                            )}
                        </ResourceCard>
                    </GroupPanel>
                </div>

                <div className="mt-8 flex justify-center">
                    <div className="flex items-center gap-1 rounded-lg border border-zinc-200 bg-white px-2 py-1.5 shadow-sm">
                        {[Network, Boxes, Database].map((Icon, index) => (
                            <span
                                key={index}
                                className="flex size-7 items-center justify-center rounded-md text-zinc-500 hover:bg-zinc-100"
                            >
                                <Icon className="size-4" />
                            </span>
                        ))}
                    </div>
                </div>
            </div>

            <section className="mt-10">
                <h2 className="text-[15px] font-medium text-zinc-900">Latest deployments</h2>
                <div className="mt-3 overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                    <div className="flex items-center gap-3 px-5 py-4 text-[13px] text-zinc-500">
                        <span className="size-2 rounded-full bg-zinc-300" />
                        No deployments yet
                    </div>
                </div>
            </section>

            <div className="mt-8">
                <Link href={base} className="text-[13px] font-medium text-zinc-500 hover:text-zinc-900">
                    ← Back to environments
                </Link>
            </div>
        </AppLayout>
    );
}

function GroupPanel({ label, icon, children }: { label: string; icon: ReactNode; children: ReactNode }) {
    return (
        <div className="rounded-xl border border-zinc-200/70 bg-zinc-100/70 p-3">
            <div className="mb-3 flex items-center gap-1.5 px-1 text-[11px] font-medium tracking-wide text-zinc-500">
                {icon}
                {label}
            </div>
            <div className="space-y-3">{children}</div>
        </div>
    );
}

function ResourceCard({
    icon,
    title,
    qualifier,
    children,
}: {
    icon: ReactNode;
    title: string;
    qualifier?: string;
    children: ReactNode;
}) {
    return (
        <div className="overflow-hidden rounded-lg border border-zinc-200 bg-white shadow-sm">
            <div className="flex items-center gap-2 border-b border-zinc-200 px-3 py-2.5">
                <span className="text-zinc-500">{icon}</span>
                <span className="text-[13px] font-medium text-zinc-900">{title}</span>
                {qualifier && <span className="text-[13px] text-zinc-500">{qualifier}</span>}
            </div>
            <div className="divide-y divide-zinc-100">{children}</div>
        </div>
    );
}

function CardRow({ icon, label, children }: { icon: ReactNode; label: string; children: ReactNode }) {
    return (
        <div className="flex items-center justify-between gap-3 px-3 py-2">
            <span className="flex min-w-0 items-center gap-1.5 text-[13px] text-zinc-500">
                <span className="shrink-0 text-zinc-400">{icon}</span>
                {label}
            </span>
            <span className="min-w-0 truncate text-right text-[13px] text-zinc-900">{children}</span>
        </div>
    );
}

function triggerSummary(process: Process): string {
    switch (process.trigger_kind) {
        case 'cron':
            return process.trigger_value || 'Cron';
        case 'event':
            return process.trigger_value || 'Event';
        case 'pubsub':
            return process.trigger_value || 'Pub/Sub';
        case 'preDeploy':
            return 'Pre-deploy';
        default:
            return 'None';
    }
}
