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
import type { ApplicationRef, EnvVar, TenantRef } from '../../types';

interface Props {
    tenant: TenantRef;
    application: ApplicationRef;
    tiers: { tier: string; deploy_trigger: string }[];
}

function tierFor(name: string): string {
    return name.startsWith('pr-') ? 'preview' : name;
}

export default function Create({ tenant, application, tiers }: Props) {
    const form = useForm({
        name: 'dev',
        deploy_trigger: 'auto',
        scale_to_zero: false,
        env: [] as EnvVar[],
    });

    const base = `/tenants/${tenant.slug}/apps/${application.slug}`;
    const tier = tierFor(form.data.name);
    const defaultTrigger = tiers.find((entry) => entry.tier === tier)?.deploy_trigger ?? 'auto';

    function submit(event: FormEvent) {
        event.preventDefault();
        form.post(`${base}/envs`);
    }

    function changeName(name: string) {
        const nextTier = tierFor(name);
        const trigger = tiers.find((entry) => entry.tier === nextTier)?.deploy_trigger ?? 'auto';
        form.setData('name', name);
        form.setData('deploy_trigger', trigger);
    }

    function updateEnv(index: number, key: keyof EnvVar, value: string) {
        form.setData(
            'env',
            form.data.env.map((variable, position) => (position === index ? { ...variable, [key]: value } : variable)),
        );
    }

    return (
        <AppLayout title={`New environment · ${application.name}`}>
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
                    <span className="text-ink">New environment</span>
                </nav>
                <h2 className="mt-3 text-2xl font-semibold tracking-[-0.02em]">Create an environment</h2>
                <p className="mt-1 text-sm text-body">
                    The environment name decides its tier. Preview environments are named{' '}
                    <span className="font-mono text-xs">pr-&lt;id&gt;</span>.
                </p>
            </div>

            <form onSubmit={submit} className="grid max-w-2xl gap-6">
                <Card>
                    <CardHeader>
                        <CardTitle>Environment details</CardTitle>
                    </CardHeader>

                    <CardContent className="space-y-4">
                        <Field
                            label="Name"
                            htmlFor="name"
                            required
                            hint="dev, staging, prod, or pr-<id>."
                            error={form.errors.name}
                        >
                            <Input
                                id="name"
                                value={form.data.name}
                                onChange={(event) => changeName(event.target.value)}
                                placeholder="dev"
                                required
                            />
                        </Field>

                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field label="Tier" hint="Derived from the name.">
                                <Input value={tier} readOnly className="bg-surface-sunken text-body" />
                            </Field>

                            <Field
                                label="Deploy trigger"
                                htmlFor="deploy_trigger"
                                hint={`Defaults to ${defaultTrigger} for ${tier}.`}
                                error={form.errors.deploy_trigger}
                            >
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
                        </div>

                        {tier === 'staging' && (
                            <div className="rounded-lg border border-rule px-4 py-3">
                                <Switch
                                    label="Scale to zero"
                                    description="Staging sleeps when idle. Production always keeps capacity."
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
                                                placeholder="FEATURE_FLAG"
                                                className="font-mono"
                                            />
                                        </Field>
                                        <Field className="flex-1">
                                            <Input
                                                value={variable.value}
                                                onChange={(event) => updateEnv(index, 'value', event.target.value)}
                                                placeholder="true"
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
                        <Link href={base} className="text-sm font-medium text-body hover:text-ink">
                            Cancel
                        </Link>
                        <Button type="submit" disabled={form.processing}>
                            {form.processing ? 'Creating…' : 'Create environment'}
                        </Button>
                    </CardFooter>
                </Card>
            </form>
        </AppLayout>
    );
}
