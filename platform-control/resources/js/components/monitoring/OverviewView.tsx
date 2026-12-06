import { Area, AreaChart, CartesianGrid, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';

import {
    ChartCard,
    ChartEmpty,
    chartColors,
    formatCompact,
    formatLatency,
    formatPercent,
    mergePoints,
    timeTick,
    timeTooltip,
} from './charting';

import type { MonitoringOverview } from '../../types';

export function OverviewView({ overview, span }: { overview: MonitoringOverview; span: string }) {
    const rows = overview.requests.map((point) => ({ t: Date.parse(point.time), value: point.value }));
    const latency = mergePoints({ p50: overview.latency_p50, p95: overview.latency_p95 });
    const instances = overview.instances.map((point) => ({ t: Date.parse(point.time), value: point.value }));
    const errorRows = overview.error_rate.map((point) => ({ t: Date.parse(point.time), value: point.value }));

    return (
        <div className="grid gap-4 xl:grid-cols-3">
            <ChartCard
                className="xl:col-span-2"
                title="Requests"
                value={formatCompact(overview.totals.requests)}
                hint={`${formatPercent(overview.totals.error_rate)} 5xx`}
            >
                {rows.length === 0 ? (
                    <ChartEmpty />
                ) : (
                    <ResponsiveContainer width="100%" height={264}>
                        <AreaChart data={rows} margin={{ top: 12, right: 18, bottom: 0, left: 4 }}>
                            <defs>
                                <linearGradient id="requests-fill" x1="0" y1="0" x2="0" y2="1">
                                    <stop offset="0%" stopColor={chartColors.blue} stopOpacity={0.18} />
                                    <stop offset="100%" stopColor={chartColors.blue} stopOpacity={0.01} />
                                </linearGradient>
                            </defs>
                            <CartesianGrid vertical={false} stroke={chartColors.grid} />
                            <XAxis
                                dataKey="t"
                                type="number"
                                domain={['dataMin', 'dataMax']}
                                tickFormatter={(value) => timeTick(Number(value), span)}
                                tick={{ fontSize: 10, fill: chartColors.zinc }}
                                axisLine={false}
                                tickLine={false}
                                minTickGap={28}
                            />
                            <YAxis
                                width={44}
                                tickFormatter={(value) => formatCompact(Number(value))}
                                tick={{ fontSize: 10, fill: chartColors.zinc }}
                                axisLine={false}
                                tickLine={false}
                            />
                            <Tooltip
                                labelFormatter={(value) => timeTooltip(Number(value))}
                                formatter={(value) => [`${formatCompact(Number(value))}/s`, 'Requests']}
                                contentStyle={{ borderRadius: 8, borderColor: '#e4e4e7', fontSize: 12 }}
                            />
                            <Area
                                type="monotone"
                                dataKey="value"
                                stroke={chartColors.blue}
                                strokeWidth={1.75}
                                fill="url(#requests-fill)"
                                isAnimationActive={false}
                            />
                        </AreaChart>
                    </ResponsiveContainer>
                )}
            </ChartCard>

            <ChartCard title="Errors" value={formatPercent(overview.totals.error_rate)} hint="5xx responses">
                <div className="px-3">
                    <p className="text-[13px] text-zinc-500">
                        <span className="font-medium text-zinc-900">{formatCompact(overview.totals.errors)}</span>{' '}
                        failed requests
                    </p>
                    <div className="-mx-3 mt-2">
                        {errorRows.length === 0 ? (
                            <div className="flex h-28 items-center justify-center text-[13px] text-zinc-400">
                                No errors in this window
                            </div>
                        ) : (
                            <ResponsiveContainer width="100%" height={112}>
                                <AreaChart data={errorRows} margin={{ top: 4, right: 4, bottom: 0, left: 4 }}>
                                    <defs>
                                        <linearGradient id="errors-fill" x1="0" y1="0" x2="0" y2="1">
                                            <stop offset="0%" stopColor={chartColors.red} stopOpacity={0.22} />
                                            <stop offset="100%" stopColor={chartColors.red} stopOpacity={0.01} />
                                        </linearGradient>
                                    </defs>
                                    <Tooltip
                                        labelFormatter={(value) => timeTooltip(Number(value))}
                                        formatter={(value) => [formatPercent(Number(value)), '5xx rate']}
                                        contentStyle={{ borderRadius: 8, borderColor: '#e4e4e7', fontSize: 12 }}
                                    />
                                    <Area
                                        type="monotone"
                                        dataKey="value"
                                        stroke={chartColors.red}
                                        strokeWidth={1.5}
                                        fill="url(#errors-fill)"
                                        isAnimationActive={false}
                                    />
                                </AreaChart>
                            </ResponsiveContainer>
                        )}
                    </div>
                </div>
            </ChartCard>

            <ChartCard className="xl:col-span-2" title="Latency" hint="p50 / p95 response time">
                {latency.length === 0 ? (
                    <ChartEmpty />
                ) : (
                    <ResponsiveContainer width="100%" height={220}>
                        <LineChart data={latency} margin={{ top: 12, right: 18, bottom: 0, left: 4 }}>
                            <CartesianGrid vertical={false} stroke={chartColors.grid} />
                            <XAxis
                                dataKey="t"
                                type="number"
                                domain={['dataMin', 'dataMax']}
                                tickFormatter={(value) => timeTick(Number(value), span)}
                                tick={{ fontSize: 10, fill: chartColors.zinc }}
                                axisLine={false}
                                tickLine={false}
                                minTickGap={28}
                            />
                            <YAxis
                                width={44}
                                tickFormatter={(value) => formatLatency(Number(value))}
                                tick={{ fontSize: 10, fill: chartColors.zinc }}
                                axisLine={false}
                                tickLine={false}
                            />
                            <Tooltip
                                labelFormatter={(value) => timeTooltip(Number(value))}
                                formatter={(value, name) => [
                                    formatLatency(Number(value)),
                                    name === 'p95' ? 'p95' : 'p50',
                                ]}
                                contentStyle={{ borderRadius: 8, borderColor: '#e4e4e7', fontSize: 12 }}
                            />
                            <Line
                                type="monotone"
                                dataKey="p50"
                                stroke={chartColors.blue}
                                strokeWidth={1.5}
                                dot={false}
                                connectNulls
                                isAnimationActive={false}
                            />
                            <Line
                                type="monotone"
                                dataKey="p95"
                                stroke={chartColors.violet}
                                strokeWidth={1.5}
                                strokeDasharray="4 3"
                                dot={false}
                                connectNulls
                                isAnimationActive={false}
                            />
                        </LineChart>
                    </ResponsiveContainer>
                )}
            </ChartCard>

            <ChartCard title="Instances" value={latest(instances)} hint="ready replicas">
                {instances.length === 0 ? (
                    <ChartEmpty>No replicas in this window</ChartEmpty>
                ) : (
                    <ResponsiveContainer width="100%" height={220}>
                        <LineChart data={instances} margin={{ top: 12, right: 18, bottom: 0, left: 4 }}>
                            <CartesianGrid vertical={false} stroke={chartColors.grid} />
                            <XAxis
                                dataKey="t"
                                type="number"
                                domain={['dataMin', 'dataMax']}
                                tickFormatter={(value) => timeTick(Number(value), span)}
                                tick={{ fontSize: 10, fill: chartColors.zinc }}
                                axisLine={false}
                                tickLine={false}
                                minTickGap={28}
                            />
                            <YAxis
                                width={28}
                                allowDecimals={false}
                                tick={{ fontSize: 10, fill: chartColors.zinc }}
                                axisLine={false}
                                tickLine={false}
                            />
                            <Tooltip
                                labelFormatter={(value) => timeTooltip(Number(value))}
                                formatter={(value) => [formatCompact(Number(value)), 'Ready instances']}
                                contentStyle={{ borderRadius: 8, borderColor: '#e4e4e7', fontSize: 12 }}
                            />
                            <Line
                                type="stepAfter"
                                dataKey="value"
                                stroke={chartColors.emerald}
                                strokeWidth={1.75}
                                dot={false}
                                isAnimationActive={false}
                            />
                        </LineChart>
                    </ResponsiveContainer>
                )}
            </ChartCard>
        </div>
    );
}

function latest(rows: { value: number }[]): string {
    const value = rows.at(-1)?.value ?? 0;

    return formatCompact(value);
}
