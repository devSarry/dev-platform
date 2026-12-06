import { Form, Link } from '@inertiajs/react';

import {
    Button,
    Card,
    CardContent,
    CardFooter,
    CardHeader,
    CardTitle,
    Field,
    Input,
    Select,
} from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { TenantRef } from '../../types';

interface Props {
    tenant: TenantRef;
}

const runtimes = [
    { value: 'dotnet', label: '.NET' },
    { value: 'python', label: 'Python' },
    { value: 'node', label: 'Node.js' },
    { value: 'go', label: 'Go' },
    { value: 'other', label: 'Other' },
];

export default function Create({ tenant }: Props) {
    return (
        <AppLayout title={`New application · ${tenant.name}`}>
            <div className="mb-8">
                <Link href={`/tenants/${tenant.slug}`} className="text-xs font-medium text-body hover:text-ink">
                    ← {tenant.name}
                </Link>
                <h2 className="mt-3 text-2xl font-semibold tracking-[-0.02em]">Create an application</h2>
                <p className="mt-1 text-sm text-body">
                    The application starts with one <span className="font-mono text-xs">web</span> process on port 8080.
                    You can add more processes in its settings.
                </p>
            </div>

            <Card className="max-w-[640px]">
                <CardHeader>
                    <CardTitle>Application details</CardTitle>
                </CardHeader>

                <Form action={`/tenants/${tenant.slug}/apps`} method="post">
                    {({ errors, processing }) => (
                        <>
                            <CardContent className="space-y-4">
                                <Field label="Name" htmlFor="name" required error={errors.name}>
                                    <Input id="name" name="name" required placeholder="Payments API" />
                                </Field>

                                <Field
                                    label="Slug"
                                    htmlFor="slug"
                                    required
                                    hint="Lowercase DNS label, unique within the tenant."
                                    error={errors.slug}
                                >
                                    <Input id="slug" name="slug" required maxLength={63} placeholder="payments-api" />
                                </Field>

                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field label="Runtime" htmlFor="runtime" required error={errors.runtime}>
                                        <Select id="runtime" name="runtime" defaultValue="dotnet">
                                            {runtimes.map((runtime) => (
                                                <option key={runtime.value} value={runtime.value}>
                                                    {runtime.label}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>

                                    <Field
                                        label="Repository URL"
                                        htmlFor="repository_url"
                                        hint="Optional. The source repository the platform builds from."
                                        error={errors.repository_url}
                                    >
                                        <Input
                                            id="repository_url"
                                            name="repository_url"
                                            type="url"
                                            placeholder="https://github.com/acme/payments-api"
                                        />
                                    </Field>
                                </div>
                            </CardContent>

                            <CardFooter className="justify-end gap-3">
                                <Link
                                    href={`/tenants/${tenant.slug}`}
                                    className="text-sm font-medium text-body hover:text-ink"
                                >
                                    Cancel
                                </Link>
                                <Button type="submit" disabled={processing}>
                                    {processing ? 'Creating…' : 'Create application'}
                                </Button>
                            </CardFooter>
                        </>
                    )}
                </Form>
            </Card>
        </AppLayout>
    );
}
