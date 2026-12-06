import { Form, usePage } from '@inertiajs/react';

import { Alert, Badge, Button, Card, CardContent, CardDescription, CardHeader, CardTitle } from '../../components/ui';
import type { SharedProps } from '../../types';

interface Identity {
    id: string;
    email: string;
    name: string;
    groups: string[];
    provider: string;
}

interface Props {
    provider: string;
    providerLabel?: string;
    identities?: Identity[];
}

export default function Login({ provider, providerLabel, identities = [] }: Props) {
    const { app, flash } = usePage<SharedProps>().props;
    const staticProvider = provider === 'static';

    return (
        <div className="flex min-h-screen items-center justify-center bg-zinc-50 px-6 py-12">
            <div className="w-full max-w-xl">
                <div className="mb-6 text-center">
                    <span className="text-[11px] font-semibold tracking-wider text-zinc-400 uppercase">{app.name}</span>
                    <h1 className="mt-2 text-2xl font-semibold tracking-[-0.02em]">
                        Sign in to the developer platform
                    </h1>
                    <p className="mt-1.5 text-sm text-zinc-500">
                        {staticProvider
                            ? 'Choose a local development identity to continue.'
                            : 'Continue with your organization account.'}
                    </p>
                </div>

                <Card>
                    <CardHeader>
                        <div>
                            <CardTitle>{staticProvider ? 'Sign in as' : 'Single sign-on'}</CardTitle>
                            <CardDescription>
                                {staticProvider
                                    ? 'Development identities come from dev-identities.yaml.'
                                    : `Your ${providerLabel ?? 'identity'} account decides which tenants you can see.`}
                            </CardDescription>
                        </div>
                    </CardHeader>

                    <CardContent>
                        {typeof flash.error === 'string' && flash.error !== '' && (
                            <Alert tone="danger" className="mb-4">
                                {flash.error}
                            </Alert>
                        )}

                        {staticProvider ? (
                            <Form action="/login" method="post">
                                {({ errors, processing }) => (
                                    <>
                                        <div className="space-y-2">
                                            {identities.map((identity) => (
                                                <Button
                                                    key={identity.id}
                                                    type="submit"
                                                    name="id"
                                                    value={identity.id}
                                                    variant="secondary"
                                                    size="auto"
                                                    disabled={processing}
                                                    className="w-full justify-between text-left"
                                                >
                                                    <span className="min-w-0">
                                                        <span className="block text-sm font-medium text-zinc-900">
                                                            {identity.name}
                                                        </span>
                                                        <span className="block text-xs text-zinc-500">
                                                            {identity.email}
                                                        </span>
                                                        <span className="mt-2 flex flex-wrap gap-1.5">
                                                            {identity.groups.length === 0 ? (
                                                                <Badge tone="neutral">no groups</Badge>
                                                            ) : (
                                                                identity.groups.map((group) => (
                                                                    <Badge key={group} tone="cloud">
                                                                        {group}
                                                                    </Badge>
                                                                ))
                                                            )}
                                                        </span>
                                                    </span>
                                                    <span className="shrink-0 text-xs font-medium text-zinc-500">
                                                        Sign in
                                                    </span>
                                                </Button>
                                            ))}
                                        </div>

                                        {errors.id && <p className="mt-3 text-xs text-danger">{errors.id}</p>}
                                    </>
                                )}
                            </Form>
                        ) : (
                            <div>
                                <a
                                    href="/auth/redirect"
                                    className="inline-flex h-10 w-full items-center justify-center rounded-md bg-blue-600 px-5 text-sm font-medium text-white shadow-sm transition-colors hover:bg-blue-700 focus-visible:ring-2 focus-visible:ring-cloud/35 focus-visible:ring-offset-2 focus-visible:outline-none"
                                >
                                    Sign in with {providerLabel ?? 'SSO'}
                                </a>
                                <p className="mt-3 text-center text-xs text-zinc-500">
                                    You will be redirected to {providerLabel ?? 'your identity provider'} to sign in.
                                </p>
                            </div>
                        )}
                    </CardContent>
                </Card>
            </div>
        </div>
    );
}
