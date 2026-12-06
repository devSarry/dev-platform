import { Link } from '@inertiajs/react';
import { ChevronDown } from 'lucide-react';
import type { ReactNode } from 'react';

import { cx } from './cx';

export function Dropdown({
    label,
    children,
    align = 'left',
    chevron = true,
    className,
}: {
    label: ReactNode;
    children: ReactNode;
    align?: 'left' | 'right';
    chevron?: boolean;
    className?: string;
}) {
    return (
        <details className={cx('group relative', className)}>
            <summary className="flex cursor-pointer list-none items-center gap-1 [&::-webkit-details-marker]:hidden">
                {label}
                {chevron && (
                    <ChevronDown className="size-3.5 text-zinc-400 transition-transform group-open:rotate-180" />
                )}
            </summary>
            <div
                className={cx(
                    'absolute top-full z-30 mt-2 min-w-56 overflow-hidden rounded-lg border border-zinc-200 bg-white p-1 shadow-lg',
                    align === 'right' ? 'right-0' : 'left-0',
                )}
            >
                {children}
            </div>
        </details>
    );
}

export function DropdownLink({ href, children }: { href: string; children: ReactNode }) {
    return (
        <Link
            href={href}
            onClick={(event) => event.currentTarget.closest('details')?.removeAttribute('open')}
            className="flex items-center gap-2 rounded-md px-2.5 py-1.5 text-[13px] text-zinc-700 transition-colors hover:bg-zinc-100 hover:text-zinc-900"
        >
            {children}
        </Link>
    );
}

export function DropdownAction({ onClick, children }: { onClick: () => void; children: ReactNode }) {
    return (
        <button
            type="button"
            onClick={(event) => {
                event.currentTarget.closest('details')?.removeAttribute('open');
                onClick();
            }}
            className="flex w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-left text-[13px] text-zinc-700 transition-colors hover:bg-zinc-100 hover:text-zinc-900"
        >
            {children}
        </button>
    );
}

export function DropdownSeparator() {
    return <div className="my-1 h-px bg-zinc-100" />;
}
