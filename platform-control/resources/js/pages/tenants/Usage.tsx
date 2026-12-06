import { Gauge } from 'lucide-react';

import AppLayout from '../../layouts/AppLayout';

interface Props {
    tenant: { slug: string; name: string };
}

export default function Usage({ tenant }: Props) {
    return (
        <AppLayout title="Usage">
            <div className="mb-8">
                <h1 className="text-xl font-semibold tracking-[-0.01em] text-zinc-900">Usage</h1>
                <p className="mt-1 text-[13px] text-zinc-500">
                    Requests, compute and spend for {tenant.name}'s environments.
                </p>
            </div>

            <div className="rounded-xl border border-zinc-200 bg-white p-5 shadow-sm">
                <div className="bg-dots flex flex-col items-center justify-center rounded-lg px-6 py-14 text-center">
                    <Gauge className="size-5 text-zinc-400" />
                    <p className="mt-3 text-[13px] font-medium text-zinc-900">Usage and budgets arrive with metering</p>
                    <p className="mt-1 max-w-md text-[12px] text-zinc-500">
                        Metered requests, compute and cost will appear here once billing is wired up.
                    </p>
                </div>
            </div>
        </AppLayout>
    );
}
