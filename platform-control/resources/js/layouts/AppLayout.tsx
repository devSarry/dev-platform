import { Form, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { Alert, Badge, Button } from '../components/ui';
import { cx } from '../components/ui/cx';
import type { SharedProps } from '../types';

interface Props {
    children: ReactNode;
    title?: string;
}

export default function AppLayout({ children, title }: Props) {
    const page = usePage<SharedProps>();
    const { app, auth, flash, nav } = page.props;
    const user = auth.user;
    const url = page.url.split('?')[0];
    const roles = Array.from(new Set(nav.tenants.flatMap((tenant) => tenant.roles)));

    return (
        <div className="min-h-screen bg-surface text-ink">
            <aside className="fixed inset-y-0 left-0 flex w-60 flex-col border-r border-rule bg-surface-raised">
                <div className="flex h-16 items-center gap-2.5 border-b border-rule px-5">
                    <span className="flex size-7 items-center justify-center rounded-md bg-shade-12 text-[11px] font-bold text-shade-1">
                        DP
                    </span>
                    <span className="truncate text-sm font-semibold tracking-[-0.01em]">{app.name}</span>
                </div>

                <nav className="flex-1 space-y-6 overflow-y-auto px-3 py-5">
                    <div className="space-y-1">
                        <NavLink href="/" active={url === '/'}>
                            Dashboard
                        </NavLink>
                    </div>

                    <div>
                        <p className="px-3 pb-2 text-[11px] font-semibold tracking-wider text-muted uppercase">
                            Tenants
                        </p>

                        {nav.tenants.length === 0 ? (
                            <p className="px-3 text-xs text-body">No tenants yet</p>
                        ) : (
                            <div className="space-y-1">
                                {nav.tenants.map((tenant) => (
                                    <NavLink
                                        key={tenant.slug}
                                        href={`/tenants/${tenant.slug}`}
                                        active={url.startsWith(`/tenants/${tenant.slug}`)}
                                    >
                                        {tenant.name}
                                    </NavLink>
                                ))}
                            </div>
                        )}
                    </div>
                </nav>
            </aside>

            <div className="pl-60">
                <header className="sticky top-0 z-20 flex h-16 items-center justify-between gap-4 border-b border-rule bg-surface/90 px-6 backdrop-blur">
                    <h1 className="truncate text-sm font-semibold">{title ?? app.name}</h1>

                    <div className="flex items-center gap-4">
                        <div className="hidden items-center gap-1.5 sm:flex">
                            {roles.length === 0 ? (
                                <span className="text-xs text-body">No roles</span>
                            ) : (
                                roles.map((role) => (
                                    <Badge key={role} tone="neutral">
                                        {role}
                                    </Badge>
                                ))
                            )}
                        </div>

                        <div className="flex items-center gap-3 border-l border-rule pl-4">
                            <div className="text-right">
                                <p className="text-sm leading-5 font-medium">{user?.name}</p>
                                <p className="text-[11px] leading-4 text-body">{user?.email}</p>
                            </div>

                            <Form action="/logout" method="post">
                                {({ processing }) => (
                                    <Button type="submit" variant="ghost" size="sm" disabled={processing}>
                                        Sign out
                                    </Button>
                                )}
                            </Form>
                        </div>
                    </div>
                </header>

                <main className="mx-auto w-full max-w-6xl px-6 py-8">
                    {typeof flash.status === 'string' && flash.status !== '' && (
                        <Alert tone="positive" className="mb-6">
                            {flash.status}
                        </Alert>
                    )}
                    {children}
                </main>
            </div>
        </div>
    );
}

function NavLink({ href, active, children }: { href: string; active: boolean; children: ReactNode }) {
    return (
        <Link
            href={href}
            className={cx(
                'flex h-9 items-center rounded-md px-3 text-sm font-medium transition-colors',
                active ? 'bg-shade-3 text-ink' : 'text-body hover:bg-shade-2 hover:text-ink',
            )}
        >
            {children}
        </Link>
    );
}
