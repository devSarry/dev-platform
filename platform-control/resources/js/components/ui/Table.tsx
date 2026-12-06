import type { ComponentProps } from 'react';

import { cx } from './cx';

export function Table({ className, ...props }: ComponentProps<'table'>) {
    return (
        <div className="overflow-x-auto">
            <table className={cx('w-full border-collapse text-left text-sm', className)} {...props} />
        </div>
    );
}

export function Tr({ className, ...props }: ComponentProps<'tr'>) {
    return <tr className={cx('border-b border-rule last:border-0', className)} {...props} />;
}

export function Th({ className, ...props }: ComponentProps<'th'>) {
    return (
        <th
            className={cx('px-5 py-2.5 text-[11px] font-semibold tracking-wider text-muted uppercase', className)}
            {...props}
        />
    );
}

export function Td({ className, ...props }: ComponentProps<'td'>) {
    return <td className={cx('px-5 py-3 align-middle text-body', className)} {...props} />;
}
