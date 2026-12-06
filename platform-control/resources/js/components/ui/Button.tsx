import { forwardRef, type ButtonHTMLAttributes } from 'react';

import { cx } from './cx';

export type ButtonVariant = 'primary' | 'accent' | 'secondary' | 'ghost' | 'danger' | 'dark';
export type ButtonSize = 'sm' | 'md' | 'lg' | 'auto';

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: ButtonVariant;
    size?: ButtonSize;
}

const variants: Record<ButtonVariant, string> = {
    primary: 'bg-blue-600 text-white shadow-sm hover:bg-blue-700 active:bg-blue-700',
    accent: 'bg-cloud text-white shadow-field hover:bg-cloud-hover active:bg-cloud-active',
    secondary:
        'border border-zinc-300 bg-white text-zinc-900 shadow-sm hover:border-zinc-400 hover:bg-zinc-50 active:bg-zinc-50',
    ghost: 'text-body hover:bg-shade-3 hover:text-ink active:bg-shade-4',
    danger: 'bg-danger text-white shadow-field hover:bg-danger/90 active:bg-danger',
    dark: 'bg-zinc-900 text-white shadow-sm hover:bg-zinc-800 active:bg-zinc-800',
};

const sizes: Record<ButtonSize, string> = {
    sm: 'h-8 gap-1.5 px-3 text-[13px]',
    md: 'h-9 gap-2 px-3.5 text-sm',
    lg: 'h-10 gap-2 px-5 text-sm',
    auto: 'h-auto gap-3 px-4 py-3 text-sm',
};

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(function Button(
    { className, variant = 'primary', size = 'md', type = 'button', ...props },
    ref,
) {
    return (
        <button
            ref={ref}
            type={type}
            className={cx(
                'inline-flex shrink-0 items-center justify-center rounded-md font-medium whitespace-nowrap transition-colors duration-150 select-none',
                'focus-visible:ring-2 focus-visible:ring-cloud/35 focus-visible:ring-offset-2 focus-visible:ring-offset-surface focus-visible:outline-none',
                'disabled:pointer-events-none disabled:opacity-50',
                variants[variant],
                sizes[size],
                className,
            )}
            {...props}
        />
    );
});
