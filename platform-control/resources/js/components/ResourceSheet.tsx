import { router } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import type { EnvironmentResource } from '../types';
import { Button } from './ui/Button';
import { Sheet } from './ui/Sheet';
import { cx } from './ui/cx';
import { ResourceStatus, resourceDetailRows, resourceMeta } from './resources';

type Tab = 'overview' | 'credentials' | 'danger';

export function ResourceSheet({
    resource,
    environmentName,
    envPath,
    canRotate,
    canDetach,
    onClose,
}: {
    resource: EnvironmentResource | null;
    environmentName: string;
    envPath: string;
    canRotate: boolean;
    canDetach: boolean;
    onClose: () => void;
}) {
    const [tab, setTab] = useState<Tab>('overview');
    const [confirmingRotate, setConfirmingRotate] = useState(false);
    const [confirmation, setConfirmation] = useState('');

    useEffect(() => {
        setTab('overview');
        setConfirmingRotate(false);
        setConfirmation('');
    }, [resource?.id]);

    if (!resource) {
        return null;
    }

    const meta = resourceMeta(resource.kind);
    const rows = resourceDetailRows(resource);

    function rotate() {
        router.put(
            `${envPath}/resources/${resource!.id}`,
            {},
            {
                preserveScroll: true,
                onSuccess: () => onClose(),
            },
        );
    }

    function detach() {
        router.delete(`${envPath}/resources/${resource!.id}`, {
            preserveScroll: true,
            onSuccess: () => onClose(),
        });
    }

    return (
        <Sheet
            open
            onClose={onClose}
            title={`${meta.title} · ${environmentName}`}
            description="Changes apply immediately. The platform rolls the environment when values change."
            footer={
                <>
                    <span className="mr-auto text-[12px] text-zinc-500">
                        {resource.status === 'ready' ? 'Ready' : 'Applying…'}
                    </span>
                    <Button variant="secondary" onClick={onClose}>
                        Close
                    </Button>
                </>
            }
        >
            <div className="-mt-1 mb-5 flex gap-6 border-b border-zinc-200">
                {(
                    [
                        ['overview', 'Overview'],
                        ['credentials', 'Credentials'],
                        ['danger', 'Danger zone'],
                    ] as const
                ).map(([value, label]) => (
                    <button
                        key={value}
                        type="button"
                        onClick={() => setTab(value)}
                        className={cx(
                            '-mb-px border-b-2 pb-2.5 text-[13px] font-medium transition-colors',
                            tab === value
                                ? 'border-zinc-900 text-zinc-900'
                                : 'border-transparent text-zinc-500 hover:text-zinc-900',
                        )}
                    >
                        {label}
                    </button>
                ))}
            </div>

            {tab === 'overview' && (
                <div className="space-y-6">
                    <section>
                        <h3 className="text-[13px] font-medium text-zinc-900">Connection</h3>
                        <div className="mt-2 overflow-hidden rounded-lg border border-zinc-200">
                            {rows.map((row, index) => (
                                <div
                                    key={row.label}
                                    className={cx(
                                        'flex items-start justify-between gap-6 px-3.5 py-2.5',
                                        index > 0 && 'border-t border-zinc-100',
                                    )}
                                >
                                    <span className="shrink-0 text-[13px] text-zinc-500">{row.label}</span>
                                    <span className="min-w-0 truncate text-right font-mono text-[12px] text-zinc-900">
                                        {row.value}
                                    </span>
                                </div>
                            ))}
                            <div className="flex items-center justify-between gap-6 border-t border-zinc-100 px-3.5 py-2.5">
                                <span className="text-[13px] text-zinc-500">Status</span>
                                <ResourceStatus resource={resource} />
                            </div>
                        </div>
                    </section>

                    <section>
                        <h3 className="text-[13px] font-medium text-zinc-900">Injected variables</h3>
                        <p className="mt-1 text-[12px] text-zinc-500">
                            These variables reach the app through its ConfigMap and ExternalSecret. Secret values never
                            leave the platform.
                        </p>

                        <div className="mt-3 flex flex-wrap gap-1.5">
                            {resource.env.length === 0 && resource.secret_names.length === 0 && (
                                <span className="text-[12px] text-zinc-400">No variables yet.</span>
                            )}
                            {resource.env.map((variable) => (
                                <span
                                    key={variable.name}
                                    className="max-w-full truncate rounded-md bg-zinc-100 px-1.5 py-0.5 font-mono text-[11px] text-zinc-700"
                                    title={`${variable.name}=${variable.value}`}
                                >
                                    {variable.name}={variable.value}
                                </span>
                            ))}
                            {resource.secret_names.map((name) => (
                                <span
                                    key={name}
                                    className="max-w-full truncate rounded-md border border-zinc-200 px-1.5 py-0.5 font-mono text-[11px] text-zinc-600"
                                    title="Secret value is never shown"
                                >
                                    {name}
                                </span>
                            ))}
                        </div>
                    </section>
                </div>
            )}

            {tab === 'credentials' && (
                <div className="space-y-4">
                    <div>
                        <h3 className="text-[13px] font-medium text-zinc-900">Rotate credentials</h3>
                        <p className="mt-1 text-[13px] text-zinc-500">
                            Issue new credentials for this {meta.title.toLowerCase()}. The previous values stop working,
                            the app receives the new ones through its ExternalSecret, and a new revision rolls.
                        </p>
                    </div>

                    {!canRotate ? (
                        <p className="rounded-lg border border-zinc-200 bg-zinc-50 px-3.5 py-3 text-[12px] text-zinc-500">
                            Only owners, developers outside production, and production deployers can rotate credentials.
                        </p>
                    ) : confirmingRotate ? (
                        <div className="rounded-lg border border-zinc-200 bg-zinc-50 px-3.5 py-3">
                            <p className="text-[13px] text-zinc-700">
                                Rotate now? Existing connections keep working until the new revision is live.
                            </p>
                            <div className="mt-3 flex justify-end gap-2">
                                <Button variant="secondary" size="sm" onClick={() => setConfirmingRotate(false)}>
                                    Cancel
                                </Button>
                                <Button size="sm" onClick={rotate}>
                                    Rotate credentials
                                </Button>
                            </div>
                        </div>
                    ) : (
                        <Button variant="secondary" onClick={() => setConfirmingRotate(true)}>
                            Rotate credentials
                        </Button>
                    )}
                </div>
            )}

            {tab === 'danger' && (
                <div className="space-y-4">
                    <div>
                        <h3 className="text-[13px] font-medium text-red-600">Detach {meta.title.toLowerCase()}</h3>
                        <p className="mt-1 text-[13px] text-zinc-500">
                            Detaching deprovisions the {meta.title.toLowerCase()}, deletes its credentials and removes
                            its variables from the environment. This cannot be undone.
                        </p>
                    </div>

                    {!canDetach ? (
                        <p className="rounded-lg border border-zinc-200 bg-zinc-50 px-3.5 py-3 text-[12px] text-zinc-500">
                            Only tenant owners can detach resources.
                        </p>
                    ) : (
                        <div className="rounded-lg border border-red-200 bg-red-50/50 px-3.5 py-3">
                            <label htmlFor="detach-confirmation" className="text-[13px] text-zinc-700">
                                Type <span className="font-mono text-[12px] text-zinc-900">{resource.kind}</span> to
                                confirm.
                            </label>
                            <input
                                id="detach-confirmation"
                                value={confirmation}
                                onChange={(event) => setConfirmation(event.target.value)}
                                autoComplete="off"
                                className="mt-2 h-9 w-full rounded-md border border-zinc-300 bg-white px-3 text-[13px] text-zinc-900 outline-none focus:border-zinc-500 focus:ring-2 focus:ring-zinc-200"
                            />
                            <div className="mt-3 flex justify-end">
                                <Button
                                    variant="danger"
                                    size="sm"
                                    disabled={confirmation !== resource.kind}
                                    onClick={detach}
                                >
                                    Detach {meta.title.toLowerCase()}
                                </Button>
                            </div>
                        </div>
                    )}
                </div>
            )}
        </Sheet>
    );
}
