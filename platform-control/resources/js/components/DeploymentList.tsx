import { useState } from 'react';
import { CheckCircle2, ChevronDown, Loader2, MinusCircle, XCircle } from 'lucide-react';

import { cx } from './ui/cx';
import type { Deployment } from '../types';

interface Props {
    deployments: Deployment[];
    emptyMessage?: string;
}

export function DeploymentList({ deployments, emptyMessage = 'No deployments yet' }: Props) {
    const [expanded, setExpanded] = useState<number | null>(null);

    if (deployments.length === 0) {
        return (
            <div className="flex items-center gap-3 px-5 py-4 text-[13px] text-zinc-500">
                <span className="size-2 rounded-full bg-zinc-300" />
                {emptyMessage}
            </div>
        );
    }

    return (
        <div className="divide-y divide-zinc-100">
            {deployments.map((deployment) => {
                const open = expanded === deployment.id;

                return (
                    <div key={deployment.id}>
                        <button
                            type="button"
                            onClick={() => setExpanded(open ? null : deployment.id)}
                            className="flex w-full items-center gap-3 px-5 py-3.5 text-left hover:bg-zinc-50"
                        >
                            <DeploymentIcon status={deployment.status} />
                            <span className="w-32 shrink-0 font-mono text-[12px] text-zinc-700">
                                {deployment.short_digest}
                            </span>
                            <span className="min-w-0 flex-1 truncate text-[13px] text-zinc-700">
                                {deployment.commit_message || deployment.source_ref || deployment.image_repository}
                            </span>
                            <span className="hidden shrink-0 text-[13px] text-zinc-500 md:block">
                                {deploymentSummary(deployment)}
                            </span>
                            <ChevronDown
                                className={cx(
                                    'size-4 shrink-0 text-zinc-400 transition-transform',
                                    open && 'rotate-180',
                                )}
                            />
                        </button>

                        {open && (
                            <div className="grid gap-3 border-t border-zinc-100 bg-zinc-50/60 px-5 py-4 text-[13px] md:grid-cols-2">
                                <Detail label="Status">
                                    <span className="capitalize">{deployment.status}</span>
                                </Detail>
                                <Detail label="Message">{deployment.status_message || '—'}</Detail>
                                <Detail label="Image">
                                    <span className="break-all font-mono text-[11px]">
                                        {deployment.image_repository}@{deployment.image_digest}
                                    </span>
                                </Detail>
                                <Detail label="Git commit">
                                    <span className="font-mono text-[11px]">{deployment.git_commit || '—'}</span>
                                </Detail>
                                <Detail label="Started">{formatTimestamp(deployment.started_at)}</Detail>
                                <Detail label="Finished">
                                    {deployment.finished_at ? formatTimestamp(deployment.finished_at) : '—'}
                                </Detail>
                                {deployment.settings_changed && (
                                    <Detail label="Configuration">
                                        <span className="text-amber-600">Settings changed since this deployment</span>
                                    </Detail>
                                )}
                            </div>
                        )}
                    </div>
                );
            })}
        </div>
    );
}

function DeploymentIcon({ status }: { status: string }) {
    switch (status) {
        case 'live':
            return <CheckCircle2 className="size-4 shrink-0 text-emerald-500" />;
        case 'failed':
            return <XCircle className="size-4 shrink-0 text-red-500" />;
        case 'superseded':
            return <MinusCircle className="size-4 shrink-0 text-zinc-400" />;
        default:
            return <Loader2 className="size-4 shrink-0 animate-spin text-blue-500" />;
    }
}

function Detail({ label, children }: { label: string; children: React.ReactNode }) {
    return (
        <div>
            <div className="text-[11px] font-medium tracking-wide text-zinc-400 uppercase">{label}</div>
            <div className="mt-0.5 text-zinc-700">{children}</div>
        </div>
    );
}

function deploymentSummary(deployment: Deployment): string {
    const verb =
        deployment.status === 'failed'
            ? 'Failed deploy'
            : deployment.status === 'superseded'
              ? 'Superseded deploy'
              : 'Deployed';
    const branch = deployment.branch ? ` from ${deployment.branch}` : '';
    const author = deployment.triggered_by_name ? ` by ${deployment.triggered_by_name}` : '';

    return `${verb}${branch} ${relativeTime(deployment.created_at)}${author}`;
}

function relativeTime(value: string): string {
    const seconds = Math.round((new Date(value).getTime() - Date.now()) / 1000);
    const formatter = new Intl.RelativeTimeFormat('en', { numeric: 'auto' });
    const units: [Intl.RelativeTimeFormatUnit, number][] = [
        ['year', 31536000],
        ['month', 2592000],
        ['week', 604800],
        ['day', 86400],
        ['hour', 3600],
        ['minute', 60],
    ];

    for (const [unit, size] of units) {
        if (Math.abs(seconds) >= size) {
            return formatter.format(Math.round(seconds / size), unit);
        }
    }

    return 'just now';
}

function formatTimestamp(value: string): string {
    return new Date(value).toLocaleString(undefined, {
        month: 'short',
        day: 'numeric',
        hour: 'numeric',
        minute: '2-digit',
    });
}
