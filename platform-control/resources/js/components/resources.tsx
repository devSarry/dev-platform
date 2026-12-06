import { ChevronDown, Database, HardDrive, LayoutGrid, Mail, Package, type LucideIcon } from 'lucide-react';
import type { ReactNode } from 'react';

import type { EnvironmentResource } from '../types';
import { StatusDot } from './ui/StatusDot';
import { cx } from './ui/cx';

interface ResourceKindMeta {
    kind: string;
    title: string;
    subtitle: string;
    Icon: LucideIcon;
}

export const RESOURCE_KINDS: ResourceKindMeta[] = [
    { kind: 'database', title: 'Database', subtitle: 'Create or connect a database', Icon: Database },
    { kind: 'cache', title: 'Cache', subtitle: 'Create or connect a cache', Icon: HardDrive },
    { kind: 'bucket', title: 'Bucket', subtitle: 'Create or connect object storage', Icon: Package },
    { kind: 'email', title: 'Email', subtitle: 'Connect an SMTP relay to send emails', Icon: Mail },
];

export function resourceMeta(kind: string): ResourceKindMeta {
    return (
        RESOURCE_KINDS.find((meta) => meta.kind === kind) ?? {
            kind,
            title: kind,
            subtitle: '',
            Icon: LayoutGrid,
        }
    );
}

export function ResourceIcon({ kind, className }: { kind: string; className?: string }) {
    const { Icon } = resourceMeta(kind);

    return <Icon className={className} />;
}

export function resourceStatusLabel(status: string): string {
    switch (status) {
        case 'ready':
            return 'Ready';
        case 'failed':
            return 'Failed';
        case 'detaching':
            return 'Detaching';
        case 'provisioning':
            return 'Provisioning';
        default:
            return 'Pending';
    }
}

export function ResourceStatus({ resource }: { resource: Pick<EnvironmentResource, 'status' | 'error'> }) {
    const label = resourceStatusLabel(resource.status);
    const title = resource.status === 'failed' && resource.error ? resource.error : undefined;

    return (
        <span title={title}>
            <StatusDot status={resource.status} label={label} />
        </span>
    );
}

export function resourceSummaryLine(resource: Pick<EnvironmentResource, 'kind' | 'summary'>): string {
    const summary = resource.summary ?? {};

    switch (resource.kind) {
        case 'database':
            return [summary.Engine ?? 'Postgres', summary.Database].filter(Boolean).join(' · ');
        case 'cache':
            return [summary.Engine ?? 'Valkey', summary.Prefix].filter(Boolean).join(' · ');
        case 'bucket':
            return [summary.Bucket, summary.Endpoint].filter(Boolean).join(' · ');
        case 'email':
            return [summary.Provider, summary.From].filter(Boolean).join(' · ');
        default:
            return '';
    }
}

export interface ResourceDetailRow {
    label: string;
    value: string;
}

export function resourceDetailRows(resource: Pick<EnvironmentResource, 'kind' | 'summary'>): ResourceDetailRow[] {
    const summary = resource.summary ?? {};
    const rows: ResourceDetailRow[] = [];

    switch (resource.kind) {
        case 'database':
            rows.push(
                { label: 'Type', value: summary.Engine ?? 'Postgres 17' },
                { label: 'Database', value: summary.Database ?? '—' },
                { label: 'Host', value: summary.Host ?? '—' },
                { label: 'Username', value: summary.Username ?? '—' },
            );
            break;
        case 'cache':
            rows.push(
                { label: 'Type', value: summary.Engine ?? 'Valkey 8' },
                { label: 'Prefix', value: summary.Prefix ?? '—' },
                { label: 'Host', value: summary.Host ?? '—' },
                { label: 'Username', value: summary.Username ?? '—' },
            );
            break;
        case 'bucket':
            rows.push(
                { label: 'Name', value: summary.Bucket ?? '—' },
                { label: 'Endpoint', value: summary.Endpoint ?? '—' },
                { label: 'Provider', value: summary.Provider ?? '—' },
            );
            break;
        case 'email':
            rows.push(
                { label: 'Relay', value: summary.Provider ?? '—' },
                { label: 'SMTP host', value: summary.Host ?? '—' },
                { label: 'From address', value: summary.From ?? '—' },
            );
            break;
    }

    return rows;
}

export function AddResourceCard({ available, onAdd }: { available: string[]; onAdd: (kind: string) => void }) {
    if (RESOURCE_KINDS.every((meta) => !available.includes(meta.kind))) {
        return null;
    }

    return (
        <AddResourcePicker
            available={available}
            onAdd={onAdd}
            trigger={
                <span className="flex w-full items-center gap-3 rounded-lg border border-zinc-200 bg-white p-3 text-left shadow-sm transition-colors hover:border-zinc-300">
                    <span className="flex size-8 shrink-0 items-center justify-center rounded-md bg-zinc-100 text-zinc-600">
                        <LayoutGrid className="size-4" />
                    </span>
                    <span className="min-w-0 flex-1">
                        <span className="block text-[13px] font-medium text-zinc-900">Add resource</span>
                        <span className="block truncate text-[12px] text-zinc-500">
                            Database, cache, bucket, email…
                        </span>
                    </span>
                    <ChevronDown className="size-4 shrink-0 text-zinc-400 transition-transform group-open:rotate-180" />
                </span>
            }
        />
    );
}

export function AddResourcePicker({
    available,
    onAdd,
    trigger,
    align = 'left',
}: {
    available: string[];
    onAdd: (kind: string) => void;
    trigger: ReactNode;
    align?: 'left' | 'right';
}) {
    const kinds = RESOURCE_KINDS.filter((meta) => available.includes(meta.kind));
    if (kinds.length === 0) {
        return null;
    }

    return (
        <details className="group relative block">
            <summary className="block cursor-pointer list-none [&::-webkit-details-marker]:hidden">{trigger}</summary>

            <div
                className={cx(
                    'absolute top-full z-30 mt-2 w-72 overflow-hidden rounded-lg bg-zinc-900 p-1 text-white shadow-xl',
                    align === 'right' ? 'right-0' : 'left-0',
                )}
            >
                {kinds.map(({ kind, title, subtitle, Icon }) => (
                    <button
                        key={kind}
                        type="button"
                        onClick={(event) => {
                            event.currentTarget.closest('details')?.removeAttribute('open');
                            onAdd(kind);
                        }}
                        className="flex w-full items-start gap-3 rounded-md px-2.5 py-2 text-left transition-colors hover:bg-zinc-800"
                    >
                        <Icon className="mt-0.5 size-4 shrink-0 text-zinc-300" />
                        <span className="min-w-0">
                            <span className="block text-[13px] font-medium text-white">{title}</span>
                            <span className="mt-0.5 block text-[12px] leading-snug text-zinc-400">{subtitle}</span>
                        </span>
                    </button>
                ))}
            </div>
        </details>
    );
}
