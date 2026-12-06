import { Link, router } from '@inertiajs/react';
import {
    ArrowUpDown,
    Bell,
    CheckCircle2,
    GitPullRequest,
    Loader2,
    MinusCircle,
    MoreHorizontal,
    Search,
    XCircle,
} from 'lucide-react';
import { useState } from 'react';

import { Avatar } from '../../components/ui/Avatar';
import { Badge } from '../../components/ui/Badge';
import { Dropdown, DropdownLink } from '../../components/ui/Dropdown';
import AppLayout from '../../layouts/AppLayout';
import type { Deployment, MonitoringPoint } from '../../types';

interface Tenant {
    slug: string;
    name: string;
    description: string | null;
}

interface EnvironmentRequests {
    requests: number;
    errors: number;
    error_rate: number;
    points: MonitoringPoint[];
}

interface OverviewEnvironment {
    application_slug: string;
    application_name: string;
    application_runtime: string;
    name: string;
    tier: string;
    status: string;
    url: string | null;
    namespace: string;
    requests: EnvironmentRequests | null;
    deployment: Deployment | null;
}

interface Alert {
    severity: string;
    title: string;
    environment: string;
    since: string;
}

interface Props {
    tenant: Tenant;
    roles: string[];
    environments: OverviewEnvironment[];
    alerts: Alert[];
    alerts_error?: string;
    metrics_error: string;
    can: { manageApplications: boolean };
}

type Sort = 'latest' | 'environments';

