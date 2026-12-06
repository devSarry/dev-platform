import { Form, Link, usePage } from '@inertiajs/react';
import { Boxes, Search } from 'lucide-react';
import type { ReactNode } from 'react';

import { Avatar, EnvSquare } from '../components/ui/Avatar';
import { Badge } from '../components/ui/Badge';
import { Dropdown, DropdownLink, DropdownSeparator } from '../components/ui/Dropdown';
import type { SharedProps } from '../types';

interface Props {
    children: ReactNode;
    title?: string;
}

interface Tab {
    label: string;
    href: string;
}

export default function AppLayout({ children, title }: Props) {
    const page = usePage<SharedProps>();
    const { app, auth, flash, nav } = page.props;
    const url = page.url.split('?')[0];

    const tenant = nav.tenant;
    const application = nav.app;
    const environment = nav.env;

    const tenantBase = tenant ? `/tenants/${tenant.slug}` : '';
    const appBase = tenant && application ? `/tenants/${tenant.slug}/apps/${application.slug}` : '';
    const envBase = appBase && environment ? `${appBase}/envs/${environment.name}` : '';
    const tabs = buildTabs(url, tenantBase, appBase, envBase, Boolean(environment));

    return (
        <div className="min-h-screen bg-zinc-50 text-zinc-900">
            <header className="border-b border-zinc-200 bg-white">
                <div className="flex h-14 items-center justify-between gap-4 px-6">
                    <div className="flex min-w-0 items-center gap-4">
                        <Link href="/" aria-label={app.name} className="flex shrink-0 items-center">
                            <Boxes className="size-5 text-zinc-900" strokeWidth={2.2} />
                        </Link>

                        <nav className="flex min-w-0 items-center gap-2 text-sm">
                            {tenant && (
                                <Dropdown
                                    label={
                                        <span className="flex items-center gap-2 rounded-md px-1.5 py-1 hover:bg-zinc-100">
                                            <Avatar letter={tenant.name} tone="violet" size="sm" />
                                            <span className="max-w-40 truncate font-medium text-zinc-900">
                                                {tenant.name}
                                            </span>
                                        </span>
                                    }
                                >
                                    {nav.tenants.map((sibling) => (
                                        <DropdownLink key={sibling.slug} href={`/tenants/${sibling.slug}`}>
                                            <Avatar letter={sibling.name} tone="violet" size="sm" />
                                            <span className="truncate">{sibling.name}</span>
                                        </DropdownLink>
                                    ))}
                                    {auth.can?.createTenant && (
                                        <>
                                            <DropdownSeparator />
                                            <DropdownLink href="/tenants/create">+ New tenant</DropdownLink>
                                        </>
                                    )}
                                </Dropdown>
                            )}

                            {tenant && application && (
                                <>
                                    <span className="text-zinc-300">/</span>
                                    <Dropdown
                                        label={
                                            <span className="flex items-center gap-2 rounded-md px-1.5 py-1 hover:bg-zinc-100">
                                                <Avatar letter={application.name} tone="blue" size="sm" />
                                                <span className="max-w-48 truncate font-medium text-zinc-900">
                                                    {application.name}
                                                </span>
                                            </span>
                                        }
                                    >
                                        {nav.apps.map((sibling) => (
                                            <DropdownLink
                                                key={sibling.slug}
                                                href={`/tenants/${tenant.slug}/apps/${sibling.slug}`}
                                            >
                                                <Avatar letter={sibling.name} tone="blue" size="sm" />
                                                <span className="truncate">{sibling.name}</span>
                                            </DropdownLink>
                                        ))}
                                        {auth.can?.createApplication && (
                                            <>
                                                <DropdownSeparator />
                                                <DropdownLink href={`${tenantBase}/apps/create`}>
                                                    + New application
                                                </DropdownLink>
                                            </>
                                        )}
                                    </Dropdown>
                                </>
                            )}

                            {application && environment && (
                                <>
                                    <span className="text-zinc-300">·</span>
                                    <Dropdown
                                        label={
                                            <span className="flex items-center gap-2 rounded-md px-1.5 py-1 hover:bg-zinc-100">
                                                <EnvSquare tier={environment.tier} />
                                                <span className="font-medium text-zinc-700">{environment.name}</span>
                                            </span>
                                        }
                                    >
                                        {nav.envs.map((sibling) => (
                                            <DropdownLink
                                                key={sibling.name}
                                                href={`/tenants/${tenant?.slug}/apps/${application.slug}/envs/${sibling.name}`}
                                            >
                                                <EnvSquare tier={sibling.tier} />
                                                <span className="truncate">{sibling.name}</span>
                                                <span className="ml-auto text-[11px] text-zinc-400">
                                                    {sibling.tier}
                                                </span>
                                            </DropdownLink>
                                        ))}
                                        {auth.can?.createEnvironment && (
                                            <>
                                                <DropdownSeparator />
                                                <DropdownLink href={`${appBase}/envs/create`}>
                                                    + New environment
                                                </DropdownLink>
                                            </>
                                        )}
                                    </Dropdown>
                                </>
                            )}
                        </nav>
                    </div>

                    <div className="flex shrink-0 items-center gap-3">
                        <div className="hidden h-9 w-64 items-center gap-2 rounded-md border border-zinc-200 bg-white px-3 text-zinc-400 md:flex">
                            <Search className="size-4" />
                            <span className="flex-1 text-[13px]">Search</span>
                            <kbd className="rounded border border-zinc-200 bg-zinc-50 px-1.5 py-0.5 text-[10px] text-zinc-400">
                                Ctrl+K
                            </kbd>
                        </div>

                        <div className="h-6 w-px bg-zinc-200" />

                        <UserMenu />
                    </div>
                </div>

                {tabs.length > 0 && (
                    <div className="border-t border-zinc-100">
                        <div className="mx-auto flex max-w-[1150px] gap-7 px-6">
                            {tabs.map((tab) => {
                                const isBase = tab.href === envBase || tab.href === appBase || tab.href === tenantBase;
                                const active = isBase
                                    ? url === tab.href
                                    : url === tab.href || url.startsWith(`${tab.href}/`);

                                return (
                                    <Link
                                        key={tab.href}
                                        href={tab.href}
                                        className={`-mb-px border-b-2 py-3 text-[13px] font-medium transition-colors ${
                                            active
                                                ? 'border-zinc-900 text-zinc-900'
                                                : 'border-transparent text-zinc-500 hover:text-zinc-900'
                                        }`}
                                    >
                                        {tab.label}
                                    </Link>
                                );
                            })}
                        </div>
                    </div>
                )}
            </header>

            <main className="mx-auto w-full max-w-[1150px] px-6 pt-14 pb-20">
                {typeof flash.status === 'string' && flash.status !== '' && (
                    <div className="mb-6 rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-2.5 text-[13px] text-emerald-700">
                        {flash.status}
                    </div>
                )}
                {typeof flash.error === 'string' && flash.error !== '' && (
                    <div className="mb-6 rounded-lg border border-red-200 bg-red-50 px-4 py-2.5 text-[13px] text-red-700">
                        {flash.error}
                    </div>
                )}
                {title && <span className="sr-only">{title}</span>}
                {children}
            </main>
        </div>
    );
}

