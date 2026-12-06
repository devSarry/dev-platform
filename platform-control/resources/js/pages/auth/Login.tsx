import { Form, usePage } from '@inertiajs/react';

import { Badge, Button, Card, CardContent, CardDescription, CardHeader, CardTitle } from '../../components/ui';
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
    identities?: Identity[];
}

export default function Login({ provider, identities = [] }: Props) {
    const { app } = usePage<SharedProps>().props;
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
                            <CardTitle>Sign in as</CardTitle>
                            <CardDescription>
                                {staticProvider
                                    ? 'Development identities come from dev-identities.yaml.'
                                    : 'Your identity provider decides which tenants you can see.'}
                            </CardDescription>
                        </div>
                    </CardHeader>

                    <CardContent>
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

                                    <div className="mt-6 border-t border-rule pt-4">
                                        <Button type="button" variant="secondary" className="w-full" disabled>
                                            Sign in with Keycloak / Entra
                                        </Button>
                                        <p className="mt-2 text-center text-xs text-zinc-500">
                                            Single sign-on is available when the OIDC provider is configured.
                                        </p>
                                    </div>
                                </>
                            )}
                        </Form>
                    </CardContent>
                </Card>
            </div>
        </div>
    );
}
