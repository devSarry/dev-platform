import { Boxes } from 'lucide-react';

import AppLayout from '../../layouts/AppLayout';

interface Props {
    tenant: { slug: string; name: string };
}

export default function Resources({ tenant }: Props) {
    return (
        <AppLayout title="Resources">
            <div className="mb-8">
                <h1 className="text-xl font-semibold tracking-[-0.01em] text-zinc-900">Resources</h1>
                <p className="mt-1 text-[13px] text-zinc-500">
                    Managed resources attached to {tenant.name}'s environments.
                </p>
            </div>

            <div className="rounded-xl border border-zinc-200 bg-white p-5 shadow-sm">
                <div className="bg-dots flex flex-col items-center justify-center rounded-lg px-6 py-14 text-center">
                    <Boxes className="size-5 text-zinc-400" />
                    <p className="mt-3 max-w-md text-[13px] text-zinc-500">
                        No resources yet — attach a database, cache, bucket or email from an environment.
                    </p>
                </div>
            </div>
        </AppLayout>
    );
}
