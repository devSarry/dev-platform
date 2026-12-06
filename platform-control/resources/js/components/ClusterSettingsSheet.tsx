import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useMemo, useState } from 'react';

import type { ClusterProcess, ClusterSettings, SharedProps } from '../types';
import { Button } from './ui/Button';
import { Field, Input, Select, Switch } from './ui/Form';
import { Sheet } from './ui/Sheet';
import { cx } from './ui/cx';

type Tab = 'general' | 'autoscaling' | 'advanced';

const tabs: { value: Tab; label: string }[] = [
    { value: 'general', label: 'General' },
    { value: 'autoscaling', label: 'Autoscaling' },
    { value: 'advanced', label: 'Advanced' },
];

export function ClusterSettingsSheet({
    process,
    cluster,
    tier,
    envPath,
    settingsHref,
    onClose,
}: {
    process: ClusterProcess | null;
    cluster: ClusterSettings;
    tier: string;
    envPath: string;
    settingsHref: string;
    onClose: () => void;
}) {
    const { errors } = usePage<SharedProps>().props;
    const [tab, setTab] = useState<Tab>('general');
    const [compute, setCompute] = useState('');
    const [min, setMin] = useState('0');
    const [max, setMax] = useState('1');
    const [target, setTarget] = useState('0');
    const [scaleToZero, setScaleToZero] = useState(false);
    const [sleepAfter, setSleepAfter] = useState('5');
    const [wakeUp, setWakeUp] = useState(false);
    const [wakeUpMinutes, setWakeUpMinutes] = useState('15');
    const [scheduler, setScheduler] = useState(cluster.scheduler);
    const [command, setCommand] = useState('');
    const [port, setPort] = useState('8080');
    const [healthCheck, setHealthCheck] = useState('');
    const [adding, setAdding] = useState(false);
    const [newName, setNewName] = useState('');
    const [newType, setNewType] = useState('worker');
    const [newTriggerKind, setNewTriggerKind] = useState('');
    const [newTriggerValue, setNewTriggerValue] = useState('');

    useEffect(() => {
        if (!process) {
            return;
        }

        setTab('general');
        setCompute(process.compute);
        setMin(String(process.min));
        setMax(String(process.max));
        setTarget(String(process.target));
        setScaleToZero(process.scale_to_zero);
        setSleepAfter(String(process.sleep_after_minutes || 5));
        setWakeUp(process.wake_up_interval_minutes > 0);
        setWakeUpMinutes(String(process.wake_up_interval_minutes || 15));
        setScheduler(cluster.scheduler);
        setCommand(process.command);
        setPort(String(process.port || 8080));
        setHealthCheck(process.health_check);
        setAdding(false);
        setNewName('');
        setNewType('worker');
        setNewTriggerKind('');
        setNewTriggerValue('');
    }, [process?.name, cluster.scheduler, cluster.presets]);

    const preset = useMemo(
        () => cluster.presets.find((candidate) => candidate.name === compute),
        [cluster.presets, compute],
    );
    const minInstances = Number.parseInt(min, 10) || 0;
    const maxInstances = Number.parseInt(max, 10) || 0;
    const targetConcurrency = Number.parseInt(target, 10) || 0;
    const sleepMinutes = Number.parseInt(sleepAfter, 10) || 0;
    const wakeMinutes = Number.parseInt(wakeUpMinutes, 10) || 0;

    if (!process) {
        return null;
    }

    const advancedChanged =
        command !== process.command ||
        Number.parseInt(port, 10) !== process.port ||
        healthCheck !== process.health_check;
    const vcpu = preset?.vcpu ?? process.vcpu;
    const gib = preset?.gib ?? process.gib;
    const cost = maxInstances * (vcpu * cluster.price_per_vcpu + gib * cluster.price_per_gib);
    const validation = guardrailError(
        tier,
        minInstances,
        maxInstances,
        targetConcurrency,
        scaleToZero,
        sleepMinutes,
        cluster,
    );

    function save() {
        if (validation) {
            return;
        }

        router.put(
            `${envPath}/settings/cluster`,
            {
                process: process!.name,
                compute,
                min: minInstances,
                max: maxInstances,
                target: targetConcurrency,
                scale_to_zero: scaleToZero,
                sleep_after_minutes: scaleToZero ? Math.max(sleepMinutes, cluster.minimum_sleep_minutes) : 0,
                wake_up_interval_minutes: wakeUp ? Math.max(wakeMinutes, 1) : 0,
                scheduler,
                advanced: advancedChanged
                    ? {
                          command,
                          port: Number.parseInt(port, 10) || 0,
                          health_check: healthCheck,
                      }
                    : null,
            },
            { preserveScroll: true, onSuccess: () => onClose() },
        );
    }

    function addProcess() {
        router.post(
            `${envPath}/settings/cluster/processes`,
            {
                name: newName,
                type: newType,
                command: '',
                trigger_kind: newTriggerKind,
                trigger_value: newTriggerValue,
            },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setAdding(false);
                    setNewName('');
                    setNewTriggerKind('');
                    setNewTriggerValue('');
                },
            },
        );
    }

    return (
        <Sheet
            open
            onClose={onClose}
            title="App cluster settings"
            description={
                <>
                    {process.type === 'web'
                        ? 'Your App cluster serves incoming web traffic.'
                        : 'This process runs alongside your App cluster.'}{' '}
                    <a
                        href="https://laravel.com/docs/cloud"
                        target="_blank"
                        rel="noreferrer"
                        className="text-blue-600 hover:underline"
                    >
                        Learn more
                    </a>
                    <span className="mt-1 block text-[12px] text-zinc-400">Changes take effect immediately.</span>
                </>
            }
            tabs={
                <div className="flex gap-6">
                    {tabs.map((item) => (
                        <button
                            key={item.value}
                            type="button"
                            onClick={() => setTab(item.value)}
                            className={cx(
                                '-mb-px border-b-2 pb-3 text-[13px] font-medium transition-colors',
                                tab === item.value
                                    ? 'border-zinc-900 text-zinc-900'
                                    : 'border-transparent text-zinc-500 hover:text-zinc-900',
                            )}
                        >
                            {item.label}
                        </button>
                    ))}
                </div>
            }
            footer={
                <>
                    <span className="mr-auto text-[12px] text-zinc-500">
                        This cluster will cost up to {formatCost(cost)}/mo.
                        {scaleToZero && ' Less when idle.'}
                    </span>
                    <Button variant="secondary" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button variant="dark" disabled={!cluster.can_manage || validation !== null} onClick={save}>
                        Update
                    </Button>
                </>
            }
        >
            {tab === 'general' && (
                <div className="space-y-7">
                    <section>
                        <h3 className="text-[13px] font-medium text-zinc-900">Compute</h3>
                        <p className="mt-1 text-[13px] text-zinc-500">
                            The amount of compute power to assign to each replica of your application.
                        </p>
                        <Select
                            aria-label="Compute"
                            className="mt-3"
                            value={compute}
                            onChange={(event) => setCompute(event.target.value)}
                        >
                            {process.compute === '' && <option value="">{process.compute_label} (current)</option>}
                            {cluster.presets.map((candidate) => (
                                <option key={candidate.name} value={candidate.name}>
                                    {candidate.label}
                                </option>
                            ))}
                        </Select>
                        {errors?.compute && <p className="mt-1 text-xs text-red-600">{errors.compute}</p>}
                    </section>

                    <section>
                        <div className="flex items-start justify-between gap-4">
                            <div>
                                <h3 className="text-[13px] font-medium text-zinc-900">Scale to zero</h3>
                                <p className="mt-1 text-[13px] text-zinc-500">
                                    Scale this resource to zero when it has no activity for the configured number of
                                    minutes.
                                </p>
                            </div>
                            <Switch
                                checked={scaleToZero}
                                onCheckedChange={setScaleToZero}
                                label="Scale to zero"
                                disabled={cluster.prod}
                                hideLabel
                            />
                        </div>

                        {scaleToZero && (
                            <div className="mt-3 space-y-5 rounded-lg border border-zinc-200 bg-zinc-50 px-4 py-4">
                                <div className="flex items-start justify-between gap-4">
                                    <div>
                                        <p className="text-[13px] font-medium text-zinc-900">Sleep after</p>
                                        <p className="mt-0.5 text-[12px] text-zinc-500">
                                            The amount of time without HTTP requests before your application sleeps.
                                        </p>
                                    </div>
                                    <div className="flex shrink-0 items-center gap-2">
                                        <Input
                                            aria-label="Sleep after minutes"
                                            className="w-24! text-right"
                                            type="number"
                                            min={cluster.minimum_sleep_minutes}
                                            value={sleepAfter}
                                            onChange={(event) => setSleepAfter(event.target.value)}
                                        />
                                        <span className="text-[13px] text-zinc-500">minutes</span>
                                    </div>
                                </div>

                                <div className="border-t border-zinc-200" />

                                <div className="flex items-start justify-between gap-4">
                                    <div>
                                        <p className="text-[13px] font-medium text-zinc-900">Wake up interval</p>
                                        <p className="mt-0.5 text-[12px] text-zinc-500">
                                            Periodically wake up your application to run background processes.
                                        </p>
                                    </div>
                                    <Switch
                                        checked={wakeUp}
                                        onCheckedChange={setWakeUp}
                                        label="Wake up interval"
                                        hideLabel
                                    />
                                </div>

                                {wakeUp && (
                                    <div className="flex items-center justify-end gap-2">
                                        <span className="text-[12px] text-zinc-500">Every</span>
                                        <Input
                                            aria-label="Wake up interval minutes"
                                            className="w-24! text-right"
                                            type="number"
                                            min={1}
                                            value={wakeUpMinutes}
                                            onChange={(event) => setWakeUpMinutes(event.target.value)}
                                        />
                                        <span className="text-[13px] text-zinc-500">minutes</span>
                                    </div>
                                )}
                            </div>
                        )}
                    </section>

                    <section>
                        <div className="flex items-start justify-between gap-4">
                            <div>
                                <h3 className="text-[13px] font-medium text-zinc-900">Scheduler</h3>
                                <p className="mt-1 text-[13px] text-zinc-500">
                                    When enabled, cron-scheduled handlers and jobs run in this environment.
                                    When off, cron-triggered processes are not deployed in this environment.
                                </p>
                            </div>
                            <Switch checked={scheduler} onCheckedChange={setScheduler} label="Scheduler" hideLabel />
                        </div>
                    </section>

                    <section>
                        <div className="flex items-start justify-between gap-4">
                            <div>
                                <h3 className="text-[13px] font-medium text-zinc-900">Background processes</h3>
                                <p className="mt-1 text-[13px] text-zinc-500">
                                    Create processes that run continuously alongside your application.
                                </p>
                            </div>
                            <Button variant="secondary" size="sm" onClick={() => setAdding((open) => !open)}>
                                + New process
                            </Button>
                        </div>

                        <div className="mt-3 overflow-hidden rounded-lg border border-zinc-200">
                            {cluster.processes.filter((candidate) => candidate.type !== 'web').length === 0 &&
                                !adding && (
                                    <p className="px-3.5 py-3 text-[13px] text-zinc-400">
                                        No background processes yet.
                                    </p>
                                )}
                            {cluster.processes
                                .filter((candidate) => candidate.type !== 'web')
                                .map((candidate) => (
                                    <div
                                        key={candidate.name}
                                        className="flex items-center justify-between gap-4 border-b border-zinc-100 px-3.5 py-2.5 last:border-b-0"
                                    >
                                        <span className="flex min-w-0 items-center gap-2">
                                            <span className="truncate text-[13px] font-medium text-zinc-900">
                                                {candidate.name}
                                            </span>
                                            <span className="rounded bg-zinc-100 px-1.5 py-0.5 text-[11px] text-zinc-500">
                                                {candidate.type}
                                            </span>
                                        </span>
                                        <Link
                                            href={settingsHref}
                                            className="text-[12px] font-medium text-blue-600 hover:underline"
                                        >
                                            Edit
                                        </Link>
                                    </div>
                                ))}

                            {adding && (
                                <div className="space-y-3 border-t border-zinc-200 bg-zinc-50 px-3.5 py-3">
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <Field label="Name" htmlFor="process-name">
                                            <Input
                                                id="process-name"
                                                value={newName}
                                                onChange={(event) => setNewName(event.target.value)}
                                                placeholder="queue"
                                            />
                                        </Field>
                                        <Field label="Type" htmlFor="process-type">
                                            <Select
                                                id="process-type"
                                                value={newType}
                                                onChange={(event) => {
                                                    setNewType(event.target.value);
                                                    if (event.target.value === 'worker') {
                                                        setNewTriggerKind('');
                                                    }
                                                }}
                                            >
                                                <option value="worker">Worker</option>
                                                <option value="handler">Handler</option>
                                            </Select>
                                        </Field>
                                    </div>

                                    {newType === 'handler' && (
                                        <div className="grid gap-3 sm:grid-cols-2">
                                            <Field label="Trigger" htmlFor="process-trigger">
                                                <Select
                                                    id="process-trigger"
                                                    value={newTriggerKind}
                                                    onChange={(event) => setNewTriggerKind(event.target.value)}
                                                >
                                                    <option value="">Choose…</option>
                                                    <option value="cron">Cron schedule</option>
                                                    <option value="event">Event type</option>
                                                </Select>
                                            </Field>
                                            <Field label="Value" htmlFor="process-trigger-value">
                                                <Input
                                                    id="process-trigger-value"
                                                    value={newTriggerValue}
                                                    onChange={(event) => setNewTriggerValue(event.target.value)}
                                                    placeholder={
                                                        newTriggerKind === 'cron'
                                                            ? '0 2 * * *'
                                                            : 'com.example.order.created'
                                                    }
                                                />
                                            </Field>
                                        </div>
                                    )}

                                    {(errors?.name || errors?.processes || errors?.trigger_kind) && (
                                        <p className="text-xs text-red-600">
                                            {errors.name ?? errors.processes ?? errors.trigger_kind}
                                        </p>
                                    )}

                                    <div className="flex justify-end gap-2">
                                        <Button variant="secondary" size="sm" onClick={() => setAdding(false)}>
                                            Cancel
                                        </Button>
                                        <Button size="sm" disabled={newName === ''} onClick={addProcess}>
                                            Add process
                                        </Button>
                                    </div>
                                </div>
                            )}
                        </div>
                    </section>
                </div>
            )}

            {tab === 'autoscaling' && (
                <div className="space-y-6">
                    <NumericRow
                        title="Minimum instances"
                        description="The number of instances that stay warm even without traffic."
                        value={min}
                        onChange={setMin}
                    />
                    <NumericRow
                        title="Maximum instances"
                        description="The most instances this process may scale to."
                        value={max}
                        onChange={setMax}
                    />
                    <NumericRow
                        title="Target concurrency"
                        description="The number of concurrent requests each instance should serve before scaling out."
                        value={target}
                        onChange={setTarget}
                    />

                    <p className="rounded-lg border border-zinc-200 bg-zinc-50 px-3.5 py-3 text-[12px] text-zinc-500">
                        {tier === 'prod'
                            ? 'Production keeps at least one instance and never scales to zero.'
                            : tier === 'preview'
                              ? `Preview environments allow at most ${cluster.preview_max_instances} instances.`
                              : 'Set the minimum and maximum equal to disable autoscaling.'}
                    </p>

                    {validation && <p className="text-xs text-red-600">{validation}</p>}
                </div>
            )}

            {tab === 'advanced' && (
                <div className="space-y-6">
                    <p className="rounded-lg border border-zinc-200 bg-zinc-50 px-3.5 py-3 text-[12px] text-zinc-500">
                        These settings are part of the application process and apply to all environments.
                    </p>

                    <Field
                        label="Command"
                        htmlFor="process-command"
                        hint="Leave empty to use the image's default command."
                    >
                        <Input
                            id="process-command"
                            value={command}
                            onChange={(event) => setCommand(event.target.value)}
                            placeholder="python manage.py runserver"
                        />
                    </Field>
                    <Field label="Port" htmlFor="process-port">
                        <Input
                            id="process-port"
                            type="number"
                            min={0}
                            max={65535}
                            value={port}
                            onChange={(event) => setPort(event.target.value)}
                        />
                    </Field>
                    <Field
                        label="Health check path"
                        htmlFor="process-health"
                        hint="The readiness probe calls this path."
                    >
                        <Input
                            id="process-health"
                            value={healthCheck}
                            onChange={(event) => setHealthCheck(event.target.value)}
                            placeholder="/healthz"
                        />
                    </Field>

                    <section>
                        <h3 className="text-[13px] font-medium text-zinc-900">Rendered annotations</h3>
                        <p className="mt-1 text-[12px] text-zinc-500">
                            The Knative Service receives these annotations when the environment renders.
                        </p>
                        <pre className="mt-2 overflow-x-auto rounded-md bg-zinc-900 px-3.5 py-3 font-mono text-[11px] leading-5 text-zinc-100">
                            {previewAnnotations(
                                minInstances,
                                maxInstances,
                                targetConcurrency,
                                scaleToZero,
                                sleepMinutes,
                            ).join('\n')}
                        </pre>
                    </section>
                </div>
            )}
        </Sheet>
    );
}

