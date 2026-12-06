import { cx } from './cx';

export type StatusTone = 'positive' | 'warning' | 'danger' | 'neutral';

const tones: Record<StatusTone, { dot: string; text: string }> = {
    positive: { dot: 'bg-emerald-500', text: 'text-emerald-600' },
    warning: { dot: 'bg-amber-500', text: 'text-amber-600' },
    danger: { dot: 'bg-red-500', text: 'text-red-600' },
    neutral: { dot: 'bg-zinc-400', text: 'text-zinc-500' },
};

export function statusTone(status: string): StatusTone {
    switch (status.toLowerCase()) {
        case 'ready':
        case 'enabled':
        case 'succeeded':
        case 'healthy':
            return 'positive';
        case 'failed':
            return 'danger';
        case 'pending':
        case 'provisioning':
        case 'running':
        case 'detaching':
            return 'warning';
        default:
            return 'neutral';
    }
}

export function StatusDot({ status, label }: { status: string; label?: string }) {
    const tone = tones[statusTone(status)];

    return (
        <span className="inline-flex items-center gap-1.5 text-[13px]">
            <span className={cx('size-1.5 rounded-full', tone.dot)} />
            <span className={tone.text}>{label ?? status}</span>
        </span>
    );
}
