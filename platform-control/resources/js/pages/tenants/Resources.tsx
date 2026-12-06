import { Link } from '@inertiajs/react';

import { ResourceIcon, ResourceStatus, resourceMeta, resourceSummaryLine } from '../../components/resources';
import { Table, Td, Th, Tr } from '../../components/ui/Table';
import AppLayout from '../../layouts/AppLayout';
import type { TenantResource } from '../../types';

interface Props {
    tenant: { slug: string; name: string };
    resources: TenantResource[];
}

export default function Resources({ tenant, resources }: Props) {
    return (
        <AppLayout title="Resources">
            <div className="mb-8">
                <h1 className="text-xl font-semibold tracking-[-0.01em] text-zinc-900">Resources</h1>
                <p className="mt-1 text-[13px] text-zinc-500">
                    Managed resources attached to {tenant.name}'s environments.
                </p>
            </div>

            {resources.length === 0 ? (
                <div className="rounded-xl border border-zinc-200 bg-white p-5 shadow-sm">
                    <div className="bg-dots flex flex-col items-center justify-center rounded-lg px-6 py-14 text-center">
                        <ResourceIcon kind="database" className="size-5 text-zinc-400" />
                        <p className="mt-3 max-w-md text-[13px] text-zinc-500">
                            No resources yet — attach a database, cache, bucket or email from an environment.
                        </p>
                    </div>
                </div>
            ) : (
                <div className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                    <Table>
                        <thead className="bg-zinc-50">
                            <tr className="border-b border-zinc-200">
                                <Th>Resource</Th>
                                <Th>Environment</Th>
                                <Th>Details</Th>
                                <Th className="text-right">Status</Th>
                            </tr>
                        </thead>
                        <tbody>
                            {resources.map((resource) => {
                                const meta = resourceMeta(resource.kind);

                                return (
                                    <Tr key={resource.id} className="border-zinc-100">
                                        <Td>
                                            <span className="flex items-center gap-2">
                                                <span className="flex size-7 items-center justify-center rounded-md bg-zinc-100 text-zinc-600">
                                                    <ResourceIcon kind={resource.kind} className="size-4" />
                                                </span>
                                                <span className="font-medium text-zinc-900">{meta.title}</span>
                                            </span>
                                        </Td>
                                        <Td>
                                            <Link
                                                href={resource.path}
                                                className="font-medium text-zinc-700 hover:text-zinc-900 hover:underline"
                                            >
                                                {resource.application_name} · {resource.environment}
                                            </Link>
                                        </Td>
                                        <Td>
                                            <span className="font-mono text-[12px] text-zinc-500">
                                                {resourceSummaryLine(resource) || '—'}
                                            </span>
                                        </Td>
                                        <Td className="text-right">
                                            <ResourceStatus resource={resource} />
                                        </Td>
                                    </Tr>
                                );
                            })}
                        </tbody>
                    </Table>
                </div>
            )}
        </AppLayout>
    );
}
