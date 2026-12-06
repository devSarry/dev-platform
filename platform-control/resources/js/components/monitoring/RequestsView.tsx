import { Area, AreaChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';

import {
    ChartCard,
    ChartEmpty,
    chartColors,
    formatCompact,
    formatLatency,
    formatPercent,
    mergePoints,
    seriesPoints,
    timeTick,
    timeTooltip,
} from './charting';

import { Table, Td, Th, Tr } from '../ui/Table';

import type { RequestBreakdown } from '../../types';

const classColors: Record<string, string> = {
    '2xx': chartColors.emerald,
    '3xx': chartColors.blue,
    '4xx': chartColors.amber,
    '5xx': chartColors.red,
};

export function RequestsView({ breakdown, span }: { breakdown: RequestBreakdown; span: string }) {
    const rows = mergePoints(seriesPoints(breakdown.classes));
    const totals = breakdown.revisions.reduce(
        (sum, revision) => ({
            requests: sum.requests + revision.requests,
            errors: sum.errors + revision.errors,
        }),
        { requests: 0, errors: 0 },
    );
    const errorRate = totals.requests > 0 ? Math.min(100, (totals.errors / totals.requests) * 100) : 0;

    return (
        <div className="space-y-4">
            <ChartCard
                title="Requests by status"
                value={formatCompact(totals.requests)}
                hint={`${formatPercent(errorRate)} 5xx`}
            >
                {rows.length === 0 ? (
                    <ChartEmpty />
                ) : (
                    <ResponsiveContainer width="100%" height={288}>
                        <AreaChart data={rows} margin={{ top: 12, right: 18, bottom: 0, left: 4 }}>
                            <defs>
                                {breakdown.classes.map((series) => (
                                    <linearGradient
                                        key={series.name}
                                        id={`class-${series.name}`}
                                        x1="0"
                                        y1="0"
                                        x2="0"
                                        y2="1"
                                    >
                                        <stop
                                            offset="0%"
                                            stopColor={classColors[series.name] ?? chartColors.zinc}
                                            stopOpacity={0.22}
                                        />
                                        <stop
                                            offset="100%"
                                            stopColor={classColors[series.name] ?? chartColors.zinc}
                                            stopOpacity={0.02}
                                        />
                                    </linearGradient>
                                ))}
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
                                formatter={(value, name) => [`${formatCompact(Number(value))}/s`, String(name)]}
                                contentStyle={{ borderRadius: 8, borderColor: '#e4e4e7', fontSize: 12 }}
                            />
                            {breakdown.classes.map((series) => (
                                <Area
                                    key={series.name}
                                    type="monotone"
                                    dataKey={series.name}
                                    stackId="status"
                                    stroke={classColors[series.name] ?? chartColors.zinc}
                                    strokeWidth={1.25}
                                    fill={`url(#class-${series.name})`}
                                    isAnimationActive={false}
                                />
                            ))}
                        </AreaChart>
                    </ResponsiveContainer>
                )}
                {breakdown.classes.length > 0 && (
                    <div className="mt-1 flex items-center gap-4 px-3 text-[11px] text-zinc-500">
                        {breakdown.classes.map((series) => (
                            <span key={series.name} className="inline-flex items-center gap-1.5">
                                <span
                                    className="size-1.5 rounded-full"
                                    style={{ backgroundColor: classColors[series.name] ?? chartColors.zinc }}
                                />
                                {series.name}
                            </span>
                        ))}
                    </div>
                )}
            </ChartCard>

            <div className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                <div className="border-b border-zinc-100 px-5 py-3.5">
                    <p className="text-[13px] font-medium text-zinc-600">By revision</p>
                </div>
                {breakdown.revisions.length === 0 ? (
                    <div className="px-5 py-10 text-center text-[13px] text-zinc-400">No requests in this window</div>
                ) : (
                    <Table>
                        <thead>
                            <tr>
                                <Th>Revision</Th>
                                <Th className="text-right">Requests</Th>
                                <Th className="text-right">Errors</Th>
                                <Th className="text-right">5xx rate</Th>
                                <Th className="text-right">p95</Th>
                            </tr>
                        </thead>
                        <tbody>
                            {breakdown.revisions.map((revision) => (
                                <Tr key={revision.revision}>
                                    <Td>
                                        <span className="font-mono text-[12px] text-zinc-800">{revision.revision}</span>
                                    </Td>
                                    <Td className="text-right tabular-nums">{formatCompact(revision.requests)}</Td>
                                    <Td className="text-right tabular-nums">{formatCompact(revision.errors)}</Td>
                                    <Td
                                        className={`text-right tabular-nums ${
                                            revision.error_rate > 0 ? 'text-red-600' : 'text-zinc-500'
                                        }`}
                                    >
                                        {formatPercent(revision.error_rate)}
                                    </Td>
                                    <Td className="text-right tabular-nums">{formatLatency(revision.latency_p95)}</Td>
                                </Tr>
                            ))}
                        </tbody>
                    </Table>
                )}
            </div>
        </div>
    );
}
