import { Link, usePage } from '@inertiajs/react';

import { Alert, Badge, Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '../components/ui';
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
    const name = auth.user?.name.split(' ')[0] ?? 'there';

    return (
        <AppLayout title="Dashboard">
            <div className="mb-8">
                <h2 className="text-2xl font-semibold tracking-[-0.02em]">Welcome back, {name}</h2>
                <p className="mt-1 text-sm text-body">Here are the tenants you have access to.</p>
            </div>

            {tenants.length === 0 ? (
                <Alert tone="info" title="No tenant access">
                    You are not a member of any tenant. Ask your admin for access in Saviynt.
                </Alert>
            ) : (
                <div className="grid gap-4 md:grid-cols-2">
                    {tenants.map((tenant) => (
                        <Card key={tenant.slug}>
                            <CardHeader>
                                <div>
                                    <CardTitle>{tenant.name}</CardTitle>
                                    <CardDescription>
                                        <span className="font-mono text-xs">{tenant.slug}</span>
                                    </CardDescription>
                                </div>
                                <Badge tone="neutral">
                                    {tenant.applications} {tenant.applications === 1 ? 'application' : 'applications'}
                                </Badge>
                            </CardHeader>

                            <CardContent>
                                <p className="text-[11px] font-semibold tracking-wider text-muted uppercase">
                                    Your roles
                                </p>
                                <div className="mt-2 flex flex-wrap gap-1.5">
                                    {tenant.roles.map((role) => (
                                        <Badge key={role} tone="cloud">
                                            {role}
                                        </Badge>
                                    ))}
                                </div>
                            </CardContent>

                            <CardFooter>
                                <span className="text-xs text-body">Open the tenant to browse its applications.</span>
                                <Link
                                    href={`/tenants/${tenant.slug}`}
                                    className="text-sm font-medium text-cloud hover:underline"
                                >
                                    View tenant
                                </Link>
                            </CardFooter>
                        </Card>
                    ))}
                </div>
            )}
        </AppLayout>
    );
}