function NumericRow({
    title,
    description,
    value,
    onChange,
}: {
    title: string;
    description: string;
    value: string;
    onChange: (value: string) => void;
}) {
    return (
        <div className="flex items-start justify-between gap-4">
            <div className="min-w-0 flex-1">
                <p className="text-[13px] font-medium text-zinc-900">{title}</p>
                <p className="mt-0.5 text-[12px] text-zinc-500">{description}</p>
            </div>
            <Input
                aria-label={title}
                className="w-24! shrink-0 text-right"
                type="number"
                min={0}
                value={value}
                onChange={(event) => onChange(event.target.value)}
            />
        </div>
    );
}

function guardrailError(
    tier: string,
    min: number,
    max: number,
    target: number,
    scaleToZero: boolean,
    sleep: number,
    cluster: ClusterSettings,
): string | null {
    if (min < 0 || max < 0 || target < 0) {
        return 'Values cannot be negative.';
    }
    if (tier === 'prod' && min < cluster.prod_min_instances) {
        return `Production environments need at least ${cluster.prod_min_instances} instance.`;
    }
    if (tier === 'preview' && max > cluster.preview_max_instances) {
        return `Preview environments allow at most ${cluster.preview_max_instances} instances.`;
    }
    if (max > 0 && min > max) {
        return 'Minimum instances cannot exceed the maximum.';
    }
    if (scaleToZero && sleep > 0 && sleep < cluster.minimum_sleep_minutes) {
        return `Sleep after must be at least ${cluster.minimum_sleep_minutes} minute(s).`;
    }
    if (tier === 'prod' && scaleToZero) {
        return 'Production environments never scale to zero.';
    }

    return null;
}

function previewAnnotations(min: number, max: number, target: number, scaleToZero: boolean, sleep: number): string[] {
    const lines = [`autoscaling.knative.dev/min-scale: "${min}"`, `autoscaling.knative.dev/max-scale: "${max}"`];
    if (target > 0) {
        lines.push(`autoscaling.knative.dev/target: "${target}"`);
    }
    if (scaleToZero && sleep > 0) {
        lines.push(`autoscaling.knative.dev/scale-to-zero-pod-retention-period: "${sleep}m"`);
    }

    return lines;
}

function formatCost(value: number): string {
    return Number.isInteger(value) ? `$${value}` : `$${value.toFixed(2)}`;
}
