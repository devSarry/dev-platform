import { CartesianGrid, Line, LineChart, ReferenceLine, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';

import {
    ChartCard,
    ChartEmpty,
    chartColors,
    formatBytes,
    formatCores,
    parseCPU,
    parseMemory,
    timeTick,
    timeTooltip,
} from './charting';

import type { MonitoringOverview, MonitoringProcess, MonitoringSeries } from '../../types';

export function MetricsView({
    overview,
    processes,
    span,
}: {
    overview: MonitoringOverview;
    processes: MonitoringProcess[];
    span: string;
}) {
    return (
        <div className="grid gap-4 xl:grid-cols-2">
            {processes.map((process) => (
                <CPUCard
                    key={`${process.name}-cpu`}
                    process={process}
                    series={overview.cpu.find((item) => item.name === process.name)}
                    span={span}
                />
            ))}
            {processes.map((process) => (
                <MemoryCard
                    key={`${process.name}-memory`}
                    process={process}
                    series={overview.memory.find((item) => item.name === process.name)}
                    span={span}
                />
            ))}
        </div>
    );
}

function CPUCard({ process, series, span }: { process: MonitoringProcess; series?: MonitoringSeries; span: string }) {
    const rows = (series?.points ?? []).map((point) => ({ t: Date.parse(point.time), value: point.value }));
    const request = parseCPU(process.cpu);
    const current = rows.at(-1)?.value ?? 0;

    return (
        <ChartCard
            title={`${process.name} · CPU`}
            value={formatCores(current)}
            hint={request > 0 ? `Request ${formatCores(request)}` : process.type}
        >
            {rows.length === 0 ? (
                <ChartEmpty>No CPU usage in this window</ChartEmpty>
            ) : (
                <ResponsiveContainer width="100%" height={208}>
                    <LineChart data={rows} margin={{ top: 12, right: 18, bottom: 0, left: 4 }}>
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
                            width={48}
                            tickFormatter={(value) => formatCores(Number(value))}
                            tick={{ fontSize: 10, fill: chartColors.zinc }}
                            axisLine={false}
                            tickLine={false}
                        />
                        <Tooltip
                            labelFormatter={(value) => timeTooltip(Number(value))}
                            formatter={(value) => [formatCores(Number(value)), 'CPU']}
                            contentStyle={{ borderRadius: 8, borderColor: '#e4e4e7', fontSize: 12 }}
                        />
                        {request > 0 && (
                            <ReferenceLine
                                y={request}
                                ifOverflow="extendDomain"
                                stroke={chartColors.zinc}
                                strokeDasharray="4 3"
                                strokeWidth={1}
                            />
                        )}
                        <Line
                            type="monotone"
                            dataKey="value"
                            stroke={chartColors.blue}
                            strokeWidth={1.75}
                            dot={false}
                            isAnimationActive={false}
                        />
                    </LineChart>
                </ResponsiveContainer>
            )}
        </ChartCard>
    );
}

function MemoryCard({
    process,
    series,
    span,
}: {
    process: MonitoringProcess;
    series?: MonitoringSeries;
    span: string;
}) {
    const rows = (series?.points ?? []).map((point) => ({ t: Date.parse(point.time), value: point.value }));
    const limit = parseMemory(process.memory);
    const current = rows.at(-1)?.value ?? 0;

    return (
        <ChartCard
            title={`${process.name} · Memory`}
            value={formatBytes(current)}
            hint={limit > 0 ? `Limit ${formatBytes(limit)}` : process.type}
        >
            {rows.length === 0 ? (
                <ChartEmpty>No memory usage in this window</ChartEmpty>
            ) : (
                <ResponsiveContainer width="100%" height={208}>
                    <LineChart data={rows} margin={{ top: 12, right: 18, bottom: 0, left: 4 }}>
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
                            width={68}
                            tickFormatter={(value) => formatBytes(Number(value))}
                            tick={{ fontSize: 10, fill: chartColors.zinc }}
                            axisLine={false}
                            tickLine={false}
                        />
                        <Tooltip
                            labelFormatter={(value) => timeTooltip(Number(value))}
                            formatter={(value) => [formatBytes(Number(value)), 'Memory']}
                            contentStyle={{ borderRadius: 8, borderColor: '#e4e4e7', fontSize: 12 }}
                        />
                        {limit > 0 && (
                            <ReferenceLine
                                y={limit}
                                ifOverflow="extendDomain"
                                stroke={chartColors.zinc}
                                strokeDasharray="4 3"
                                strokeWidth={1}
                            />
                        )}
                        <Line
                            type="monotone"
                            dataKey="value"
                            stroke={chartColors.violet}
                            strokeWidth={1.75}
                            dot={false}
                            isAnimationActive={false}
                        />
                    </LineChart>
                </ResponsiveContainer>
            )}
        </ChartCard>
    );
}
