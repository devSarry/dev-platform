import { Link, usePage } from '@inertiajs/react';

import { Badge, Card, CardContent, CardHeader, CardTitle } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { ApplicationRef, TenantRef } from '../../types';

interface File {
    path: string;
    content: string;
}

interface Props {
    tenant: TenantRef;
    application: ApplicationRef;
    environment?: { name: string; tier: string };
    files: File[];
    selected: string;
}

export default function Show({ tenant, application, environment, files, selected }: Props) {
    const base = `/tenants/${tenant.slug}/apps/${application.slug}`;
    const pagePath = usePage().url.split('?')[0];
    const current = files.find((file) => file.path === selected);

    return (
        <AppLayout title={`Manifests · ${application.name}`}>
            <div className="mb-8">
                <nav className="flex flex-wrap items-center gap-1.5 text-xs text-body">
                    <Link href={`/tenants/${tenant.slug}`} className="font-medium hover:text-ink">
                        {tenant.name}
                    </Link>
                    <span>/</span>
                    <Link href={base} className="font-medium hover:text-ink">
                        {application.name}
                    </Link>
                    <span>/</span>
                    {environment && (
                        <>
                            <span className="font-mono text-zinc-500">{environment.name}</span>
                            <span>/</span>
                        </>
                    )}
                    <span className="text-zinc-900">Manifests</span>
                </nav>

                <div className="mt-3 flex flex-wrap items-center gap-2">
                    <h1 className="text-xl font-semibold tracking-[-0.01em] text-zinc-900">Manifest preview</h1>
                    <Badge tone="neutral">{files.length} files</Badge>
                </div>
                <p className="mt-1 text-sm text-body">
                    Rendered in memory from the current settings and environments. Images appear once the platform
                    deploys a build digest.
                </p>
            </div>

            {files.length === 0 ? (
                <Card>
                    <CardContent>
                        <p className="text-sm text-body">
                            Nothing to render yet. Create an environment for this application first.
                        </p>
                    </CardContent>
                </Card>
            ) : (
                <div className="grid gap-4 lg:grid-cols-[20rem_1fr]">
                    <Card className="self-start">
                        <CardHeader>
                            <CardTitle>Files</CardTitle>
                        </CardHeader>
                        <CardContent className="p-0">
                            <nav className="max-h-[36rem] overflow-y-auto py-2">
                                {files.map((file) => {
                                    const depth = file.path.split('/').length - 1;
                                    const active = file.path === selected;

                                    return (
                                        <Link
                                            key={file.path}
                                            href={`${pagePath}?file=${encodeURIComponent(file.path)}`}
                                            preserveScroll
                                            className={`block truncate px-3 py-1.5 font-mono text-[11px] transition-colors ${
                                                active
                                                    ? 'bg-shade-3 font-medium text-ink'
                                                    : 'text-body hover:bg-shade-2 hover:text-ink'
                                            }`}
                                            style={{ paddingLeft: `${0.75 + depth * 0.6}rem` }}
                                            title={file.path}
                                        >
                                            {file.path.split('/').at(-1)}
                                        </Link>
                                    );
                                })}
                            </nav>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <div>
                                <CardTitle className="font-mono text-xs">{selected}</CardTitle>
                                <p className="mt-0.5 text-xs text-body">
                                    {current?.content.split('\n').length ?? 0} lines
                                </p>
                            </div>
                        </CardHeader>
                        <CardContent className="p-0">
                            <pre className="max-h-[36rem] overflow-auto bg-shade-1 px-4 py-3 font-mono text-[11px] leading-5 text-ink">
                                {current?.content ?? 'Select a file.'}
                            </pre>
                        </CardContent>
                    </Card>
                </div>
            )}
        </AppLayout>
    );
}
