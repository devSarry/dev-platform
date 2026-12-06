import { cx } from '../ui/cx';

import type { RangeOption } from '../../types';

export function RangePicker({
    ranges,
    value,
    onChange,
}: {
    ranges: RangeOption[];
    value: string;
    onChange: (value: string) => void;
}) {
    return (
        <div className="inline-flex items-center gap-0.5 rounded-lg border border-zinc-200 bg-zinc-100/70 p-0.5">
            {ranges.map((range) => (
                <button
                    key={range.value}
                    type="button"
                    onClick={() => onChange(range.value)}
                    className={cx(
                        'h-7 rounded-md px-2.5 text-[12px] font-medium transition-colors',
                        range.value === value
                            ? 'bg-white text-zinc-900 shadow-sm'
                            : 'text-zinc-500 hover:text-zinc-900',
                    )}
                >
                    {range.label}
                </button>
            ))}
        </div>
    );
}
