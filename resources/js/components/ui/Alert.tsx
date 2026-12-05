import type { ReactNode } from 'react';

import { cx } from './cx';

export type AlertTone = 'info' | 'positive' | 'warning' | 'danger';

export interface AlertProps {
    tone?: AlertTone;
    title?: ReactNode;
    className?: string;
    children: ReactNode;
}

const tones: Record<AlertTone, { box: string; icon: string; glyph: ReactNode }> = {
    info: {
        box: 'border-cloud/20 bg-cloud-soft text-cloud-12 dark:text-cloud-7',
        icon: 'text-cloud',
        glyph: (
            <path
                d="M10 9v4m0-7.25h.01M17.5 10a7.5 7.5 0 1 1-15 0 7.5 7.5 0 0 1 15 0Z"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
            />
        ),
    },
    positive: {
        box: 'border-positive-border bg-positive-soft text-positive',
        icon: 'text-positive',
        glyph: (
            <path
                d="m6.5 10.25 2.25 2.25 4.75-5M17.5 10a7.5 7.5 0 1 1-15 0 7.5 7.5 0 0 1 15 0Z"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
        ),
    },
    warning: {
        box: 'border-warning-border bg-warning-soft text-warning',
        icon: 'text-warning',
        glyph: (
            <path
                d="M10 7.5v3.25m0 2.5h.01M8.4 3.9 2.6 14a1.5 1.5 0 0 0 1.3 2.25h12.2A1.5 1.5 0 0 0 17.4 14L11.6 3.9a1.85 1.85 0 0 0-3.2 0Z"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
        ),
    },
    danger: {
        box: 'border-danger-border bg-danger-soft text-danger',
        icon: 'text-danger',
        glyph: (
            <path
                d="M7.5 7.5l5 5m0-5-5 5M17.5 10a7.5 7.5 0 1 1-15 0 7.5 7.5 0 0 1 15 0Z"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
            />
        ),
    },
};

export function Alert({ tone = 'info', title, className, children }: AlertProps) {
    const styles = tones[tone];

    return (
        <div className={cx('flex gap-3 rounded-lg border px-4 py-3', styles.box, className)}>
            <svg
                viewBox="0 0 20 20"
                fill="none"
                aria-hidden="true"
                className={cx('mt-0.5 size-4 shrink-0', styles.icon)}
            >
                {styles.glyph}
            </svg>
            <div className="min-w-0">
                {title && <p className="text-[13px] font-semibold">{title}</p>}
                <div className={cx('text-[13px] leading-5', title ? 'mt-0.5 opacity-90' : '')}>{children}</div>
            </div>
        </div>
    );
}
