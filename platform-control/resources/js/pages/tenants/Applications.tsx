import { Link } from '@inertiajs/react';

import { Avatar, EnvSquare } from '../../components/ui/Avatar';
import { Badge } from '../../components/ui/Badge';
import AppLayout from '../../layouts/AppLayout';

interface Tenant {
    slug: string;
    name: string;
    description: string | null;
}

interface EnvironmentChip {
    name: string;
    tier: string;
}

interface Application {
    slug: string;
    name: string;
    runtime: string;
    environments: number;
    environment_list: EnvironmentChip[];
}

interface Props {
    tenant: Tenant;
    roles: string[];
    applications: Application[];
    can: { manageApplications: boolean };
}

export default function Applications({ tenant, roles, applications, can }: Props) {
    return (
        <AppLayout title={tenant.name}>
            <div className="mb-8 flex flex-wrap items-start justify-between gap-4">
                <div>
                    <h1 className="text-xl font-semibold tracking-[-0.01em] text-zinc-900">Applications</h1>
                    <p className="mt-1 text-[13px] text-zinc-500">
                        Applications owned by {tenant.name}
                        {tenant.description ? ` — ${tenant.description}` : ''}.
                    </p>
                    <div className="mt-2 flex flex-wrap gap-1.5">
                        {roles.map((role) => (
                            <Badge key={role} tone="neutral">
                                {role}
                            </Badge>
                        ))}
                    </div>
                </div>

                {can.manageApplications && (
                    <Link
                        href={`/tenants/${tenant.slug}/apps/create`}
                        className="inline-flex h-9 items-center rounded-md bg-blue-600 px-3.5 text-[13px] font-medium text-white shadow-sm hover:bg-blue-700"
                    >
                        + New application
                    </Link>
                )}
            </div>

            {applications.length === 0 ? (
                <div className="rounded-xl border border-zinc-200 bg-white px-5 py-10 text-center">
                    <p className="text-sm text-zinc-500">
                        {can.manageApplications
                            ? 'Create the first application to start deploying environments.'
                            : 'An owner can create the first application.'}
                    </p>
                </div>
            ) : (
                <div className="grid gap-4 md:grid-cols-2">
                    {applications.map((application) => (
                        <Link
                            key={application.slug}
                            href={`/tenants/${tenant.slug}/apps/${application.slug}`}
                            className="rounded-xl border border-zinc-200 bg-white p-5 shadow-sm transition-colors hover:border-zinc-300"
                        >
                            <div className="flex items-start justify-between gap-4">
                                <div className="flex min-w-0 items-center gap-3">
                                    <Avatar letter={application.name} tone="blue" />
                                    <div className="min-w-0">
                                        <p className="truncate text-sm font-medium text-zinc-900">{application.name}</p>
                                        <p className="font-mono text-xs text-zinc-500">{application.slug}</p>
                                    </div>
                                </div>
                                <Badge tone="neutral">{application.runtime}</Badge>
                            </div>

                            <div className="mt-4 flex flex-wrap items-center gap-2">
                                {application.environment_list.length === 0 ? (
                                    <span className="text-xs text-zinc-400">No environments</span>
                                ) : (
                                    application.environment_list.map((environment) => (
                                        <span
                                            key={environment.name}
                                            className="inline-flex items-center gap-1.5 rounded-md border border-zinc-200 bg-zinc-50 px-2 py-0.5 text-[11px] font-medium text-zinc-600"
                                        >
                                            <EnvSquare tier={environment.tier} />
                                            {environment.name}
                                        </span>
                                    ))
                                )}
                            </div>
                        </Link>
                    ))}
                </div>
            )}
        </AppLayout>
    );
}
