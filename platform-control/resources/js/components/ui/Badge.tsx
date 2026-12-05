import type { ReactNode } from 'react';

import { cx } from './cx';

export type BadgeTone = 'neutral' | 'cloud' | 'positive' | 'warning' | 'danger';

export interface BadgeProps {
    tone?: BadgeTone;
    dot?: boolean;
    className?: string;
    children: ReactNode;
}

const tones: Record<BadgeTone, { badge: string; dot: string }> = {
    neutral: {
        badge: 'border-shade-6 bg-shade-2 text-shade-11',
        dot: 'bg-shade-9',
    },
    cloud: {
        badge: 'border-cloud/20 bg-cloud-soft text-cloud-11 dark:text-cloud-7',
        dot: 'bg-cloud',
    },
    positive: {
        badge: 'border-positive-border bg-positive-soft text-positive',
        dot: 'bg-positive',
    },
    warning: {
        badge: 'border-warning-border bg-warning-soft text-warning',
        dot: 'bg-warning',
    },
    danger: {
        badge: 'border-danger-border bg-danger-soft text-danger',
        dot: 'bg-danger',
    },
};

export function Badge({ tone = 'neutral', dot = false, className, children }: BadgeProps) {
    return (
        <span
            className={cx(
                'inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-medium whitespace-nowrap',
                tones[tone].badge,
                className,
            )}
        >
            {dot && <span className={cx('size-1.5 rounded-full', tones[tone].dot)} />}
            {children}
        </span>
    );
}
