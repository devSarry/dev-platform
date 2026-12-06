import { X } from 'lucide-react';
import { useEffect } from 'react';
import type { ReactNode } from 'react';

interface SheetProps {
    open: boolean;
    onClose: () => void;
    title: ReactNode;
    description?: ReactNode;
    tabs?: ReactNode;
    children: ReactNode;
    footer?: ReactNode;
}

export function Sheet({ open, onClose, title, description, tabs, children, footer }: SheetProps) {
    useEffect(() => {
        if (!open) {
            return;
        }

        function onKeyDown(event: KeyboardEvent) {
            if (event.key === 'Escape') {
                onClose();
            }
        }

        window.addEventListener('keydown', onKeyDown);
        return () => window.removeEventListener('keydown', onKeyDown);
    }, [open, onClose]);

    if (!open) {
        return null;
    }

    return (
        <div className="fixed inset-0 z-50 flex justify-end">
            <div className="absolute inset-0 bg-zinc-900/20" onClick={onClose} aria-hidden="true" />

            <div
                role="dialog"
                aria-modal="true"
                className="relative m-3 flex w-full max-w-[600px] flex-col overflow-hidden rounded-xl bg-white shadow-2xl"
            >
                <div className="flex items-start justify-between gap-4 border-b border-zinc-200 px-6 py-5">
                    <div className="min-w-0">
                        <h2 className="text-lg font-medium tracking-[-0.01em] text-zinc-900">{title}</h2>
                        {description && <div className="mt-1 text-[13px] text-zinc-500">{description}</div>}
                    </div>
                    <button
                        type="button"
                        onClick={onClose}
                        aria-label="Close"
                        className="flex size-8 shrink-0 items-center justify-center rounded-md text-zinc-400 hover:bg-zinc-100 hover:text-zinc-700"
                    >
                        <X className="size-4" />
                    </button>
                </div>

                {tabs && <div className="border-b border-zinc-200 px-6">{tabs}</div>}

                <div className="min-h-0 flex-1 overflow-y-auto px-6 py-5">{children}</div>

                {footer && (
                    <div className="flex items-center justify-end gap-3 border-t border-zinc-200 bg-white px-6 py-4">
                        {footer}
                    </div>
                )}
            </div>
        </div>
    );
}
