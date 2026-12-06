import { Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import {
    Alert,
    Badge,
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
import type { ApplicationRef, EnvVar, Process, TenantRef } from '../../types';

interface Application extends ApplicationRef {
    runtime: string;
    settings_version: number;
    settings: {
        processes: Process[];
        env: EnvVar[];
        secrets: string[];
        database: string;
    };
}

interface Props {
    tenant: TenantRef;
    application: Application;
}

const processTypes = ['web', 'handler', 'job', 'worker'];
const triggerKinds = ['none', 'cron', 'event', 'pubsub', 'preDeploy'];

function newProcess(): Process {
    return {
        name: '',
        type: 'web',
        command: '',
        port: 8080,
        healthCheck: '',
        cpu: '',
        memory: '',
        minScale: 0,
        maxScale: 0,
        trigger_kind: 'none',
        trigger_value: '',
    };
}

export default function Settings({ tenant, application }: Props) {
    const form = useForm({
        processes: application.settings.processes,
        env: application.settings.env,
        secrets: application.settings.secrets,
        database: application.settings.database || 'none',
    });

    const errors = form.errors as Record<string, string | undefined>;
    const base = `/tenants/${tenant.slug}/apps/${application.slug}`;

    function submit(event: FormEvent) {
        event.preventDefault();
        form.put(`${base}/settings`);
    }

    function updateProcess(index: number, key: keyof Process, value: string | number) {
        form.setData(
            'processes',
            form.data.processes.map((process, position) =>
                position === index ? { ...process, [key]: value } : process,
            ),
        );
    }

    function updateEnv(index: number, key: keyof EnvVar, value: string) {
        form.setData(
            'env',
            form.data.env.map((variable, position) => (position === index ? { ...variable, [key]: value } : variable)),
        );
    }

    function updateSecret(index: number, value: string) {
        form.setData(
            'secrets',
            form.data.secrets.map((secret, position) => (position === index ? value : secret)),
        );
    }

    return (
        <AppLayout title={`Settings · ${application.name}`}>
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
                    <span className="text-ink">Settings</span>
                </nav>
                <div className="mt-3 flex flex-wrap items-center gap-2">
                    <h2 className="text-2xl font-semibold tracking-[-0.02em]">Application settings</h2>
                    <Badge tone="neutral">v{application.settings_version}</Badge>
                </div>
                <p className="mt-1 text-sm text-body">
                    These settings render the application's Kubernetes manifests. Secret values never leave the
                    platform.
                </p>
            </div>

            <form onSubmit={submit} className="grid gap-6">
                {errors.settings && (
                    <Alert tone="danger" title="Settings are not valid">
                        {errors.settings}
                    </Alert>
                )}

                <Card>
                    <CardHeader>
                        <div>
                            <CardTitle>Processes</CardTitle>
                            <p className="mt-0.5 text-[13px] text-body">
                                Web and handler processes run on Knative; jobs and workers use Kubernetes workloads.
                            </p>
                        </div>
                        <Button
                            type="button"
                            variant="secondary"
                            size="sm"
                            onClick={() => form.setData('processes', [...form.data.processes, newProcess()])}
                        >
                            Add process
                        </Button>
                    </CardHeader>

                    <CardContent className="space-y-4">
                        {form.data.processes.map((process, index) => (
                            <div key={index} className="rounded-lg border border-rule p-4">
                                <div className="mb-3 flex items-center justify-between gap-3">
                                    <p className="text-sm font-medium text-ink">Process {index + 1}</p>
                                    <Button
                                        type="button"
                                        variant="ghost"
                                        size="sm"
                                        onClick={() =>
                                            form.setData(
                                                'processes',
                                                form.data.processes.filter((_, position) => position !== index),
                                            )
                                        }
                                        disabled={form.data.processes.length === 1}
                                    >
                                        Remove
                                    </Button>
                                </div>

                                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                                    <Field label="Name" error={errors[`processes.${index}.name`]}>
                                        <Input
                                            value={process.name}
                                            onChange={(event) => updateProcess(index, 'name', event.target.value)}
                                            placeholder="web"
                                        />
                                    </Field>

                                    <Field label="Type" error={errors[`processes.${index}.type`]}>
                                        <Select
                                            value={process.type}
                                            onChange={(event) => updateProcess(index, 'type', event.target.value)}
                                        >
                                            {processTypes.map((type) => (
                                                <option key={type} value={type}>
                                                    {type}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>

                                    <Field label="Command" hint="Optional container command.">
                                        <Input
                                            value={process.command}
                                            onChange={(event) => updateProcess(index, 'command', event.target.value)}
                                            placeholder="dotnet Payments.Api.dll"
                                        />
                                    </Field>

                                    <Field label="Port" error={errors[`processes.${index}.port`]}>
                                        <Input
                                            type="number"
                                            min={0}
                                            max={65535}
                                            value={process.port}
                                            onChange={(event) =>
                                                updateProcess(index, 'port', Number(event.target.value))
                                            }
                                        />
                                    </Field>

                                    <Field label="Health check" error={errors[`processes.${index}.healthCheck`]}>
                                        <Input
                                            value={process.healthCheck}
                                            onChange={(event) =>
                                                updateProcess(index, 'healthCheck', event.target.value)
                                            }
                                            placeholder="/healthz"
                                        />
                                    </Field>

                                    <div className="grid grid-cols-2 gap-3">
                                        <Field label="CPU">
                                            <Input
                                                value={process.cpu}
                                                onChange={(event) => updateProcess(index, 'cpu', event.target.value)}
                                                placeholder="250m"
                                            />
                                        </Field>
                                        <Field label="Memory">
                                            <Input
                                                value={process.memory}
                                                onChange={(event) => updateProcess(index, 'memory', event.target.value)}
                                                placeholder="256Mi"
                                            />
                                        </Field>
                                    </div>

                                    <Field label="Min scale">
                                        <Input
                                            type="number"
                                            min={0}
                                            value={process.minScale}
                                            onChange={(event) =>
                                                updateProcess(index, 'minScale', Number(event.target.value))
                                            }
                                        />
                                    </Field>

                                    <Field label="Max scale" hint="0 means unbounded.">
                                        <Input
                                            type="number"
                                            min={0}
                                            value={process.maxScale}
                                            onChange={(event) =>
                                                updateProcess(index, 'maxScale', Number(event.target.value))
                                            }
                                        />
                                    </Field>

                                    <Field label="Trigger" error={errors[`processes.${index}.trigger_kind`]}>
                                        <Select
                                            value={process.trigger_kind || 'none'}
                                            onChange={(event) =>
                                                updateProcess(index, 'trigger_kind', event.target.value)
                                            }
                                        >
                                            {triggerKinds.map((kind) => (
                                                <option key={kind} value={kind}>
                                                    {kind}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>

                                    {['cron', 'event', 'pubsub'].includes(process.trigger_kind) && (
                                        <Field
                                            label={
                                                process.trigger_kind === 'cron'
                                                    ? 'Cron schedule'
                                                    : process.trigger_kind === 'event'
                                                      ? 'Event type'
                                                      : 'Pub/Sub subscription'
                                            }
                                            error={errors[`processes.${index}.trigger_value`]}
                                        >
                                            <Input
                                                value={process.trigger_value}
                                                onChange={(event) =>
                                                    updateProcess(index, 'trigger_value', event.target.value)
                                                }
                                                placeholder={
                                                    process.trigger_kind === 'cron' ? '*/5 * * * *' : 'order.created'
                                                }
                                            />
                                        </Field>
                                    )}
                                </div>
                            </div>
                        ))}
                    </CardContent>
                </Card>

                <div className="grid gap-6 lg:grid-cols-2">
                    <Card>
                        <CardHeader>
                            <CardTitle>Plain environment variables</CardTitle>
                            <Button
                                type="button"
                                variant="secondary"
                                size="sm"
                                onClick={() => form.setData('env', [...form.data.env, { key: '', value: '' }])}
                            >
                                Add variable
                            </Button>
                        </CardHeader>

                        <CardContent className="space-y-3">
                            {form.data.env.length === 0 && (
                                <p className="text-sm text-body">No plain environment variables.</p>
                            )}

                            {form.data.env.map((variable, index) => (
                                <div key={index} className="flex items-start gap-2">
                                    <Field className="flex-1" error={errors[`env.${index}.key`]}>
                                        <Input
                                            value={variable.key}
                                            onChange={(event) => updateEnv(index, 'key', event.target.value)}
                                            placeholder="ASPNETCORE_ENVIRONMENT"
                                            className="font-mono"
                                        />
                                    </Field>
                                    <Field className="flex-1">
                                        <Input
                                            value={variable.value}
                                            onChange={(event) => updateEnv(index, 'value', event.target.value)}
                                            placeholder="Development"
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
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Secret names</CardTitle>
                            <Button
                                type="button"
                                variant="secondary"
                                size="sm"
                                onClick={() => form.setData('secrets', [...form.data.secrets, ''])}
                            >
                                Add secret
                            </Button>
                        </CardHeader>

                        <CardContent className="space-y-3">
                            {form.data.secrets.length === 0 && (
                                <p className="text-sm text-body">No secrets requested.</p>
                            )}

                            {form.data.secrets.map((secret, index) => (
                                <div key={index} className="flex items-start gap-2">
                                    <Field className="flex-1" error={errors[`secrets.${index}`]}>
                                        <Input
                                            value={secret}
                                            onChange={(event) => updateSecret(index, event.target.value)}
                                            placeholder="DATABASE_PASSWORD"
                                            className="font-mono"
                                        />
                                    </Field>
                                    <Button
                                        type="button"
                                        variant="ghost"
                                        size="sm"
                                        onClick={() =>
                                            form.setData(
                                                'secrets',
                                                form.data.secrets.filter((_, position) => position !== index),
                                            )
                                        }
                                    >
                                        ✕
                                    </Button>
                                </div>
                            ))}

                            <p className="text-xs text-body">
                                Uppercase names only. The platform creates an ExternalSecret that reads the value from
                                the secret store.
                            </p>
                        </CardContent>
                    </Card>
                </div>

                <Card className="max-w-sm">
                    <CardHeader>
                        <CardTitle>Managed resources</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <Field label="Database" htmlFor="database" error={errors.database}>
                            <Select
                                id="database"
                                value={form.data.database}
                                onChange={(event) => form.setData('database', event.target.value)}
                            >
                                <option value="none">None</option>
                                <option value="postgres">Postgres</option>
                            </Select>
                        </Field>
                    </CardContent>
                </Card>

                <CardFooter className="justify-end gap-3 rounded-xl border border-rule bg-surface-raised px-5 py-3">
                    <Link href={base} className="text-sm font-medium text-body hover:text-ink">
                        Cancel
                    </Link>
                    <Button type="submit" disabled={form.processing}>
                        {form.processing ? 'Saving…' : 'Save settings'}
                    </Button>
                </CardFooter>
            </form>
        </AppLayout>
    );
}