function buildTabs(url: string, tenantBase: string, appBase: string, envBase: string, hasEnv: boolean): Tab[] {
    if (hasEnv && envBase) {
        return [
            { label: 'Environment', href: envBase },
            { label: 'Deployments', href: `${envBase}/deployments` },
            { label: 'Commands', href: `${envBase}/commands` },
            { label: 'Monitoring', href: `${envBase}/monitoring` },
            { label: 'Manifests', href: `${envBase}/manifests` },
            { label: 'Settings', href: `${envBase}/settings` },
        ];
    }

    if (appBase && url.startsWith(appBase)) {
        return [
            { label: 'Environments', href: appBase },
            { label: 'Settings', href: `${appBase}/settings/edit` },
            { label: 'Manifests', href: `${appBase}/manifests` },
        ];
    }

    if (tenantBase && url.startsWith(tenantBase)) {
        return [
            { label: 'Overview', href: tenantBase },
            { label: 'Applications', href: `${tenantBase}/applications` },
            { label: 'Resources', href: `${tenantBase}/resources` },
            { label: 'Network', href: `${tenantBase}/network` },
            { label: 'Usage', href: `${tenantBase}/usage` },
            { label: 'Settings', href: `${tenantBase}/settings` },
        ];
    }

    return [];
}

function UserMenu() {
    const { auth } = usePage<SharedProps>().props;
    const user = auth.user;

    if (!user) {
        return null;
    }

    const initials = user.name
        .split(' ')
        .map((part) => part.charAt(0))
        .slice(0, 2)
        .join('')
        .toUpperCase();

    return (
        <details className="group relative">
            <summary className="flex cursor-pointer list-none items-center rounded-full [&::-webkit-details-marker]:hidden">
                <span className="flex size-8 items-center justify-center rounded-full bg-zinc-900 text-[11px] font-semibold text-white">
                    {initials}
                </span>
            </summary>

            <div className="absolute top-full right-0 z-30 mt-2 w-64 overflow-hidden rounded-lg border border-zinc-200 bg-white p-3 shadow-lg">
                <p className="text-sm font-medium text-zinc-900">{user.name}</p>
                <p className="mt-0.5 truncate text-xs text-zinc-500">{user.email}</p>

                {user.groups.length > 0 && (
                    <div className="mt-2 flex flex-wrap gap-1">
                        {user.groups.map((group) => (
                            <Badge key={group} tone="neutral" className="text-[10px]">
                                {group}
                            </Badge>
                        ))}
                    </div>
                )}

                <div className="mt-3 border-t border-zinc-100 pt-2">
                    <Form action="/logout" method="post">
                        {({ processing }) => (
                            <button
                                type="submit"
                                disabled={processing}
                                className="w-full rounded-md px-2 py-1.5 text-left text-[13px] text-zinc-700 hover:bg-zinc-100"
                            >
                                Sign out
                            </button>
                        )}
                    </Form>
                </div>
            </div>
        </details>
    );
}
