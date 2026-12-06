import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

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
    Switch,
} from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { ApplicationRef, EnvironmentDetail, EnvVar, TenantRef } from '../../types';

interface Props {
    tenant: TenantRef;
    application: ApplicationRef;
    environment: EnvironmentDetail;
}

export default function Settings({ tenant, application, environment }: Props) {
    const form = useForm({
        deploy_trigger: environment.deploy_trigger,
        scale_to_zero: environment.scale_to_zero ?? false,
        env: environment.env,
    });

    const base = `/tenants/${tenant.slug}/apps/${application.slug}`;
    const envPath = `${base}/envs/${environment.name}`;

    function submit(event: FormEvent) {
        event.preventDefault();
        form.put(envPath);
    }

    function updateEnv(index: number, key: keyof EnvVar, value: string) {
        form.setData(
            'env',
            form.data.env.map((variable, position) => (position === index ? { ...variable, [key]: value } : variable)),
        );
    }

    return (
        <AppLayout title={`Edit ${environment.name} · ${application.name}`}>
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
                    <Link href={envPath} className="font-medium hover:text-ink">
                        {environment.name}
                    </Link>
                    <span>/</span>
                    <span className="text-ink">Edit</span>
                </nav>
                <h1 className="mt-3 text-xl font-semibold tracking-[-0.01em] text-zinc-900">Environment settings</h1>
            </div>

            <form onSubmit={submit} className="grid max-w-[640px] gap-6">
                <Card>
                    <CardHeader>
                        <CardTitle>Deployment</CardTitle>
                    </CardHeader>

                    <CardContent className="space-y-4">
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field
                                label="Name"
                                hint="Environment names cannot change. Create a new environment instead."
                            >
                                <Input value={environment.name} readOnly className="bg-surface-sunken text-body" />
                            </Field>

                            <Field label="Tier">
                                <Input value={environment.tier} readOnly className="bg-surface-sunken text-body" />
                            </Field>
                        </div>

                        <Field label="Deploy trigger" htmlFor="deploy_trigger" error={form.errors.deploy_trigger}>
                            <Select
                                id="deploy_trigger"
                                value={form.data.deploy_trigger}
                                onChange={(event) => form.setData('deploy_trigger', event.target.value)}
                            >
                                <option value="auto">auto</option>
                                <option value="ci">ci</option>
                                <option value="manual">manual</option>
                            </Select>
                        </Field>

                        {environment.tier === 'staging' && (
                            <div className="rounded-lg border border-rule px-4 py-3">
                                <Switch
                                    label="Scale to zero"
                                    description="Let staging sleep when idle."
                                    checked={form.data.scale_to_zero}
                                    onCheckedChange={(checked) => form.setData('scale_to_zero', checked)}
                                />
                            </div>
                        )}

                        <div>
                            <div className="flex items-center justify-between gap-3">
                                <p className="text-[13px] font-medium text-ink">Environment variables</p>
                                <Button
                                    type="button"
                                    variant="secondary"
                                    size="sm"
                                    onClick={() => form.setData('env', [...form.data.env, { key: '', value: '' }])}
                                >
                                    Add variable
                                </Button>
                            </div>

                            <div className="mt-3 space-y-3">
                                {form.data.env.length === 0 && (
                                    <p className="text-sm text-body">No environment-level variables.</p>
                                )}

                                {form.data.env.map((variable, index) => (
                                    <div key={index} className="flex items-start gap-2">
                                        <Field className="flex-1" error={form.errors[`env.${index}.key`]}>
                                            <Input
                                                value={variable.key}
                                                onChange={(event) => updateEnv(index, 'key', event.target.value)}
                                                className="font-mono"
                                            />
                                        </Field>
                                        <Field className="flex-1">
                                            <Input
                                                value={variable.value}
                                                onChange={(event) => updateEnv(index, 'value', event.target.value)}
                                            />
                                        </Field>
                                        <Button
                                            type="button"
                                            variant="ghost"
                                            size="sm"
                                            onClick={() =>
                                                form.setData(
                                                    'env',
                                                    form.data.env.filter((_, position) => position !== index),
                                                )
                                            }
                                        >
                                            ✕
                                        </Button>
                                    </div>
                                ))}
                            </div>
                        </div>
                    </CardContent>

                    <CardFooter className="justify-end gap-3">
                        <Link href={envPath} className="text-sm font-medium text-body hover:text-ink">
                            Cancel
                        </Link>
                        <Button type="submit" disabled={form.processing}>
                            {form.processing ? 'Saving…' : 'Save environment'}
                        </Button>
                    </CardFooter>
                </Card>
            </form>
        </AppLayout>
    );
}
