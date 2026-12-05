import { Link } from '@inertiajs/react';

import { Badge, Card, CardContent, CardFooter, CardHeader, CardTitle } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';

interface Tenant {
    slug: string;
    name: string;
    description: string | null;
}

interface Application {
    slug: string;
    name: string;
    runtime: string;
    environments: number;
}

interface Props {
    tenant: Tenant;
    roles: string[];
    applications: Application[];
}

export default function Show({ tenant, roles, applications }: Props) {
    return (
        <AppLayout title={tenant.name}>
            <div className="mb-8">
                <Link href="/" className="text-xs font-medium text-body hover:text-ink">
                    ← Dashboard
                </Link>
                <div className="mt-3 flex flex-wrap items-start justify-between gap-4">
                    <div>
                        <h2 className="text-2xl font-semibold tracking-[-0.02em]">{tenant.name}</h2>
                        <p className="mt-1 font-mono text-xs text-body">{tenant.slug}</p>
                        {tenant.description && <p className="mt-2 max-w-2xl text-sm text-body">{tenant.description}</p>}
                    </div>

                    <div className="flex flex-wrap gap-1.5">
                        {roles.map((role) => (
                            <Badge key={role} tone="cloud">
                                {role}
                            </Badge>
                        ))}
                    </div>
                </div>
            </div>

            <Card>
                <CardHeader>
                    <div>
                        <CardTitle>Applications</CardTitle>
                        <p className="mt-0.5 text-[13px] text-body">
                            {applications.length === 0
                                ? 'This tenant has no applications yet.'
                                : `${applications.length} ${applications.length === 1 ? 'application' : 'applications'}`}
                        </p>
                    </div>
                </CardHeader>

                {applications.length > 0 && (
                    <CardContent className="divide-y divide-rule p-0">
                        {applications.map((application) => (
                            <div key={application.slug} className="flex items-center justify-between gap-4 px-5 py-4">
                                <div className="min-w-0">
                                    <p className="truncate text-sm font-medium text-ink">{application.name}</p>
                                    <p className="mt-0.5 font-mono text-xs text-body">{application.slug}</p>
                                </div>
                                <div className="flex shrink-0 items-center gap-2">
                                    <Badge tone="neutral">{application.runtime}</Badge>
                                    <Badge tone="neutral">
                                        {application.environments}{' '}
                                        {application.environments === 1 ? 'environment' : 'environments'}
                                    </Badge>
                                </div>
                            </div>
                        ))}
                    </CardContent>
                )}

                <CardFooter>
                    <span className="text-xs text-body">Applications and environments are read-only for now.</span>
                </CardFooter>
            </Card>
        </AppLayout>
    );
}
