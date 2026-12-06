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
    Textarea,
} from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';

export default function Create() {
    return (
        <AppLayout title="New tenant">
            <div className="mb-8">
                <Link href="/" className="text-xs font-medium text-body hover:text-ink">
                    ← Dashboard
                </Link>
                <h2 className="mt-3 text-2xl font-semibold tracking-[-0.02em]">Create a tenant</h2>
                <p className="mt-1 text-sm text-body">
                    A tenant gets its own deploy repository and logical groups for each role.
                </p>
            </div>

            <Card className="max-w-[640px]">
                <CardHeader>
                    <CardTitle>Tenant details</CardTitle>
                </CardHeader>

                <Form action="/tenants" method="post">
                    {({ errors, processing }) => (
                        <>
                            <CardContent className="space-y-4">
                                <Field
                                    label="Slug"
                                    htmlFor="slug"
                                    required
                                    hint="Lowercase DNS label, 20 characters or fewer. Used in namespaces and group names."
                                    error={errors.slug}
                                >
                                    <Input id="slug" name="slug" required maxLength={20} placeholder="payments" />
                                </Field>

                                <Field label="Name" htmlFor="name" required error={errors.name}>
                                    <Input id="name" name="name" required placeholder="Payments Team" />
                                </Field>

                                <Field label="Description" htmlFor="description" error={errors.description}>
                                    <Textarea
                                        id="description"
                                        name="description"
                                        placeholder="What this tenant deploys and who owns it."
                                    />
                                </Field>
                            </CardContent>

                            <CardFooter className="justify-end gap-3">
                                <Link href="/" className="text-sm font-medium text-body hover:text-ink">
                                    Cancel
                                </Link>
                                <Button type="submit" disabled={processing}>
                                    {processing ? 'Creating…' : 'Create tenant'}
                                </Button>
                            </CardFooter>
                        </>
                    )}
                </Form>
            </Card>
        </AppLayout>
    );
}
