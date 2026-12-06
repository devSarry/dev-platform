import type { ReactNode } from 'react';

import { cx } from './cx';

export type AvatarTone = 'violet' | 'blue' | 'emerald' | 'amber' | 'zinc';

const tones: Record<AvatarTone, string> = {
    violet: 'bg-violet-50 text-violet-600',
    blue: 'bg-blue-50 text-blue-600',
    emerald: 'bg-emerald-50 text-emerald-600',
    amber: 'bg-amber-50 text-amber-600',
    zinc: 'bg-zinc-100 text-zinc-600',
};

export function Avatar({
    letter,
    tone = 'violet',
    size = 'md',
    children,
    className,
}: {
    letter?: string;
    tone?: AvatarTone;
    size?: 'sm' | 'md' | 'lg';
    children?: ReactNode;
    className?: string;
}) {
    const sizes = {
        sm: 'size-5 rounded text-[10px]',
        md: 'size-10 rounded-lg text-base',
        lg: 'size-12 rounded-xl text-lg',
    };

    return (
        <span
            className={cx(
                'inline-flex shrink-0 items-center justify-center font-medium select-none',
                sizes[size],
                tones[tone],
                className,
            )}
        >
            {children ?? letter?.charAt(0).toUpperCase()}
        </span>
    );
}

const envTones: Record<string, string> = {
    prod: 'bg-blue-600',
    dev: 'bg-emerald-500',
    staging: 'bg-amber-500',
    preview: 'bg-violet-500',
};

export function EnvSquare({ tier }: { tier: string }) {
    return <span className={cx('inline-block size-2.5 shrink-0 rounded-[3px]', envTones[tier] ?? 'bg-zinc-400')} />;
}
