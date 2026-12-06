import { Link } from '@inertiajs/react';
import { CloudUpload } from 'lucide-react';
import { useState } from 'react';

import { DeploymentList } from '../../components/DeploymentList';
import { DeployDialog } from '../../components/DeployDialog';
import { Button } from '../../components/ui/Button';
import AppLayout from '../../layouts/AppLayout';
import type { ApplicationDetail, Deployment, DeploymentPagination, EnvironmentDetail, TenantRef } from '../../types';

interface Props {
    tenant: TenantRef;
    application: ApplicationDetail;
    environment: EnvironmentDetail;
    deployments: Deployment[];
    pagination: DeploymentPagination;
    image_placeholder: string;
    can: { deploy: boolean };
}

export default function Deployments({
    tenant,
    application,
    environment,
    deployments,
    pagination,
    image_placeholder,
    can,
}: Props) {
    const [deploying, setDeploying] = useState(false);
    const envPath = `/tenants/${tenant.slug}/apps/${application.slug}/envs/${environment.name}`;

    return (
        <AppLayout title={`Deployments · ${environment.name}`}>
            <div className="mb-8 flex flex-wrap items-start justify-between gap-4">
                <div>
                    <h1 className="text-xl font-semibold tracking-[-0.01em] text-zinc-900">Deployments</h1>
                    <p className="mt-1 text-[13px] text-zinc-500">
                        Deployment history for {application.name} · {environment.name}.
                    </p>
                </div>

                <Button type="button" disabled={!can.deploy} onClick={() => setDeploying(true)}>
                    <CloudUpload className="size-4" />
                    Deploy
                </Button>
            </div>

            <div className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                <DeploymentList deployments={deployments} emptyMessage="No deployments yet" />
            </div>

            {pagination.last_page > 1 && (
                <div className="mt-4 flex items-center justify-between text-[13px] text-zinc-500">
                    <span>
                        Page {pagination.page} of {pagination.last_page} · {pagination.total} deployments
                    </span>
                    <div className="flex items-center gap-3">
                        {pagination.prev ? (
                            <Link href={pagination.prev} className="font-medium text-zinc-700 hover:text-zinc-900">
                                ← Previous
                            </Link>
                        ) : (
                            <span className="text-zinc-300">← Previous</span>
                        )}
                        {pagination.next ? (
                            <Link href={pagination.next} className="font-medium text-zinc-700 hover:text-zinc-900">
                                Next →
                            </Link>
                        ) : (
                            <span className="text-zinc-300">Next →</span>
                        )}
                    </div>
                </div>
            )}

            <DeployDialog
                open={deploying}
                action={`${envPath}/deployments`}
                placeholder={image_placeholder}
                onClose={() => setDeploying(false)}
            />
        </AppLayout>
    );
}