export default function Overview({ tenant, environments, alerts, alerts_error = '', metrics_error, can }: Props) {
    const [search, setSearch] = useState('');
    const [sort, setSort] = useState<Sort>('latest');

    const query = search.trim().toLowerCase();
    const filtered = environments.filter((environment) => {
        if (query === '') {
            return true;
        }

        return [environment.application_name, environment.name, environment.url ?? '', environment.namespace]
            .join(' ')
            .toLowerCase()
            .includes(query);
    });

    const sorted = [...filtered].sort((a, b) => {
        const byName = label(a).localeCompare(label(b));

        if (sort === 'environments') {
            return byName;
        }

        const aTime = a.deployment ? Date.parse(a.deployment.created_at) : 0;
        const bTime = b.deployment ? Date.parse(b.deployment.created_at) : 0;

        return bTime - aTime || byName;
    });

    const previews = environments.filter(
        (environment) => environment.tier === 'preview' || environment.name.startsWith('pr-'),
    );

    return (
        <AppLayout title={tenant.name}>
            <div className="mb-6 flex flex-wrap items-center justify-between gap-4">
                <div className="flex min-w-0 items-center gap-3">
                    <Avatar letter={tenant.name} tone="violet" />
                    <h1 className="truncate text-xl font-medium tracking-[-0.01em] text-zinc-900">{tenant.name}</h1>
                </div>

                <div className="flex flex-wrap items-center gap-3">
                    <div className="flex h-9 w-full items-center gap-2 rounded-md border border-zinc-300 bg-white px-3 text-zinc-400 focus-within:border-zinc-400 sm:w-64">
                        <Search className="size-4 shrink-0" />
                        <input
                            value={search}
                            onChange={(event) => setSearch(event.target.value)}
                            placeholder="Search environments"
                            aria-label="Search environments"
                            className="min-w-0 flex-1 bg-transparent text-[13px] text-zinc-900 placeholder:text-zinc-400 focus:outline-none"
                        />
                    </div>

                    {can.manageApplications && (
                        <Link
                            href={`/tenants/${tenant.slug}/apps/create`}
                            className="inline-flex h-9 items-center rounded-md bg-zinc-900 px-3.5 text-[13px] font-medium text-white shadow-sm hover:bg-zinc-800"
                        >
                            + New application
                        </Link>
                    )}
                </div>
            </div>

            <div className="rounded-xl border border-zinc-200 bg-white shadow-sm">
                <table className="w-full border-collapse text-left">
                    <thead>
                        <tr className="border-b border-zinc-200">
                            <th className="px-5 py-3 text-left">
                                <button
                                    type="button"
                                    onClick={() => setSort('environments')}
                                    className="inline-flex items-center gap-1.5 text-[12px] font-medium text-zinc-500 hover:text-zinc-900"
                                >
                                    Environments
                                    <ArrowUpDown
                                        className={sort === 'environments' ? 'size-3.5 text-zinc-900' : 'size-3.5'}
                                    />
                                </button>
                            </th>
                            <th className="w-52 px-5 py-3 text-left text-[12px] font-medium text-zinc-500">
                                Requests (10h)
                            </th>
                            <th className="px-5 py-3 text-left">
                                <button
                                    type="button"
                                    onClick={() => setSort('latest')}
                                    className="inline-flex items-center gap-1.5 text-[12px] font-medium text-zinc-500 hover:text-zinc-900"
                                >
                                    Latest deployment
                                    <ArrowUpDown
                                        className={sort === 'latest' ? 'size-3.5 text-zinc-900' : 'size-3.5'}
                                    />
                                </button>
                            </th>
                            <th className="w-12 px-3 py-3" />
                        </tr>
                    </thead>
                    <tbody>
                        {sorted.map((environment) => {
                            const href = environmentHref(tenant.slug, environment);

                            return (
                                <tr
                                    key={environment.namespace}
                                    tabIndex={0}
                                    onClick={(event) => {
                                        if ((event.target as HTMLElement).closest('a, button, summary')) {
                                            return;
                                        }
                                        router.visit(href);
                                    }}
                                    onKeyDown={(event) => {
                                        if (
                                            event.key === 'Enter' &&
                                            !(event.target as HTMLElement).closest('a, button, summary')
                                        ) {
                                            router.visit(href);
                                        }
                                    }}
                                    className="cursor-pointer border-b border-zinc-100 last:border-0 hover:bg-zinc-50 focus-visible:bg-zinc-50 focus-visible:outline-none"
                                >
                                    <td className="px-5 py-3.5">
                                        <div className="flex min-w-0 items-center gap-3">
                                            <Avatar letter={environment.application_name} tone="blue" />
                                            <div className="min-w-0">
                                                <p className="truncate text-[13px]">
                                                    <span className="font-medium text-zinc-900">
                                                        {environment.application_name}
                                                    </span>
                                                    <span className="text-zinc-400"> · </span>
                                                    <span className="text-zinc-500">{environment.name}</span>
                                                </p>
                                                <p className="mt-0.5 truncate text-[12px] text-zinc-500">
                                                    {environment.url ?? 'No domain yet'}
                                                </p>
                                            </div>
                                        </div>
                                    </td>

                                    <td className="px-5 py-3.5">
                                        {environment.requests ? (
                                            <div className="flex items-center gap-3">
                                                <div>
                                                    <p className="text-[13px] text-zinc-900">
                                                        {formatRequests(environment.requests.requests)}
                                                    </p>
                                                    <p className="text-[12px] text-zinc-500">
                                                        {formatErrorRate(environment.requests.error_rate)}
                                                    </p>
                                                </div>
                                                <Sparkline points={environment.requests.points} />
                                            </div>
                                        ) : (
                                            <span className="text-[13px] text-zinc-400">—</span>
                                        )}
                                    </td>

                                    <td className="px-5 py-3.5">
                                        {environment.deployment ? (
                                            <div className="flex min-w-0 items-start gap-2.5">
                                                <DeploymentIcon status={environment.deployment.status} />
                                                <div className="min-w-0">
                                                    <p className="truncate text-[13px] text-zinc-900">
                                                        {environment.deployment.commit_message ||
                                                            `Deploy ${environment.deployment.short_digest}`}
                                                    </p>
                                                    <p className="mt-0.5 truncate text-[12px] text-zinc-500">
                                                        {deploymentMeta(environment.deployment)}
                                                    </p>
                                                </div>
                                            </div>
                                        ) : (
                                            <span className="text-[13px] text-zinc-500">No deployment yet</span>
                                        )}
                                    </td>

                                    <td className="px-3 py-3.5 text-right">
                                        <Dropdown
                                            align="right"
                                            chevron={false}
                                            label={
                                                <span className="flex size-7 items-center justify-center rounded-md text-zinc-500 hover:bg-zinc-100 hover:text-zinc-900">
                                                    <MoreHorizontal className="size-4" />
                                                </span>
                                            }
                                        >
                                            <DropdownLink href={href}>Open environment</DropdownLink>
                                            <DropdownLink href={`${href}/monitoring`}>Monitoring</DropdownLink>
                                            <DropdownLink href={`${href}/deployments`}>Deployments</DropdownLink>
                                        </Dropdown>
                                    </td>
                                </tr>
                            );
                        })}

                        {sorted.length === 0 && (
                            <tr>
                                <td colSpan={4} className="px-5 py-10 text-center text-[13px] text-zinc-500">
                                    {environments.length === 0
                                        ? 'No environments yet — create an application and add an environment.'
                                        : 'No environments match your search.'}
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>

            {metrics_error !== '' && (
                <p className="mt-2 text-[12px] text-zinc-400" title={metrics_error}>
                    Live request metrics are unavailable right now.
                </p>
            )}

            <div className="mt-4 grid gap-4 md:grid-cols-2">
                <section className="rounded-xl border border-zinc-200 bg-white p-5 shadow-sm">
                    <h2 className="text-[13px] font-medium text-zinc-900">Alerts</h2>

                    {alerts.length === 0 ? (
                        <div className="bg-dots mt-3 rounded-lg px-4 py-9 text-center">
                            <Bell className="mx-auto size-5 text-zinc-400" />
                            <p className="mt-3 text-[13px] font-medium text-zinc-900">No active alerts</p>
                            <p className="mt-1 text-[12px] text-zinc-500">
                                Your environments and resources are all running normally.
                            </p>
                        </div>
                    ) : (
                        <ul className="mt-3 divide-y divide-zinc-100">
                            {alerts.map((alert, index) => (
                                <li key={index} className="flex items-start gap-2.5 py-2.5 first:pt-0 last:pb-0">
                                    <span className={severityDot(alert.severity)} />
                                    <div className="min-w-0">
                                        <p className="truncate text-[13px] text-zinc-900">{alert.title}</p>
                                        <p className="truncate text-[12px] text-zinc-500">
                                            {alert.environment} · {relativeTime(alert.since)}
                                        </p>
                                    </div>
                                </li>
                            ))}
                        </ul>
                    )}

                    {alerts_error !== '' && (
                        <p className="mt-3 text-[12px] text-zinc-400" title={alerts_error}>
                            Active alerts are unavailable right now.
                        </p>
                    )}
                </section>

                <section className="rounded-xl border border-zinc-200 bg-white p-5 shadow-sm">
                    <h2 className="text-[13px] font-medium text-zinc-900">Active previews</h2>

                    {previews.length === 0 ? (
                        <div className="bg-dots mt-3 rounded-lg px-4 py-9 text-center">
                            <GitPullRequest className="mx-auto size-5 text-zinc-400" />
                            <p className="mt-3 text-[13px] font-medium text-zinc-900">No active previews</p>
                            <p className="mt-1 text-[12px] text-zinc-500">A live environment for every pull request.</p>
                            <a
                                href="https://github.com/devSarry/dev-platform/blob/main/docs/plan.md#phase-7--preview-environments"
                                target="_blank"
                                rel="noreferrer"
                                className="mt-2 inline-block text-[12px] font-medium text-blue-600 hover:text-blue-700"
                            >
                                Learn more
                            </a>
                        </div>
                    ) : (
                        <ul className="mt-3 divide-y divide-zinc-100">
                            {previews.map((preview) => (
                                <li key={preview.namespace}>
                                    <Link
                                        href={environmentHref(tenant.slug, preview)}
                                        className="flex items-center justify-between gap-3 py-2.5 first:pt-0 last:pb-0"
                                    >
                                        <div className="flex min-w-0 items-center gap-2">
                                            <Badge tone="neutral">{preview.tier}</Badge>
                                            <span className="truncate text-[13px] text-zinc-700">
                                                {preview.application_name} · {preview.name}
                                            </span>
                                        </div>
                                        <span className="max-w-56 truncate text-[12px] text-zinc-500">
                                            {preview.url ?? 'No domain yet'}
                                        </span>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    )}
                </section>
            </div>
        </AppLayout>
    );
}

function environmentHref(tenantSlug: string, environment: OverviewEnvironment): string {
    return `/tenants/${tenantSlug}/apps/${environment.application_slug}/envs/${environment.name}`;
}

function label(environment: OverviewEnvironment): string {
    return `${environment.application_name} · ${environment.name}`;
}

function formatRequests(requests: number): string {
    return new Intl.NumberFormat().format(Math.round(requests));
}

function formatErrorRate(rate: number): string {
    const value = rate > 0 && rate < 1 ? rate.toFixed(1) : Math.round(rate).toString();

    return `${value}% errors`;
}

function severityDot(severity: string): string {
    switch (severity) {
        case 'critical':
        case 'error':
            return 'mt-1 size-2 shrink-0 rounded-full bg-red-500';
        case 'warning':
            return 'mt-1 size-2 shrink-0 rounded-full bg-amber-500';
        default:
            return 'mt-1 size-2 shrink-0 rounded-full bg-zinc-400';
    }
}

function Sparkline({ points }: { points: MonitoringPoint[] }) {
    const width = 72;
    const height = 18;

    if (points.length < 2) {
        return <div className="h-[18px] w-[72px]" aria-hidden="true" />;
    }

    const max = Math.max(...points.map((point) => point.value), 1);
    const step = width / (points.length - 1);
    const coordinates = points
        .map((point, index) => `${(index * step).toFixed(1)},${(height - (point.value / max) * height).toFixed(1)}`)
        .join(' ');

    return (
        <svg
            width={width}
            height={height}
            viewBox={`0 0 ${width} ${height}`}
            className="shrink-0 text-zinc-300"
            aria-hidden="true"
        >
            <polyline
                points={coordinates}
                fill="none"
                stroke="currentColor"
                strokeWidth={1.5}
                strokeLinecap="round"
                strokeLinejoin="round"
            />
        </svg>
    );
}

function DeploymentIcon({ status }: { status: string }) {
    switch (status) {
        case 'live':
            return <CheckCircle2 className="mt-0.5 size-4 shrink-0 text-emerald-500" />;
        case 'failed':
            return <XCircle className="mt-0.5 size-4 shrink-0 text-red-500" />;
        case 'superseded':
            return <MinusCircle className="mt-0.5 size-4 shrink-0 text-zinc-400" />;
        default:
            return <Loader2 className="mt-0.5 size-4 shrink-0 animate-spin text-blue-500" />;
    }
}

function deploymentMeta(deployment: Deployment): string {
    const time = relativeTime(deployment.created_at);
    const lead = [deployment.branch, time].filter(Boolean).join(' · ');

    return deployment.triggered_by_name ? `${lead} by ${deployment.triggered_by_name}` : lead;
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
