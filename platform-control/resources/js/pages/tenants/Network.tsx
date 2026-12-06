import { Link } from '@inertiajs/react';
import { Globe } from 'lucide-react';

import { Avatar, EnvSquare } from '../../components/ui/Avatar';
import { StatusDot } from '../../components/ui/StatusDot';
import AppLayout from '../../layouts/AppLayout';

interface NetworkEnvironment {
    application_slug: string;
    application_name: string;
    name: string;
    tier: string;
    status: string;
    url: string | null;
    namespace: string;
}

interface Props {
    tenant: { slug: string; name: string };
    environments: NetworkEnvironment[];
}

export default function Network({ tenant, environments }: Props) {
    return (
        <AppLayout title="Network">
            <div className="mb-8">
                <h1 className="text-xl font-semibold tracking-[-0.01em] text-zinc-900">Network</h1>
                <p className="mt-1 text-[13px] text-zinc-500">
                    Cloud domains for {tenant.name}'s environments. Custom domains arrive in a later phase.
                </p>
            </div>

            <div className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                {environments.length === 0 ? (
                    <div className="bg-dots m-5 flex flex-col items-center justify-center rounded-lg px-6 py-14 text-center">
                        <Globe className="size-5 text-zinc-400" />
                        <p className="mt-3 text-[13px] font-medium text-zinc-900">No environments yet</p>
                        <p className="mt-1 max-w-md text-[12px] text-zinc-500">
                            Create an application and add an environment to get a cloud domain.
                        </p>
                    </div>
                ) : (
                    <ul className="divide-y divide-zinc-100">
                        {environments.map((environment) => (
                            <li key={environment.namespace}>
                                <Link
                                    href={`/tenants/${tenant.slug}/apps/${environment.application_slug}/envs/${environment.name}`}
                                    className="flex flex-wrap items-center justify-between gap-3 px-5 py-3.5 transition-colors hover:bg-zinc-50"
                                >
                                    <div className="flex min-w-0 items-center gap-3">
                                        <Avatar letter={environment.application_name} tone="blue" size="sm" />
                                        <EnvSquare tier={environment.tier} />
                                        <div className="min-w-0">
                                            <p className="truncate text-[13px]">
                                                <span className="font-medium text-zinc-900">
                                                    {environment.application_name}
                                                </span>
                                                <span className="text-zinc-400"> · </span>
                                                <span className="text-zinc-500">{environment.name}</span>
                                            </p>
                                            <p className="mt-0.5 truncate text-[12px] text-zinc-500">
                                                {environment.url ?? 'No domain yet'}
                                            </p>
                                        </div>
                                    </div>

                                    <StatusDot status={environment.status} />
                                </Link>
                            </li>
                        ))}
                    </ul>
                )}
            </div>
        </AppLayout>
    );
}
