import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { cx } from '../ui/cx';
import type { TenantRef } from '../../types';

type Section = 'general' | 'notifications' | 'alerts' | 'members' | 'audit';

const sections: { key: Section; label: string; path: string }[] = [
    { key: 'general', label: 'General', path: '' },
    { key: 'notifications', label: 'Notifications', path: '/notifications' },
    { key: 'alerts', label: 'Alerts', path: '/alerts' },
    { key: 'members', label: 'Members', path: '/members' },
    { key: 'audit', label: 'Audit log', path: '/audit' },
];

export function TenantSettingsLayout({
    tenant,
    active,
    children,
}: {
    tenant: TenantRef;
    active: Section;
    children: ReactNode;
}) {
    const base = `/tenants/${tenant.slug}/settings`;

    return (
        <div className="grid gap-10 lg:grid-cols-[190px_minmax(0,1fr)]">
            <aside>
                <p className="px-3 text-[15px] font-semibold tracking-[-0.01em] text-zinc-900">Settings</p>
                <p className="mt-4 px-3 text-[11px] font-medium tracking-wide text-zinc-400 uppercase">Tenant</p>
                <nav className="mt-1.5 space-y-0.5">
                    {sections.map((section) => (
                        <Link
                            key={section.key}
                            href={`${base}${section.path}`}
                            className={cx(
                                'flex h-9 items-center rounded-md px-3 text-[13px] transition-colors',
                                section.key === active
                                    ? 'bg-zinc-100 font-medium text-zinc-900'
                                    : 'text-zinc-600 hover:bg-zinc-50 hover:text-zinc-900',
                            )}
                        >
                            {section.label}
                        </Link>
                    ))}
                </nav>
            </aside>

            <section className="min-w-0">{children}</section>
        </div>
    );
}
