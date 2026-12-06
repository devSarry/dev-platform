import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import {
    Button,
    Card,
    CardContent,
    CardDescription,
    CardFooter,
    CardHeader,
    CardTitle,
    Field,
    Input,
    Textarea,
} from '../../components/ui';
import { TenantSettingsLayout } from '../../components/tenant/TenantSettingsLayout';
import AppLayout from '../../layouts/AppLayout';
import type { TenantRef } from '../../types';

interface Tenant extends TenantRef {
    description: string | null;
}

interface Props {
    tenant: Tenant;
    can: { manageTenant: boolean };
}

export default function Settings({ tenant, can }: Props) {
    const form = useForm({
        name: tenant.name,
        description: tenant.description ?? '',
    });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.put(`/tenants/${tenant.slug}/settings`);
    }

    return (
        <AppLayout title="Tenant settings">
            <TenantSettingsLayout tenant={tenant} active="general">
                <div className="mb-8">
                    <h1 className="text-xl font-semibold tracking-[-0.01em] text-zinc-900">General</h1>
                    <p className="mt-1 text-[13px] text-zinc-500">How {tenant.name} appears across the portal.</p>
                </div>

                <form onSubmit={submit} className="grid gap-6">
                    <Card>
                        <CardHeader>
                            <div>
                                <CardTitle>Tenant details</CardTitle>
                                <CardDescription>
                                    The name and description appear across the portal and in the audit log.
                                </CardDescription>
                            </div>
                        </CardHeader>

                        <CardContent className="space-y-4">
                            <Field label="Name" htmlFor="name" required error={form.errors.name}>
                                <Input
                                    id="name"
                                    name="name"
                                    value={form.data.name}
                                    onChange={(event) => form.setData('name', event.target.value)}
                                    disabled={!can.manageTenant}
                                    required
                                />
                            </Field>

                            <Field
                                label="Description"
                                htmlFor="description"
                                hint="Optional. What this tenant deploys and who owns it."
                                error={form.errors.description}
                            >
                                <Textarea
                                    id="description"
                                    name="description"
                                    value={form.data.description}
                                    onChange={(event) => form.setData('description', event.target.value)}
                                    disabled={!can.manageTenant}
                                />
                            </Field>

                            {!can.manageTenant && (
                                <p className="text-[12px] text-zinc-500">
                                    Only tenant owners can change these details.
                                </p>
                            )}
                        </CardContent>

                        {can.manageTenant && (
                            <CardFooter className="justify-end gap-3">
                                <Link
                                    href={`/tenants/${tenant.slug}`}
                                    className="text-sm font-medium text-zinc-500 hover:text-zinc-900"
                                >
                                    Cancel
                                </Link>
                                <Button type="submit" disabled={form.processing}>
                                    {form.processing ? 'Saving…' : 'Save settings'}
                                </Button>
                            </CardFooter>
                        )}
                    </Card>
                </form>
            </TenantSettingsLayout>
        </AppLayout>
    );
}
