import { useForm, usePoll } from '@inertiajs/react';
import { AlertTriangle, CheckCircle2, Clock3, CloudUpload, Loader2, Play, Terminal, XCircle } from 'lucide-react';
import { useEffect, useMemo, useState } from 'react';
import type { FormEvent, ReactNode } from 'react';

import { CommandOutputPanel } from '../../components/commands/CommandOutput';
import { Button } from '../../components/ui/Button';
import { Input, Select } from '../../components/ui/Form';
import { Sheet } from '../../components/ui/Sheet';
import { cx } from '../../components/ui/cx';
import AppLayout from '../../layouts/AppLayout';
import type {
    ApplicationRef,
    CommandOutput,
    CommandProcess,
    CommandRun,
    CommandEnvironment,
    TenantRef,
} from '../../types';

interface Props {
    tenant: TenantRef;
    application: ApplicationRef & { runtime: string };
    environment: CommandEnvironment;
    commands: CommandRun[];
    processes: CommandProcess[];
    suggestions: string[];
    has_deployment: boolean;
    can: { run: boolean };
}

const finishedStatuses = ['succeeded', 'failed', 'expired'];

export default function Commands({
    tenant,
    application,
    environment,
    commands,
    processes,
    suggestions,
    has_deployment,
    can,
}: Props) {
    const base = `/tenants/${tenant.slug}/apps/${application.slug}/envs/${environment.name}/commands`;
    const [selected, setSelected] = useState<CommandRun | null>(null);
    const unfinished = commands.some((command) => !finishedStatuses.includes(command.status));

    usePoll(2000, { only: ['commands'] }, { autoStart: unfinished });

    return (
        <AppLayout title={`Commands · ${environment.name}`}>
            <div className="mb-8 flex flex-wrap items-start justify-between gap-4">
                <div>
                    <h1 className="text-xl font-semibold tracking-[-0.01em] text-zinc-900">Commands</h1>
                    <p className="mt-1 text-[13px] text-zinc-500">
                        Run one-off commands in {application.name} · {environment.name}'s image.
                    </p>
                </div>
                <p className="pt-1 font-mono text-[11px] text-zinc-400">{environment.namespace}</p>
            </div>

            {!has_deployment ? (
                <DeployFirstState />
            ) : (
                <>
                    <CommandBar base={base} processes={processes} suggestions={suggestions} canRun={can.run} />

                    <div className="mt-8 overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                        {commands.length === 0 ? (
                            <div className="px-6 py-16 text-center">
                                <Terminal className="mx-auto size-6 text-zinc-400" strokeWidth={1.75} />
                                <p className="mt-3 text-[14px] font-medium text-zinc-900">No commands yet</p>
                                <p className="mt-1 text-[13px] text-zinc-500">
                                    Run a command above and its output will appear here.
                                </p>
                            </div>
                        ) : (
                            <table className="w-full border-collapse text-left">
                                <thead>
                                    <tr className="border-b border-zinc-100 text-[11px] tracking-wider text-zinc-400 uppercase">
                                        <th className="w-12 px-4 py-2.5 font-medium">&nbsp;</th>
                                        <th className="px-3 py-2.5 font-medium">Command</th>
                                        <th className="px-3 py-2.5 font-medium">Who</th>
                                        <th className="px-3 py-2.5 font-medium">When</th>
                                        <th className="px-3 py-2.5 font-medium">Duration</th>
                                        <th className="px-4 py-2.5 font-medium">Exit</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {commands.map((command) => (
                                        <tr
                                            key={command.id}
                                            tabIndex={0}
                                            onClick={() => setSelected(command)}
                                            onKeyDown={(event) => {
                                                if (event.key === 'Enter') {
                                                    setSelected(command);
                                                }
                                            }}
                                            className="cursor-pointer border-b border-zinc-50 align-middle last:border-0 hover:bg-zinc-50/70 focus:bg-zinc-50 focus:outline-none"
                                        >
                                            <td className="px-4 py-3">
                                                <StatusIcon status={command.status} />
                                            </td>
                                            <td className="max-w-0 px-3 py-3">
                                                <p className="truncate font-mono text-[12.5px] text-zinc-800">
                                                    {command.command}
                                                </p>
                                                <p className="mt-0.5 text-[11px] text-zinc-400">
                                                    {command.process}
                                                    {command.git_commit && (
                                                        <span className="ml-2">
                                                            commit {command.git_commit.slice(0, 7)}
                                                        </span>
                                                    )}
                                                </p>
                                            </td>
                                            <td className="px-3 py-3 text-[13px] whitespace-nowrap text-zinc-600">
                                                {command.triggered_by_name || '—'}
                                            </td>
                                            <td
                                                className="px-3 py-3 text-[13px] whitespace-nowrap text-zinc-500"
                                                title={new Date(command.created_at).toLocaleString()}
                                            >
                                                {relativeTime(command.created_at)}
                                            </td>
                                            <td className="px-3 py-3 text-[13px] whitespace-nowrap text-zinc-500">
                                                {formatDuration(command.duration_seconds)}
                                            </td>
                                            <td className="px-4 py-3 text-[13px] whitespace-nowrap">
                                                <ExitCode command={command} />
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        )}
                    </div>
                </>
            )}

            <CommandSheet open={selected !== null} command={selected} base={base} onClose={() => setSelected(null)} />
        </AppLayout>
    );
}

function CommandBar({
    base,
    processes,
    suggestions,
    canRun,
}: {
    base: string;
    processes: CommandProcess[];
    suggestions: string[];
    canRun: boolean;
}) {
    const defaultProcess = processes.some((process) => process.name === 'web') ? 'web' : processes[0]?.name || 'web';
    const form = useForm({ command: '', process: defaultProcess });
    const parsed = useMemo(() => parseCommand(form.data.command), [form.data.command]);
    const disabled = !canRun || form.processing || parsed.args.length === 0 || parsed.error !== null;

    function submit(event: FormEvent) {
        event.preventDefault();
        if (disabled) {
            return;
        }
        form.post(base, {
            preserveScroll: true,
            onSuccess: () => form.reset('command'),
        });
    }

    return (
        <div className="rounded-xl border border-zinc-200 bg-white p-4 shadow-sm">
            <form onSubmit={submit} className="flex flex-col gap-3 sm:flex-row">
                <div className="relative min-w-0 flex-1">
                    <span className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 font-mono text-[13px] text-zinc-400">
                        $
                    </span>
                    <Input
                        value={form.data.command}
                        onChange={(event) => form.setData('command', event.target.value)}
                        placeholder="python manage.py migrate"
                        aria-label="Command"
                        invalid={Boolean(form.errors.command) || parsed.error !== null}
                        className="pl-8 font-mono"
                        disabled={!canRun}
                        autoComplete="off"
                        spellCheck={false}
                    />
                </div>

                <div className="w-full sm:w-40">
                    <Select
                        value={form.data.process}
                        onChange={(event) => form.setData('process', event.target.value)}
                        aria-label="Process"
                        disabled={!canRun}
                    >
                        {processes.map((process) => (
                            <option key={process.name} value={process.name}>
                                {process.name} · {process.type}
                            </option>
                        ))}
                    </Select>
                </div>

                <Button type="submit" disabled={disabled} className="sm:w-auto">
                    <Play className="size-4" />
                    Run
                </Button>
            </form>

            <div className="mt-2 min-h-5 text-[12px]">
                {form.errors.command ? (
                    <p className="text-red-600">{form.errors.command}</p>
                ) : parsed.error ? (
                    <p className="text-red-600">{parsed.error}</p>
                ) : parsed.args.length > 0 ? (
                    <p className="font-mono text-zinc-400">
                        args <span className="text-zinc-500">{JSON.stringify(parsed.args)}</span>
                    </p>
                ) : (
                    <p className="text-zinc-400">Arguments are passed straight to the image — there is no shell.</p>
                )}
                {form.errors.process && <p className="mt-1 text-red-600">{form.errors.process}</p>}
            </div>

            {suggestions.length > 0 && (
                <div className="mt-3 flex flex-wrap gap-2 border-t border-zinc-100 pt-3">
                    {suggestions.map((suggestion) => (
                        <button
                            key={suggestion}
                            type="button"
                            disabled={!canRun}
                            onClick={() => form.setData('command', suggestion)}
                            className="max-w-full truncate rounded-full border border-zinc-200 bg-zinc-50 px-2.5 py-1 font-mono text-[11px] text-zinc-600 transition-colors hover:border-zinc-300 hover:bg-zinc-100 hover:text-zinc-900 disabled:opacity-50"
                        >
                            {suggestion}
                        </button>
                    ))}
                </div>
            )}

            {!canRun && (
                <p className="mt-3 text-[12px] text-zinc-500">
                    You do not have permission to run commands in this environment.
                </p>
            )}
        </div>
    );
}

function CommandSheet({
    open,
    command,
    base,
    onClose,
}: {
    open: boolean;
    command: CommandRun | null;
    base: string;
    onClose: () => void;
}) {
    const [output, setOutput] = useState<CommandOutput | null>(null);
    const [loading, setLoading] = useState(false);

    const status = output?.command.status ?? command?.status ?? 'pending';
    const live = !finishedStatuses.includes(status);

    useEffect(() => {
        setOutput(null);
        setLoading(true);
    }, [command?.id]);

    useEffect(() => {
        if (!open || !command) {
            return;
        }

        let cancelled = false;
        async function load() {
            try {
                const response = await fetch(`${base}/${command?.id}`, {
                    headers: { Accept: 'application/json' },
                    credentials: 'same-origin',
                });
                if (!response.ok) {
                    return;
                }
                const data = (await response.json()) as CommandOutput;
                if (!cancelled) {
                    setOutput(data);
                }
            } finally {
                if (!cancelled) {
                    setLoading(false);
                }
            }
        }

        void load();
        if (!live) {
            return () => {
                cancelled = true;
            };
        }

        const timer = window.setInterval(() => {
            void load();
        }, 2000);

        return () => {
            cancelled = true;
            window.clearInterval(timer);
        };
    }, [open, command?.id, live, base]);

    if (!command) {
        return null;
    }

    const run = output?.command ?? command;

    return (
        <Sheet
            open={open}
            onClose={onClose}
            title={
                <span className="flex items-center gap-2">
                    <StatusIcon status={run.status} />
                    <span className="font-mono text-[15px]">{run.command}</span>
                </span>
            }
            description={`Run #${command.id} · ${command.process} process`}
            footer={
                <Button type="button" variant="secondary" onClick={onClose}>
                    Close
                </Button>
            }
        >
            <div className="space-y-6">
                <div>
                    <h3 className="text-[13px] font-medium text-zinc-900">Status</h3>
                    <StatusTimeline run={run} />
                </div>

                <div>
                    <div className="mb-2 flex items-center justify-between gap-3">
                        <h3 className="text-[13px] font-medium text-zinc-900">Output</h3>
                        <p className="truncate font-mono text-[11px] text-zinc-400">{JSON.stringify(run.args)}</p>
                    </div>
                    <CommandOutputPanel output={output} loading={loading} live={live} />
                </div>
            </div>
        </Sheet>
    );
}

function StatusTimeline({ run }: { run: CommandRun }) {
    const status = run.status;
    const finished = finishedStatuses.includes(status);
    const steps = [
        {
            label: 'Queued',
            done: true,
            current: status === 'pending',
            detail: absoluteTime(run.created_at),
        },
        {
            label: 'Committed',
            done: status !== 'pending',
            current: status === 'committed',
            detail: run.git_commit ? `commit ${run.git_commit.slice(0, 7)}` : null,
        },
        {
            label: 'Running',
            done: Boolean(run.started_at) || status === 'running' || finished,
            current: status === 'running',
            detail: run.started_at ? absoluteTime(run.started_at) : null,
        },
        {
            label: status === 'expired' ? 'Expired' : 'Finished',
            done: finished,
            current: false,
            detail: run.finished_at ? absoluteTime(run.finished_at) : status === 'expired' ? 'Never started' : null,
        },
    ];

    return (
        <ol className="mt-4 grid gap-4 sm:grid-cols-4">
            {steps.map((step, index) => (
                <li key={step.label} className="relative">
                    {index < steps.length - 1 && (
                        <span className="absolute top-2 left-5 hidden h-px w-[calc(100%-1rem)] bg-zinc-200 sm:block" />
                    )}
                    <span
                        className={cx(
                            'relative flex size-4 items-center justify-center rounded-full',
                            step.current ? 'bg-blue-600' : step.done ? 'bg-emerald-500' : 'bg-zinc-200',
                        )}
                    >
                        {step.current && <span className="size-1.5 rounded-full bg-white" />}
                    </span>
                    <p
                        className={cx(
                            'mt-2 text-[12px] font-medium',
                            step.done || step.current ? 'text-zinc-800' : 'text-zinc-400',
                        )}
                    >
                        {step.label}
                    </p>
                    {step.detail && <p className="mt-0.5 truncate text-[11px] text-zinc-400">{step.detail}</p>}
                </li>
            ))}
        </ol>
    );
}

function DeployFirstState() {
    return (
        <div className="rounded-xl border border-zinc-200 bg-white px-6 py-20 text-center shadow-sm">
            <div
                className="mx-auto flex max-w-md flex-col items-center rounded-xl px-8 py-12"
                style={{
                    backgroundImage: 'radial-gradient(#d4d4d8 1px, transparent 1px)',
                    backgroundSize: '16px 16px',
                }}
            >
                <CloudUpload className="size-7 text-zinc-400" strokeWidth={1.75} />
                <h2 className="mt-3 text-[15px] font-medium text-zinc-900">
                    Deploy first — commands run in your app's image
                </h2>
                <p className="mt-1 text-[13px] leading-relaxed text-zinc-500">
                    Once a deployment is live, run migrations, reports and other one-off tasks here.
                </p>
            </div>
        </div>
    );
}

function StatusIcon({ status }: { status: string }): ReactNode {
    switch (status) {
        case 'succeeded':
            return <CheckCircle2 className="size-4 text-emerald-500" aria-label="Succeeded" />;
        case 'failed':
            return <XCircle className="size-4 text-red-500" aria-label="Failed" />;
        case 'running':
            return <Loader2 className="size-4 animate-spin text-blue-600" aria-label="Running" />;
        case 'expired':
            return <AlertTriangle className="size-4 text-amber-500" aria-label="Expired" />;
        default:
            return <Clock3 className="size-4 text-zinc-400" aria-label="Queued" />;
    }
}

function ExitCode({ command }: { command: CommandRun }) {
    if (command.exit_code !== null) {
        return (
            <span className={cx('font-mono', command.exit_code === 0 ? 'text-zinc-600' : 'text-red-600')}>
                {command.exit_code}
            </span>
        );
    }

    return <span className="text-zinc-300">—</span>;
}

function parseCommand(line: string): { args: string[]; error: string | null } {
    const args: string[] = [];
    let current = '';
    let started = false;
    let quoted = false;
    let quote = '';
    const chars = Array.from(line);

    for (let index = 0; index < chars.length; index++) {
        const char = chars[index];

        if (quoted) {
            if (quote === "'") {
                if (char === "'") {
                    quoted = false;
                } else {
                    current += char;
                }
                continue;
            }

            if (char === '"') {
                quoted = false;
                continue;
            }
            if (char === '\\') {
                if (index + 1 >= chars.length) {
                    return { args, error: 'Trailing escape at the end of the command.' };
                }
                const next = chars[++index];
                if (['$', '`', '"', '\\', '\n'].includes(next)) {
                    if (next !== '\n') {
                        current += next;
                    }
                    continue;
                }
                current += char;
                continue;
            }
            current += char;
            continue;
        }

        if (char === ' ' || char === '\t' || char === '\n') {
            if (started) {
                args.push(current);
                current = '';
                started = false;
            }
            continue;
        }
        if (char === "'" || char === '"') {
            quoted = true;
            quote = char;
            started = true;
            continue;
        }
        if (char === '\\') {
            if (index + 1 >= chars.length) {
                return { args, error: 'Trailing escape at the end of the command.' };
            }
            const next = chars[++index];
            if (next !== '\n') {
                current += next;
            }
            started = true;
            continue;
        }

        current += char;
        started = true;
    }

    if (quoted) {
        return { args, error: 'Unterminated quote in the command.' };
    }
    if (started) {
        args.push(current);
    }

    return { args, error: null };
}

function formatDuration(seconds: number | null): string {
    if (seconds === null) {
        return '—';
    }
    if (seconds < 60) {
        return seconds < 10 ? `${seconds.toFixed(1)}s` : `${Math.round(seconds)}s`;
    }
    const minutes = Math.floor(seconds / 60);
    const rest = seconds % 60;

    return rest === 0 ? `${minutes}m` : `${minutes}m ${rest}s`;
}

function relativeTime(value: string): string {
    const diff = Math.max(0, Date.now() - new Date(value).getTime());
    const minutes = Math.floor(diff / 60000);
    if (minutes < 1) {
        return 'just now';
    }
    if (minutes < 60) {
        return `${minutes}m ago`;
    }
    const hours = Math.floor(minutes / 60);
    if (hours < 24) {
        return `${hours}h ago`;
    }
    const days = Math.floor(hours / 24);
    if (days < 7) {
        return `${days}d ago`;
    }

    return new Date(value).toLocaleDateString(undefined, { month: 'short', day: 'numeric' });
}

function absoluteTime(value: string): string {
    return new Date(value).toLocaleTimeString(undefined, {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
        hour12: false,
    });
}
