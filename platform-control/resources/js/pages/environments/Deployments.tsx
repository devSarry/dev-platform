import { CloudUpload } from 'lucide-react';

import AppLayout from '../../layouts/AppLayout';
import type { ApplicationDetail, EnvironmentDetail, TenantRef } from '../../types';

interface Props {
    tenant: TenantRef;
    application: ApplicationDetail;
    environment: EnvironmentDetail;
}

export default function Deployments({ application, environment }: Props) {
    return (
        <AppLayout title={`Deployments · ${environment.name}`}>
            <div className="mb-8">
                <h1 className="text-xl font-semibold tracking-[-0.01em] text-zinc-900">Deployments</h1>
                <p className="mt-1 text-[13px] text-zinc-500">
                    Deployment history for {application.name} · {environment.name}.
                </p>
            </div>

            <div className="rounded-xl border border-zinc-200 bg-white px-6 py-14 text-center shadow-sm">
                <CloudUpload className="mx-auto size-8 text-zinc-300" />
                <p className="mt-3 text-sm font-medium text-zinc-900">No deployments yet</p>
                <p className="mt-1 text-[13px] text-zinc-500">
                    Builds appear here once image builds and promotion are connected.
                </p>
            </div>
        </AppLayout>
    );
}
