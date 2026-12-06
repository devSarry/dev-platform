import type { ComponentProps, ReactNode } from 'react';

import { cx } from './cx';

const fieldBase =
    'w-full rounded-md border bg-surface-raised text-sm text-ink shadow-field transition-colors duration-150 placeholder:text-muted focus:ring-4 focus:outline-none disabled:cursor-not-allowed disabled:opacity-60';

function fieldTone(invalid?: boolean): string {
    return invalid
        ? 'border-danger focus:border-danger focus:ring-danger/15'
        : 'border-hairline hover:border-shade-8 focus:border-cloud focus:ring-cloud/15';
}

export interface FieldProps {
    label?: ReactNode;
    htmlFor?: string;
    hint?: ReactNode;
    error?: ReactNode;
    required?: boolean;
    className?: string;
    children: ReactNode;
}

export function Field({ label, htmlFor, hint, error, required, className, children }: FieldProps) {
    return (
        <div className={cx('space-y-1.5', className)}>
            {label && (
                <label htmlFor={htmlFor} className="flex items-center gap-1 text-[13px] font-medium text-ink">
                    {label}
                    {required && <span className="text-danger">*</span>}
                </label>
            )}
            {children}
            {error ? (
                <p className="text-xs text-danger">{error}</p>
            ) : (
                hint && <p className="text-xs text-body">{hint}</p>
            )}
        </div>
    );
}

export interface InputProps extends ComponentProps<'input'> {
    invalid?: boolean;
}

export function Input({ className, invalid, ...props }: InputProps) {
    return (
        <input
            aria-invalid={invalid || undefined}
            className={cx('h-9 px-3', fieldBase, fieldTone(invalid), className)}
            {...props}
        />
    );
}

export interface TextareaProps extends ComponentProps<'textarea'> {
    invalid?: boolean;
}

export function Textarea({ className, invalid, ...props }: TextareaProps) {
    return (
        <textarea
            aria-invalid={invalid || undefined}
            className={cx('min-h-24 px-3 py-2', fieldBase, fieldTone(invalid), className)}
            {...props}
        />
    );
}

export interface SelectProps extends ComponentProps<'select'> {
    invalid?: boolean;
}

export function Select({ className, invalid, children, ...props }: SelectProps) {
    return (
        <div className="relative">
            <select
                aria-invalid={invalid || undefined}
                className={cx('h-9 appearance-none pr-9 pl-3', fieldBase, fieldTone(invalid), className)}
                {...props}
            >
                {children}
            </select>
            <svg
                viewBox="0 0 20 20"
                fill="none"
                aria-hidden="true"
                className="pointer-events-none absolute top-1/2 right-3 size-4 -translate-y-1/2 text-muted"
            >
                <path
                    d="M6.5 8.25 10 11.75l3.5-3.5"
                    stroke="currentColor"
                    strokeWidth="1.5"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                />
            </svg>
        </div>
    );
}

export interface CheckboxProps extends Omit<ComponentProps<'input'>, 'type'> {
    label: ReactNode;
    description?: ReactNode;
}

export function Checkbox({ label, description, className, id, ...props }: CheckboxProps) {
    return (
        <label htmlFor={id} className="flex cursor-pointer items-start gap-2.5">
            <input
                id={id}
                type="checkbox"
                className={cx('mt-0.5 size-4 shrink-0 accent-cloud', className)}
                {...props}
            />
            <span className="min-w-0">
                <span className="block text-sm text-ink">{label}</span>
                {description && <span className="mt-0.5 block text-xs text-body">{description}</span>}
            </span>
        </label>
    );
}

export interface SwitchProps {
    checked: boolean;
    onCheckedChange: (checked: boolean) => void;
    label: string;
    description?: string;
    disabled?: boolean;
    hideLabel?: boolean;
}

export function Switch({ checked, onCheckedChange, label, description, disabled, hideLabel }: SwitchProps) {
    return (
        <div className="flex items-start justify-between gap-4">
            {!hideLabel && (
                <div className="min-w-0">
                    <p className="text-sm font-medium text-ink">{label}</p>
                    {description && <p className="mt-0.5 text-xs text-body">{description}</p>}
                </div>
            )}
            <button
                type="button"
                role="switch"
                aria-checked={checked}
                aria-label={label}
                disabled={disabled}
                onClick={() => onCheckedChange(!checked)}
                className={cx(
                    'relative mt-0.5 inline-flex h-5 w-9 shrink-0 items-center rounded-full transition-colors duration-150',
                    'focus-visible:ring-2 focus-visible:ring-cloud/35 focus-visible:ring-offset-2 focus-visible:ring-offset-surface focus-visible:outline-none',
                    'disabled:cursor-not-allowed disabled:opacity-50',
                    checked ? 'bg-cloud' : 'bg-shade-6',
                )}
            >
                <span
                    className={cx(
                        'size-3.5 rounded-full bg-white shadow-xs transition-transform duration-150',
                        checked ? 'translate-x-[18px]' : 'translate-x-[3px]',
                    )}
                />
            </button>
        </div>
    );
}
