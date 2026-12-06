import type { ReactNode } from 'react';

import { cx } from '../ui/cx';

import type { MonitoringPoint, MonitoringSeries } from '../../types';

export const chartColors = {
    blue: '#2563eb',
    emerald: '#10b981',
    amber: '#f59e0b',
    red: '#ef4444',
    violet: '#8b5cf6',
    zinc: '#a1a1aa',
    grid: '#f1f1f5',
};

export function ChartCard({
    title,
    value,
    hint,
    className,
    children,
}: {
    title: string;
    value?: ReactNode;
    hint?: ReactNode;
    className?: string;
    children: ReactNode;
}) {
    return (
        <div className={cx('overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm', className)}>
            <div className="flex items-start justify-between gap-3 px-5 pt-4">
                <div>
                    <p className="text-[13px] font-medium text-zinc-600">{title}</p>
                    {value !== undefined && (
                        <p className="mt-1 text-[28px] leading-none font-medium tracking-[-0.02em] text-zinc-900">
                            {value}
                        </p>
                    )}
                </div>
                {hint && <div className="pt-0.5 text-[11px] text-zinc-400">{hint}</div>}
            </div>
            <div className="px-2 pt-2 pb-3">{children}</div>
        </div>
    );
}

export function ChartEmpty({ children = 'No data in this window' }: { children?: ReactNode }) {
    return <div className="flex h-56 items-center justify-center text-[13px] text-zinc-400">{children}</div>;
}

export function formatCompact(value: number): string {
    if (!Number.isFinite(value)) {
        return '0';
    }
    if (Math.abs(value) >= 1_000_000) {
        return `${trim(value / 1_000_000)}M`;
    }
    if (Math.abs(value) >= 1_000) {
        return `${trim(value / 1_000)}k`;
    }
    if (Math.abs(value) >= 10 || Number.isInteger(value)) {
        return Math.round(value).toLocaleString();
    }

    return trim(value);
}

export function formatRate(value: number): string {
    if (!Number.isFinite(value) || value === 0) {
        return '0';
    }
    if (Math.abs(value) < 0.01) {
        return value.toFixed(3);
    }
    if (Math.abs(value) < 10) {
        return trim(value);
    }

    return formatCompact(value);
}

export function formatLatency(seconds: number): string {
    if (!Number.isFinite(seconds) || seconds <= 0) {
        return '—';
    }
    if (seconds < 1) {
        return `${Math.round(seconds * 1000)}ms`;
    }

    return `${trim(seconds)}s`;
}

export function formatPercent(value: number): string {
    if (!Number.isFinite(value)) {
        return '0%';
    }
    if (value > 0 && value < 0.1) {
        return '<0.1%';
    }

    return `${value.toFixed(value >= 10 ? 0 : 1)}%`;
}

export function formatCores(value: number): string {
    if (!Number.isFinite(value) || value <= 0) {
        return '0';
    }
    if (value < 1) {
        return `${trim(value * 1000)}m`;
    }

    return `${trim(value)}`;
}

export function formatBytes(value: number): string {
    if (!Number.isFinite(value) || value <= 0) {
        return '0 MiB';
    }
    if (value >= 1024 ** 3) {
        return `${trim(value / 1024 ** 3)} GiB`;
    }
    if (value >= 1024 ** 2) {
        const mib = value / 1024 ** 2;
        return mib >= 100 ? `${Math.round(mib)} MiB` : `${trim(mib)} MiB`;
    }

    return `${Math.round(value / 1024)} KiB`;
}

export function parseCPU(value: string): number {
    if (!value) {
        return 0;
    }
    if (value.endsWith('m')) {
        return Number.parseFloat(value.slice(0, -1)) / 1000;
    }

    return Number.parseFloat(value) || 0;
}

export function parseMemory(value: string): number {
    if (!value) {
        return 0;
    }
    const units: Record<string, number> = { Ki: 1024, Mi: 1024 ** 2, Gi: 1024 ** 3 };
    const match = value.match(/^([\d.]+)([KMGT]i)?$/);
    if (!match) {
        return 0;
    }

    return Number.parseFloat(match[1]) * (units[match[2] ?? ''] ?? 1);
}

export function mergePoints(series: Record<string, MonitoringPoint[]>): Record<string, number>[] {
    const rows = new Map<number, Record<string, number>>();
    for (const [name, points] of Object.entries(series)) {
        for (const point of points) {
            const time = Date.parse(point.time);
            if (Number.isNaN(time)) {
                continue;
            }
            const row = rows.get(time) ?? { t: time };
            row[name] = point.value;
            rows.set(time, row);
        }
    }

    return [...rows.values()].sort((left, right) => left.t - right.t);
}

export function seriesPoints(series: MonitoringSeries[]): Record<string, MonitoringPoint[]> {
    return Object.fromEntries(series.map((item) => [item.name, item.points]));
}

export function timeTick(value: number, span: string): string {
    const date = new Date(value);
    if (span === '7d' || span === '24h') {
        return date.toLocaleDateString(undefined, { month: 'short', day: 'numeric' });
    }

    return date.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit', hour12: false });
}

export function timeTooltip(value: number): string {
    return new Date(value).toLocaleString(undefined, {
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
        hour12: false,
    });
}

function trim(value: number): string {
    return Number.parseFloat(value.toFixed(2)).toString();
}
