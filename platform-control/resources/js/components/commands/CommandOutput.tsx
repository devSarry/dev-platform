import { useEffect, useRef } from 'react';

import type { CommandOutput } from '../../types';

interface Props {
    output: CommandOutput | null;
    loading: boolean;
    live: boolean;
}

export function CommandOutputPanel({ output, loading, live }: Props) {
    const listRef = useRef<HTMLDivElement>(null);
    const lineCount = output?.lines.length ?? 0;

    useEffect(() => {
        if (live && listRef.current) {
            listRef.current.scrollTop = listRef.current.scrollHeight;
        }
    }, [lineCount, live]);

    return (
        <div className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
            <div className="flex items-center justify-between gap-3 border-b border-zinc-100 px-4 py-2.5 text-[11px] text-zinc-500">
                <span>
                    {lineCount.toLocaleString()} {lineCount === 1 ? 'line' : 'lines'}
                </span>
                <span className="inline-flex items-center gap-1.5">
                    {live && <span className="size-1.5 animate-pulse rounded-full bg-emerald-500" />}
                    {live ? 'Live · updates every 2s' : 'Finished'}
                </span>
            </div>

            {loading && !output ? (
                <div className="px-5 py-12 text-center text-[13px] text-zinc-500">Loading output…</div>
            ) : output && output.lines.length > 0 ? (
                <div
                    ref={listRef}
                    className="max-h-[420px] overflow-auto bg-zinc-950 py-3 font-mono text-[12px] leading-relaxed"
                >
                    {output.lines.map((line, index) => (
                        <div
                            key={`${line.pod}-${line.time}-${index}`}
                            className="flex gap-3 px-4 py-0.5 hover:bg-white/5"
                        >
                            <span className="shrink-0 text-zinc-500 tabular-nums">{formatTime(line.time)}</span>
                            <span className="break-words whitespace-pre-wrap text-zinc-100">{line.message}</span>
                        </div>
                    ))}
                </div>
            ) : (
                <div className="px-5 py-12 text-center">
                    <p className="text-[13px] text-zinc-500">
                        {output?.message || (live ? 'Waiting for the Job to start…' : 'This run produced no output.')}
                    </p>
                </div>
            )}
        </div>
    );
}

function formatTime(value: string): string {
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) {
        return '--:--:--';
    }
    const time = date.toLocaleTimeString(undefined, {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
        hour12: false,
    });
    const millis = String(date.getMilliseconds()).padStart(3, '0');

    return `${time}.${millis}`;
}
