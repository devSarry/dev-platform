import { Link, router, usePoll } from '@inertiajs/react';
import { cx } from '../../components/ui/cx';
import { AlertsView } from '../../components/monitoring/AlertsView';
import { LogsView } from '../../components/monitoring/LogsView';
import { MetricsView } from '../../components/monitoring/MetricsView';
import { MonitoringEmptyState } from '../../components/monitoring/MonitoringEmptyState';
import { OverviewView } from '../../components/monitoring/OverviewView';
import { RangePicker } from '../../components/monitoring/RangePicker';
import { RequestsView } from '../../components/monitoring/RequestsView';
import AppLayout from '../../layouts/AppLayout';

import type {
    ActiveAlert,
    AlertRuleSummary,
    ApplicationRef,
    LogLine,
    MonitoringEnvironment,
    MonitoringFilters,
    MonitoringOverview,
    MonitoringProcess,
    RangeOption,
    RequestBreakdown,
    TenantRef,
} from '../../types';

type View = 'overview' | 'requests' | 'metrics' | 'logs' | 'alerts';

interface Props {
    tenant: TenantRef;
    application: ApplicationRef & { runtime: string };
    environment: MonitoringEnvironment;
    view: View;
    range: RangeOption;
    ranges: RangeOption[];
    has_data: boolean;
    processes: MonitoringProcess[];
    filters: MonitoringFilters;
    monitoring_error: string;
    overview?: MonitoringOverview;
    breakdown?: RequestBreakdown;
    logs?: LogLine[];
    alerts?: ActiveAlert[];
    rules?: AlertRuleSummary[];
    alerts_error?: string;
}

const views: { view: View; label: string; path: string }[] = [
    { view: 'overview', label: 'Overview', path: '' },
    { view: 'requests', label: 'Requests', path: '/requests' },
    { view: 'metrics', label: 'Metrics', path: '/metrics' },
    { view: 'logs', label: 'Logs', path: '/logs' },
    { view: 'alerts', label: 'Alerts', path: '/alerts' },
];

export default function Monitoring({
    tenant,
    application,
    environment,
    view,
    range,
    ranges,
    has_data,
    processes,
    filters,
    monitoring_error,
    overview,
    breakdown,
    logs = [],
    alerts = [],
    rules = [],
    alerts_error = '',
}: Props) {
    const base = `/tenants/${tenant.slug}/apps/${application.slug}/envs/${environment.name}/monitoring`;
    const polled = view === 'overview' || view === 'metrics' ? ['overview'] : ['breakdown'];

    usePoll(30000, { only: polled }, { autoStart: has_data && view !== 'logs' });

    function changeRange(value: string) {
        router.get(
            `${base}${views.find((item) => item.view === view)?.path ?? ''}`,
            { range: value },
            { preserveState: view !== 'logs', preserveScroll: true },
        );
    }

    return (
        <AppLayout title={`Monitoring · ${environment.name}`}>
            <div className="grid gap-10 lg:grid-cols-[190px_minmax(0,1fr)]">
                <aside>
                    <h1 className="px-3 text-[15px] font-semibold tracking-[-0.01em] text-zinc-900">Monitoring</h1>
                    <nav className="mt-3 space-y-0.5">
                        {views.map((item) => (
                            <Link
                                key={item.view}
                                href={`${base}${item.path}?range=${range.value}`}
                                className={cx(
                                    'flex h-9 items-center rounded-md px-3 text-[13px] transition-colors',
                                    item.view === view
                                        ? 'bg-zinc-100 font-medium text-zinc-900'
                                        : 'text-zinc-600 hover:bg-zinc-50 hover:text-zinc-900',
                                )}
                            >
                                {item.label}
                            </Link>
                        ))}
                    </nav>
                </aside>

                <section className="min-w-0">
                    {has_data && (
                        <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                            <div className="min-w-0">
                                <p className="truncate font-mono text-[12px] text-zinc-500">{environment.namespace}</p>
                            </div>
                            <div className="flex items-center gap-3">
                                {view !== 'logs' && (
                                    <span className="hidden text-[11px] text-zinc-400 sm:inline">Auto-refresh 30s</span>
                                )}
                                <RangePicker ranges={ranges} value={range.value} onChange={changeRange} />
                            </div>
                        </div>
                    )}

                    {!has_data && view !== 'alerts' ? (
                        <MonitoringEmptyState />
                    ) : (
                        <>
                            {monitoring_error && (
                                <div className="mb-4 rounded-lg border border-amber-200 bg-amber-50 px-4 py-2.5 text-[13px] text-amber-800">
                                    <p className="font-medium">Monitoring is temporarily unavailable.</p>
                                    <p className="mt-0.5 font-mono text-[11px] break-all text-amber-700">
                                        {monitoring_error}
                                    </p>
                                </div>
                            )}

                            {view === 'overview' &&
                                (overview ? <OverviewView overview={overview} span={range.value} /> : <MissingData />)}

                            {view === 'requests' &&
                                (breakdown ? (
                                    <RequestsView breakdown={breakdown} span={range.value} />
                                ) : (
                                    <MissingData />
                                ))}

                            {view === 'metrics' &&
                                (overview ? (
                                    <MetricsView overview={overview} processes={processes} span={range.value} />
                                ) : (
                                    <MissingData />
                                ))}

                            {view === 'logs' && (
                                <LogsView
                                    logs={logs}
                                    processes={processes}
                                    filters={filters}
                                    range={range}
                                    span={range.value}
                                />
                            )}

                            {view === 'alerts' && (
                                <AlertsView
                                    alerts={alerts}
                                    rules={rules}
                                    error={alerts_error}
                                    tenant={tenant}
                                    applicationSlug={application.slug}
                                    environment={environment.name}
                                />
                            )}
                        </>
                    )}
                </section>
            </div>
        </AppLayout>
    );
}

function MissingData() {
    return (
        <div className="rounded-xl border border-zinc-200 bg-white px-6 py-16 text-center shadow-sm">
            <p className="text-[13px] text-zinc-500">No monitoring data available for this window.</p>
        </div>
    );
}
