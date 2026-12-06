import { Link, router, usePage } from '@inertiajs/react';
import {
    Boxes,
    ChevronDown,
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
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';

import { ClusterSettingsSheet } from '../../components/ClusterSettingsSheet';
import { DeploymentList } from '../../components/DeploymentList';
import { DeployDialog } from '../../components/DeployDialog';
import { ResourceSheet } from '../../components/ResourceSheet';
import {
    AddResourceCard,
    AddResourcePicker,
    RESOURCE_KINDS,
    ResourceIcon,
    ResourceStatus,
    resourceDetailRows,
    resourceMeta,
} from '../../components/resources';
import { Avatar, EnvSquare } from '../../components/ui/Avatar';
import { Badge } from '../../components/ui/Badge';
import { Button } from '../../components/ui/Button';
import { Dropdown, DropdownAction, DropdownLink } from '../../components/ui/Dropdown';
import { StatusDot } from '../../components/ui/StatusDot';
import AppLayout from '../../layouts/AppLayout';
import type {
    ApplicationDetail,
    ClusterProcess,
    ClusterSettings,
    Deployment,
    EnvironmentDetail,
    EnvironmentResource,
    SecretStatus,
    Settings,
    SharedProps,
    TenantRef,
} from '../../types';

interface Props {
    tenant: TenantRef;
    application: ApplicationDetail;
    settings: Settings;
    environment: EnvironmentDetail;
    deployments: Deployment[];
    settings_changed: boolean;
    secret_statuses: SecretStatus[];
    resources: EnvironmentResource[];
    image_placeholder: string;
    cluster: ClusterSettings;
    can: { manage: boolean; deploy: boolean; rotate_resources: boolean; manage_cluster: boolean };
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

export default function Show({
    tenant,
    application,
    environment,
    deployments,
    settings_changed,
    secret_statuses,
    resources,
    image_placeholder,
    cluster,
    can,
}: Props) {
    const { platform } = usePage<SharedProps>().props;
    const [deploying, setDeploying] = useState(false);
    const [openResource, setOpenResource] = useState<number | null>(null);
    const [openProcess, setOpenProcess] = useState<string | null>(null);
    const base = `/tenants/${tenant.slug}/apps/${application.slug}`;
    const envPath = `${base}/envs/${environment.name}`;
    const polling =
        environment.status === 'pending' ||
        environment.status === 'provisioning' ||
        deployments.some((deployment) => ['pending', 'committing', 'syncing'].includes(deployment.status));
    const resourcePolling = resources.some((resource) => ['provisioning', 'detaching'].includes(resource.status));
    const attached = new Set(resources.map((resource) => resource.kind));
    const available = RESOURCE_KINDS.map((meta) => meta.kind).filter((kind) => !attached.has(kind));
    const selectedResource = resources.find((resource) => resource.id === openResource) ?? null;
    const selectedProcess = cluster.processes.find((process) => process.name === openProcess) ?? null;

    useEffect(() => {
        if (!polling) {
            return;
        }

        const timer = window.setInterval(() => {
            router.post(
                `${envPath}/status`,
                {},
                {
                    preserveScroll: true,
                    preserveState: true,
                    onSuccess: () => router.reload({ only: ['environment', 'deployments', 'resources'] }),
                },
            );
        }, 4000);

        return () => window.clearInterval(timer);
    }, [polling, envPath]);

    useEffect(() => {
        if (!resourcePolling) {
            return;
        }

        const timer = window.setInterval(() => {
            router.reload({ only: ['environment', 'deployments', 'resources'] });
        }, 4000);

        return () => window.clearInterval(timer);
    }, [resourcePolling]);

    function addResource(kind: string) {
        router.post(`${envPath}/resources`, { kind }, { preserveScroll: true, preserveState: true });
    }
    const web = cluster.processes.find((process) => process.type === 'web') ?? cluster.processes[0];
    const others = cluster.processes.filter((process) => process !== web);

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
                        <h1 className="flex items-center gap-2.5 text-xl font-medium tracking-[-0.01em]">
                            <span>
                                <span className="text-zinc-900">{application.name}</span>
                                <span className="text-zinc-400"> · </span>
                                <span className="text-zinc-500">{environment.name}</span>
                            </span>
                            <Badge tone={statusTone(environment.status)} dot>
                                {statusLabel(environment.status)}
                            </Badge>
                        </h1>
                    </div>

                    <div className="flex items-center gap-2">
                        <Button type="button" disabled={!can.deploy} onClick={() => setDeploying(true)}>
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
                    {environment.status_message && (
                        <span className="inline-flex items-center gap-1.5">
                            <StatusDot status={environment.status} label={environment.status_message} />
                        </span>
                    )}
                </div>

                {settings_changed && (
                    <div className="mt-4 rounded-lg border border-amber-200 bg-amber-50 px-4 py-2.5 text-[13px] text-amber-700">
                        Settings changed since this deployment. Deploy again to apply them.
                    </div>
                )}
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
                                    <span className="flex min-w-0 items-center justify-end gap-1.5">
                                        <StatusDot status={environment.status === 'ready' ? 'Ready' : 'Pending'} />
                                        <a
                                            href={environment.url}
                                            target="_blank"
                                            rel="noreferrer"
                                            className="truncate text-[13px] text-blue-600 hover:underline"
                                        >
                                            {environment.url}
                                        </a>
                                    </span>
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
                            <ResourceCard
                                icon={<Server className="size-4" />}
                                title="App cluster"
                                onClick={() => setOpenProcess(web.name)}
                            >
                                <CardRow icon={<Boxes className="size-3.5" />} label="Compute">
                                    {web.compute_label}
                                </CardRow>
                                <CardRow icon={<Scale className="size-3.5" />} label="Autoscaling">
                                    {autoscalingLabel(web)}
                                </CardRow>
                                <CardRow icon={<Zap className="size-3.5" />} label="Scale to zero">
                                    <StatusDot
                                        status={web.scale_to_zero ? 'Enabled' : 'Disabled'}
                                        label={scaleToZeroLabel(web)}
                                    />
                                </CardRow>
                                {environment.latest_revision && (
                                    <CardRow icon={<Boxes className="size-3.5" />} label="Revision">
                                        <span className="font-mono text-[11px]">{environment.latest_revision}</span>
                                    </CardRow>
                                )}
                            </ResourceCard>
                        )}

                        {others.map((process) => (
                            <ResourceCard
                                key={process.name}
                                icon={<Boxes className="size-4" />}
                                title={process.name}
                                qualifier={process.type}
                                onClick={() => setOpenProcess(process.name)}
                            >
                                {process.type !== 'worker' && (
                                    <CardRow icon={<Zap className="size-3.5" />} label="Trigger">
                                        {triggerSummary(process)}
                                    </CardRow>
                                )}
                                <CardRow icon={<Boxes className="size-3.5" />} label="Compute">
                                    {process.compute_label}
                                </CardRow>
                                <CardRow icon={<Scale className="size-3.5" />} label="Autoscaling">
                                    {autoscalingLabel(process)}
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
                        {resources.map((resource) => {
                            const meta = resourceMeta(resource.kind);

                            return (
                                <ResourceCard
                                    key={resource.id}
                                    icon={<ResourceIcon kind={resource.kind} className="size-4" />}
                                    title={meta.title}
                                    qualifier={resource.kind === 'database' ? environment.name : undefined}
                                    onClick={() => setOpenResource(resource.id)}
                                >
                                    {resourceDetailRows(resource).map((row) => (
                                        <CardRow
                                            key={row.label}
                                            icon={<ResourceIcon kind={resource.kind} className="size-3.5" />}
                                            label={row.label}
                                        >
                                            <span className="truncate font-mono text-[11px]">{row.value}</span>
                                        </CardRow>
                                    ))}
                                    <CardRow icon={<Zap className="size-3.5" />} label="Status">
                                        <ResourceStatus resource={resource} />
                                    </CardRow>
                                </ResourceCard>
                            );
                        })}

                        {can.manage && <AddResourceCard available={available} onAdd={addResource} />}

                        <ResourceCard icon={<KeyRound className="size-4" />} title="Secrets">
                            <CardRow icon={<KeyRound className="size-3.5" />} label="Source">
                                <span className="truncate font-mono text-[11px]">{platform.secretStore}</span>
                            </CardRow>
                            {secret_statuses.length === 0 ? (
                                <CardRow icon={<KeyRound className="size-3.5" />} label="Names">
                                    <span className="text-[13px] text-zinc-400">None</span>
                                </CardRow>
                            ) : (
                                secret_statuses.map((secret) => (
                                    <CardRow key={secret.name} icon={<KeyRound className="size-3.5" />} label="Secret">
                                        <span className="flex min-w-0 items-center justify-end gap-2">
                                            <span className="truncate font-mono text-[11px]">{secret.name}</span>
                                            <StatusDot
                                                status={secret.set ? 'Enabled' : 'Failed'}
                                                label={secret.set ? 'Set' : 'Missing'}
                                            />
                                        </span>
                                    </CardRow>
                                ))
                            )}
                        </ResourceCard>
                    </GroupPanel>
                </div>

                <div className="mt-8 flex justify-center">
                    <div className="flex items-center gap-1 rounded-lg border border-zinc-200 bg-white px-2 py-1.5 shadow-sm">
                        <span className="flex size-7 items-center justify-center rounded-md text-zinc-500 hover:bg-zinc-100">
                            <Network className="size-4" />
                        </span>
                        <span className="flex size-7 items-center justify-center rounded-md text-zinc-500 hover:bg-zinc-100">
                            <Boxes className="size-4" />
                        </span>
                        {can.manage ? (
                            <AddResourcePicker
                                available={available}
                                onAdd={addResource}
                                align="right"
                                trigger={
                                    <span className="flex h-7 items-center gap-0.5 rounded-md px-1.5 text-zinc-500 hover:bg-zinc-100">
                                        <Database className="size-4" />
                                        <ChevronDown className="size-3" />
                                    </span>
                                }
                            />
                        ) : (
                            <span className="flex size-7 items-center justify-center rounded-md text-zinc-500">
                                <Database className="size-4" />
                            </span>
                        )}
                    </div>
                </div>
            </div>

            <section className="mt-10">
                <h2 className="text-[15px] font-medium text-zinc-900">Latest deployments</h2>
                <div className="mt-3 overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                    <DeploymentList deployments={deployments} />
                </div>
                {deployments.length > 0 && (
                    <div className="mt-3 text-right">
                        <Link
                            href={`${envPath}/deployments`}
                            className="text-[13px] font-medium text-zinc-500 hover:text-zinc-900"
                        >
                            View all deployments →
                        </Link>
                    </div>
                )}
            </section>

            <DeployDialog
                open={deploying}
                action={`${envPath}/deployments`}
                placeholder={image_placeholder}
                onClose={() => setDeploying(false)}
            />

            <ResourceSheet
                resource={selectedResource}
                environmentName={environment.name}
                envPath={envPath}
                canRotate={can.rotate_resources}
                canDetach={can.manage}
                onClose={() => setOpenResource(null)}
            />

            <ClusterSettingsSheet
                process={selectedProcess}
                cluster={cluster}
                tier={environment.tier}
                envPath={envPath}
                settingsHref={`${base}/settings/edit`}
                onClose={() => setOpenProcess(null)}
            />

            <div className="mt-8">
                <Link href={base} className="text-[13px] font-medium text-zinc-500 hover:text-zinc-900">
                    ← Back to environments
                </Link>
            </div>
        </AppLayout>
    );
}

function statusLabel(status: string): string {
    switch (status) {
        case 'ready':
            return 'Ready';
        case 'failed':
            return 'Failed';
        case 'provisioning':
            return 'Provisioning';
        default:
            return 'Pending';
    }
}

function statusTone(status: string): 'positive' | 'warning' | 'danger' | 'neutral' {
    switch (status) {
        case 'ready':
            return 'positive';
        case 'failed':
            return 'danger';
        case 'provisioning':
            return 'warning';
        default:
            return 'neutral';
    }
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
    onClick,
    children,
}: {
    icon: ReactNode;
    title: string;
    qualifier?: string;
    onClick?: () => void;
    children: ReactNode;
}) {
    const content = (
        <>
            <div className="flex items-center gap-2 border-b border-zinc-200 px-3 py-2.5">
                <span className="text-zinc-500">{icon}</span>
                <span className="text-[13px] font-medium text-zinc-900">{title}</span>
                {qualifier && <span className="text-[13px] text-zinc-500">{qualifier}</span>}
            </div>
            <div className="divide-y divide-zinc-100">{children}</div>
        </>
    );

    if (onClick) {
        return (
            <div
                role="button"
                tabIndex={0}
                onClick={onClick}
                onKeyDown={(event) => {
                    if (event.key === 'Enter' || event.key === ' ') {
                        event.preventDefault();
                        onClick();
                    }
                }}
                className="block w-full cursor-pointer overflow-hidden rounded-lg border border-zinc-200 bg-white text-left shadow-sm transition-colors hover:border-zinc-300"
            >
                {content}
            </div>
        );
    }

    return <div className="overflow-hidden rounded-lg border border-zinc-200 bg-white shadow-sm">{content}</div>;
}

function CardRow({ icon, label, children }: { icon: ReactNode; label: string; children: ReactNode }) {
    return (
        <div className="flex items-center justify-between gap-3 px-3 py-2">
            <span className="flex shrink-0 items-center gap-1.5 text-[13px] whitespace-nowrap text-zinc-500">
                <span className="shrink-0 text-zinc-400">{icon}</span>
                {label}
            </span>
            <span className="min-w-0 truncate text-right text-[13px] text-zinc-900">{children}</span>
        </div>
    );
}

function autoscalingLabel(process: ClusterProcess): string {
    if (process.max > 0 && process.min === process.max) {
        return 'Disabled';
    }

    return `${process.min}–${process.max}`;
}

function scaleToZeroLabel(process: ClusterProcess): string {
    if (!process.scale_to_zero) {
        return 'Disabled';
    }

    return process.sleep_after_minutes > 0 ? `Enabled · sleeps after ${process.sleep_after_minutes}m` : 'Enabled';
}

function triggerSummary(process: ClusterProcess): string {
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
