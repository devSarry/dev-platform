import { router } from '@inertiajs/react';
import { Download, Search } from 'lucide-react';
import { useEffect, useMemo, useRef, useState } from 'react';
import type { CSSProperties } from 'react';

import { cx } from '../ui/cx';
import { Input, Select } from '../ui/Form';

import type { LogLine, MonitoringFilters, MonitoringProcess, RangeOption } from '../../types';

export function LogsView({
    logs,
    processes,
    filters,
    range,
    span,
}: {
    logs: LogLine[];
    processes: MonitoringProcess[];
    filters: MonitoringFilters;
    range: RangeOption;
    span: string;
}) {
    const [query, setQuery] = useState(filters.q);
    const [process, setProcess] = useState(filters.process);
    const [level, setLevel] = useState(filters.level);
    const [system, setSystem] = useState(filters.system);
    const [live, setLive] = useState(false);

    const rows = useMemo(() => dedupeLogs(logs), [logs]);

    const listRef = useRef<HTMLDivElement>(null);
    const pinned = useRef(true);
    const latest = useRef(rows);
    latest.current = rows;

    const firstRender = useRef(true);

    useEffect(() => {
        if (firstRender.current) {
            firstRender.current = false;
            return;
        }

        const timer = window.setTimeout(() => {
            reloadLogs('');
        }, 300);

        return () => window.clearTimeout(timer);
    }, [query, process, level, system]);

    useEffect(() => {
        if (!live) {
            return;
        }

        const poll = () => {
            router.reload({
                only: ['logs'],
                data: {
                    range: range.value,
                    q: query,
                    process,
                    level,
                    system: system ? '1' : '0',
                    since: latest.current.at(-1)?.time ?? '',
                    limit: filters.limit || 500,
                },
            });
        };

        poll();
        const timer = window.setInterval(poll, 2000);

        return () => window.clearInterval(timer);
    }, [live, query, process, level, system, range.value, filters.limit]);

    useEffect(() => {
        if (pinned.current && listRef.current) {
            listRef.current.scrollTop = listRef.current.scrollHeight;
        }
    }, [rows.length, live]);

    function reloadLogs(since: string) {
        router.reload({
            only: ['logs'],
            data: {
                range: range.value,
                q: query,
                process,
                level,
                system: system ? '1' : '0',
                since,
                limit: filters.limit || 500,
            },
        });
    }

    function reset() {
        setQuery('');
        setProcess('');
        setLevel('');
        setSystem(false);
    }

    function download() {
        const text = rows
            .map(
                (line) =>
                    `${line.time}\t${line.process || '-'}\t${line.revision || '-'}\t${line.level || '-'}\t${line.message}`,
            )
            .join('\n');
        const blob = new Blob([text], { type: 'text/plain;charset=utf-8' });
        const url = URL.createObjectURL(blob);
        const link = document.createElement('a');
        link.href = url;
        link.download = `logs-${new Date().toISOString().replaceAll(':', '-')}.txt`;
        link.click();
        URL.revokeObjectURL(url);
    }

    const filtered = Boolean(query || process || level || system);

    return (
        <div>
            <div className="mb-3 flex flex-wrap items-center gap-2">
                <div className="relative min-w-56 flex-1">
                    <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-zinc-400" />
                    <Input
                        value={query}
                        onChange={(event) => setQuery(event.target.value)}
                        placeholder="Search log messages"
                        className="pl-9"
                        aria-label="Search log messages"
                    />
                </div>

                <div className="w-44">
                    <Select value={process} onChange={(event) => setProcess(event.target.value)} aria-label="Process">
                        <option value="">All processes</option>
                        {processes.map((item) => (
                            <option key={item.name} value={item.name}>
                                {item.name}
                            </option>
                        ))}
                    </Select>
                </div>

                <div className="w-32">
                    <Select value={level} onChange={(event) => setLevel(event.target.value)} aria-label="Level">
                        <option value="">All levels</option>
                        <option value="debug">Debug</option>
                        <option value="info">Info</option>
                        <option value="warn">Warn</option>
                        <option value="error">Error</option>
                        <option value="trace">Trace</option>
                    </Select>
                </div>

                <label className="inline-flex h-9 cursor-pointer items-center gap-2 rounded-md border border-zinc-300 bg-white px-3 text-[13px] text-zinc-700 shadow-sm select-none hover:bg-zinc-50">
                    <input
                        type="checkbox"
                        checked={system}
                        onChange={(event) => setSystem(event.target.checked)}
                        className="size-3.5 accent-blue-600"
                    />
                    System
                </label>

                {filtered && (
                    <button
                        type="button"
                        onClick={reset}
                        className="h-9 px-2 text-[13px] text-zinc-500 hover:text-zinc-900"
                    >
                        Reset
                    </button>
                )}

                <button
                    type="button"
                    onClick={() => setLive((value) => !value)}
                    className={cx(
                        'inline-flex h-9 items-center gap-2 rounded-md border px-3 text-[13px] font-medium shadow-sm transition-colors',
                        live
                            ? 'border-emerald-200 bg-emerald-50 text-emerald-700'
                            : 'border-zinc-300 bg-white text-zinc-700 hover:bg-zinc-50',
                    )}
                    aria-pressed={live}
                >
                    <span
                        className={cx('size-1.5 rounded-full', live ? 'animate-pulse bg-emerald-500' : 'bg-zinc-400')}
                    />
                    Live
                </button>

                <button
                    type="button"
                    onClick={download}
                    disabled={rows.length === 0}
                    className="inline-flex h-9 items-center gap-1.5 rounded-md border border-zinc-300 bg-white px-3 text-[13px] font-medium text-zinc-700 shadow-sm hover:bg-zinc-50 disabled:opacity-50"
                >
                    <Download className="size-4" />
                    Download
                </button>
            </div>

            <div className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                <div className="flex items-center justify-between gap-3 border-b border-zinc-100 px-4 py-2.5 text-[11px] text-zinc-500">
                    <span>
                        {rows.length.toLocaleString()} {rows.length === 1 ? 'entry' : 'entries'}
                    </span>
                    <span>{live ? 'Live · updates every 2s' : 'Paused'}</span>
                </div>

                {rows.length === 0 ? (
                    <div className="px-5 py-16 text-center">
                        <p className="text-[13px] font-medium text-zinc-700">No logs in this window</p>
                        <p className="mt-1 text-[13px] text-zinc-500">
                            The app may have scaled to zero, or no lines match your filters.
                        </p>
                    </div>
                ) : (
                    <div ref={listRef} onScroll={onScroll} className="max-h-[560px] overflow-auto">
                        <table className="w-full border-collapse text-left font-mono text-[12px]">
                            <thead className="sticky top-0 z-10 bg-white shadow-[0_1px_0_#f4f4f5]">
                                <tr className="text-[10px] tracking-wider text-zinc-400 uppercase">
                                    <th className="px-4 py-2 font-medium whitespace-nowrap">Time</th>
                                    <th className="px-3 py-2 font-medium whitespace-nowrap">Process</th>
                                    <th className="px-3 py-2 font-medium whitespace-nowrap">Level</th>
                                    <th className="px-4 py-2 font-medium">Message</th>
                                </tr>
                            </thead>
                            <tbody>
                                {rows.map((line, index) => (
                                    <LogRow
                                        key={`${line.pod}-${line.container}-${line.time}-${index}`}
                                        line={line}
                                        span={span}
                                    />
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </div>
        </div>
    );

    function onScroll() {
        const element = listRef.current;
        if (element) {
            pinned.current = element.scrollHeight - element.scrollTop - element.clientHeight < 48;
        }
    }
}

function LogRow({ line, span }: { line: LogLine; span: string }) {
    return (
        <tr className="border-t border-zinc-50 align-top hover:bg-zinc-50/70">
            <td className="px-4 py-1.5 whitespace-nowrap text-zinc-400" title={new Date(line.time).toISOString()}>
                {formatTime(line.time, span)}
            </td>
            <td className="px-3 py-1.5 whitespace-nowrap">
                <span className="inline-flex items-center gap-1 rounded bg-zinc-100 px-1.5 py-0.5 text-[11px] whitespace-nowrap text-zinc-600">
                    {line.process || line.container}
                    {line.revision && <span className="text-zinc-400">· {line.revision}</span>}
                </span>
            </td>
            <td className={cx('px-3 py-1.5 whitespace-nowrap', levelClass(line.level))}>{line.level || '—'}</td>
            <td className="px-4 py-1.5">
                <LogMessage message={line.message} />
            </td>
        </tr>
    );
}

function LogMessage({ message }: { message: string }) {
    const [expanded, setExpanded] = useState(false);
    const lineCount = message.split('\n').length;
    const truncatable = lineCount > 3 || message.length > 240;
    const clampStyle: CSSProperties | undefined =
        !expanded && truncatable
            ? {
                  display: '-webkit-box',
                  WebkitLineClamp: 3,
                  WebkitBoxOrient: 'vertical',
                  overflow: 'hidden',
              }
            : undefined;

    return (
        <div>
            <div className="break-words whitespace-pre-wrap text-zinc-700" style={clampStyle}>
                {message}
            </div>
            {truncatable && (
                <button
                    type="button"
                    onClick={() => setExpanded((value) => !value)}
                    className="mt-1 font-sans text-[11px] text-zinc-500 hover:text-zinc-900"
                >
                    {expanded ? 'Show less' : 'Show more'}
                </button>
            )}
        </div>
    );
}

function dedupeLogs(lines: LogLine[]): LogLine[] {
    const seen = new Set<string>();
    const unique: LogLine[] = [];

    for (const line of lines) {
        const key = `${line.pod}\u0000${line.container}\u0000${line.time}\u0000${line.message}`;
        if (seen.has(key)) {
            continue;
        }
        seen.add(key);
        unique.push(line);
    }

    return unique;
}

function levelClass(level: string): string {
    switch (level) {
        case 'error':
            return 'text-red-600';
        case 'warn':
            return 'text-amber-600';
        case 'info':
            return 'text-blue-600';
        case 'debug':
            return 'text-violet-600';
        default:
            return 'text-zinc-400';
    }
}

function formatTime(value: string, span: string): string {
    const date = new Date(value);
    const time = date.toLocaleTimeString(undefined, {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
        hour12: false,
    });
    const millis = String(date.getMilliseconds()).padStart(3, '0');
    if (span === '24h' || span === '7d') {
        return `${date.toLocaleDateString(undefined, { month: 'short', day: 'numeric' })} ${time}.${millis}`;
    }

    return `${time}.${millis}`;
}
