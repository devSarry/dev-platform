import { Link } from '@inertiajs/react';

import { Avatar, EnvSquare } from '../../components/ui/Avatar';
import { Badge } from '../../components/ui/Badge';
import { StatusDot } from '../../components/ui/StatusDot';
import AppLayout from '../../layouts/AppLayout';
import type { EnvironmentSummary } from '../../types';

interface Application {
    slug: string;
    name: string;
    runtime: string;
    repository_url: string | null;
}

interface Props {
    tenant: { slug: string; name: string };
    application: Application;
    environments: EnvironmentSummary[];
    can: { manage: boolean; editSettings: boolean };
}

export default function Show({ tenant, application, environments, can }: Props) {
    const base = `/tenants/${tenant.slug}/apps/${application.slug}`;

    return (
        <AppLayout title={application.name}>
            <div className="mb-8 flex flex-wrap items-start justify-between gap-4">
                <div className="flex items-center gap-3">
                    <Avatar letter={application.name} tone="blue" />
                    <div>
                        <div className="flex items-center gap-2">
                            <h1 className="text-xl font-semibold tracking-[-0.01em] text-zinc-900">
                                {application.name}
                            </h1>
                            <Badge tone="neutral">{application.runtime}</Badge>
                        </div>
                        <p className="font-mono text-xs text-zinc-500">{application.slug}</p>
                    </div>
                </div>

                {can.manage && (
                    <Link
                        href={`${base}/envs/create`}
                        className="inline-flex h-9 items-center rounded-md bg-blue-600 px-3.5 text-[13px] font-medium text-white shadow-sm hover:bg-blue-700"
                    >
                        + New environment
                    </Link>
                )}
            </div>

            {environments.length === 0 ? (
                <div className="rounded-xl border border-zinc-200 bg-white px-5 py-10 text-center">
                    <p className="text-sm text-zinc-500">
                        {can.manage
                            ? 'Create a dev environment to render the first manifests.'
                            : 'An owner can create the first environment.'}
                    </p>
                </div>
            ) : (
                <div className="grid gap-3">
                    {environments.map((environment) => (
                        <Link
                            key={environment.name}
                            href={`${base}/envs/${environment.name}`}
                            className="flex items-center justify-between gap-4 rounded-xl border border-zinc-200 bg-white px-5 py-4 shadow-sm transition-colors hover:border-zinc-300"
                        >
                            <div className="flex min-w-0 items-center gap-3">
                                <EnvSquare tier={environment.tier} />
                                <div className="min-w-0">
                                    <p className="flex items-center gap-2 text-sm font-medium text-zinc-900">
                                        {environment.name}
                                        <Badge tone="neutral">{environment.tier}</Badge>
                                    </p>
                                    <p className="truncate font-mono text-xs text-zinc-500">{environment.namespace}</p>
                                </div>
                            </div>

                            <div className="flex shrink-0 items-center gap-5">
                                <StatusDot status={environment.status} />
                                <span className="hidden text-xs text-zinc-500 sm:inline">
                                    {environment.deploy_trigger}
                                </span>
                                {environment.url ? (
                                    <span className="hidden max-w-56 truncate text-xs text-blue-600 md:inline">
                                        {environment.url}
                                    </span>
                                ) : (
                                    <span className="hidden text-xs text-zinc-400 md:inline">Pending</span>
                                )}
                            </div>
                        </Link>
                    ))}
                </div>
            )}
        </AppLayout>
    );
}
