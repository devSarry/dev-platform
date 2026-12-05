import type { ComponentProps } from 'react';

import { cx } from './cx';

export function Card({ className, ...props }: ComponentProps<'div'>) {
    return (
        <div
            className={cx('overflow-hidden rounded-xl border border-rule bg-surface-raised shadow-xs', className)}
            {...props}
        />
    );
}

export function CardHeader({ className, ...props }: ComponentProps<'div'>) {
    return (
        <div
            className={cx('flex items-start justify-between gap-4 border-b border-rule px-5 py-4', className)}
            {...props}
        />
    );
}

export function CardTitle({ className, ...props }: ComponentProps<'h3'>) {
    return <h3 className={cx('text-[15px] font-semibold tracking-[-0.01em] text-ink', className)} {...props} />;
}

export function CardDescription({ className, ...props }: ComponentProps<'p'>) {
    return <p className={cx('mt-0.5 text-[13px] text-body', className)} {...props} />;
}

export function CardContent({ className, ...props }: ComponentProps<'div'>) {
    return <div className={cx('p-5', className)} {...props} />;
}

export function CardFooter({ className, ...props }: ComponentProps<'div'>) {
    return (
        <div
            className={cx(
                'flex items-center justify-between gap-3 border-t border-rule bg-surface-sunken px-5 py-3',
                className,
            )}
            {...props}
        />
    );
}
