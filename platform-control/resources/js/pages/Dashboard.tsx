import { Link, usePage } from '@inertiajs/react';

import { Avatar } from '../components/ui/Avatar';
import { Badge } from '../components/ui/Badge';
import AppLayout from '../layouts/AppLayout';
import type { SharedProps } from '../types';

interface TenantSummary {
    slug: string;
    name: string;
    roles: string[];
    applications: number;
}

export default function Dashboard({ tenants }: { tenants: TenantSummary[] }) {
    const { auth } = usePage<SharedProps>().props;

    return (
        <AppLayout title="Dashboard">
            <div className="mb-8 flex flex-wrap items-start justify-between gap-4">
                <div>
                    <h1 className="text-xl font-semibold tracking-[-0.01em] text-zinc-900">Tenants</h1>
                    <p className="mt-1 text-[13px] text-zinc-500">Here are the tenants you have access to.</p>
                </div>

                {auth.can?.createTenant && (
                    <Link
                        href="/tenants/create"
                        className="inline-flex h-9 items-center rounded-md border border-zinc-300 bg-white px-3.5 text-[13px] font-medium text-zinc-900 shadow-sm hover:bg-zinc-50"
                    >
                        + New tenant
                    </Link>
                )}
            </div>

            {tenants.length === 0 ? (
                <div className="rounded-xl border border-zinc-200 bg-white px-5 py-8 text-center text-sm text-zinc-500">
                    You are not a member of any tenant. Ask your admin for access.
                </div>
            ) : (
                <div className="grid gap-4 sm:grid-cols-2">
                    {tenants.map((tenant) => (
                        <Link
                            key={tenant.slug}
                            href={`/tenants/${tenant.slug}`}
                            className="group rounded-xl border border-zinc-200 bg-white p-5 shadow-sm transition-colors hover:border-zinc-300"
                        >
                            <div className="flex items-start justify-between gap-4">
                                <div className="flex min-w-0 items-center gap-3">
                                    <Avatar letter={tenant.name} tone="violet" />
                                    <div className="min-w-0">
                                        <p className="truncate text-sm font-medium text-zinc-900">{tenant.name}</p>
                                        <p className="font-mono text-xs text-zinc-500">{tenant.slug}</p>
                                    </div>
                                </div>
                                <span className="shrink-0 text-xs text-zinc-500">
                                    {tenant.applications} {tenant.applications === 1 ? 'app' : 'apps'}
                                </span>
                            </div>

                            <div className="mt-4 flex flex-wrap gap-1.5">
                                {tenant.roles.map((role) => (
                                    <Badge key={role} tone="neutral">
                                        {role}
                                    </Badge>
                                ))}
                            </div>
                        </Link>
                    ))}
                </div>
            )}
        </AppLayout>
    );
}
