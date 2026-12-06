import { BellRing } from 'lucide-react';

import { Badge } from '../ui/Badge';
import type { ActiveAlert, AlertRuleSummary, TenantRef } from '../../types';

export function AlertsView({
    alerts,
    rules,
    error,
    tenant,
    applicationSlug,
    environment,
}: {
    alerts: ActiveAlert[];
    rules: AlertRuleSummary[];
    error: string;
    tenant: TenantRef;
    applicationSlug: string;
    environment: string;
}) {
    return (
        <div className="space-y-6">
            <section className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                <div className="flex items-center justify-between gap-3 border-b border-zinc-200 bg-zinc-50 px-5 py-3.5">
                    <h2 className="text-[14px] font-medium text-zinc-900">Active alerts</h2>
                    <span className="text-[12px] text-zinc-500">
                        {alerts.length === 0 ? 'Nothing firing' : `${alerts.length} firing`}
                    </span>
                </div>

                {error !== '' && (
                    <div className="border-b border-amber-200 bg-amber-50 px-5 py-2.5 text-[12px] text-amber-800">
                        Active alerts are temporarily unavailable.
                    </div>
                )}

                {alerts.length === 0 ? (
                    <div className="px-5 py-10 text-center">
                        <BellRing className="mx-auto size-5 text-zinc-400" />
                        <p className="mt-3 text-[13px] font-medium text-zinc-900">No active alerts</p>
                        <p className="mt-1 text-[12px] text-zinc-500">
                            {applicationSlug} · {environment} is within its thresholds.
                        </p>
                    </div>
                ) : (
                    <ul className="divide-y divide-zinc-100">
                        {alerts.map((alert, index) => (
                            <li key={index} className="flex items-start gap-3 px-5 py-3.5">
                                <span className={severityDot(alert.severity)} />
                                <div className="min-w-0">
                                    <p className="text-[13px] font-medium text-zinc-900">{alert.title}</p>
                                    {alert.description && (
                                        <p className="mt-0.5 text-[12px] text-zinc-500">{alert.description}</p>
                                    )}
                                    <p className="mt-0.5 text-[12px] text-zinc-400">
                                        Since {new Date(alert.since).toLocaleString()}
                                    </p>
                                </div>
                            </li>
                        ))}
                    </ul>
                )}
            </section>

            <section className="overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm">
                <div className="flex flex-wrap items-center justify-between gap-3 border-b border-zinc-200 bg-zinc-50 px-5 py-3.5">
                    <h2 className="text-[14px] font-medium text-zinc-900">Rules</h2>
                    <a
                        href={`/tenants/${tenant.slug}/settings/alerts`}
                        className="text-[12px] font-medium text-blue-600 hover:text-blue-700"
                    >
                        Manage in tenant settings
                    </a>
                </div>

                <table className="w-full border-collapse text-left">
                    <thead>
                        <tr className="border-b border-zinc-100">
                            <th className="px-5 py-2.5 text-[12px] font-medium text-zinc-500">Rule</th>
                            <th className="px-5 py-2.5 text-[12px] font-medium text-zinc-500">Condition</th>
                            <th className="w-28 px-5 py-2.5 text-[12px] font-medium text-zinc-500">Severity</th>
                            <th className="w-24 px-5 py-2.5 text-[12px] font-medium text-zinc-500">Status</th>
                        </tr>
                    </thead>
                    <tbody>
                        {rules.map((rule) => (
                            <tr key={rule.id} className="border-b border-zinc-100 last:border-0">
                                <td className="px-5 py-3 text-[13px] text-zinc-900">{rule.name}</td>
                                <td className="max-w-0 px-5 py-3">
                                    <p className="truncate font-mono text-[12px] text-zinc-600" title={rule.condition}>
                                        {rule.condition}
                                    </p>
                                </td>
                                <td className="px-5 py-3">
                                    <Badge tone={rule.severity === 'critical' ? 'danger' : 'warning'} dot>
                                        {rule.severity}
                                    </Badge>
                                </td>
                                <td className="px-5 py-3 text-[12px] text-zinc-500">
                                    {!rule.enabled
                                        ? 'Disabled'
                                        : rule.muted_until && new Date(rule.muted_until).getTime() > Date.now()
                                          ? 'Muted'
                                          : 'On'}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </section>
        </div>
    );
}

function severityDot(severity: string): string {
    switch (severity) {
        case 'critical':
        case 'error':
            return 'mt-1.5 size-2 shrink-0 rounded-full bg-red-500';
        case 'warning':
            return 'mt-1.5 size-2 shrink-0 rounded-full bg-amber-500';
        default:
            return 'mt-1.5 size-2 shrink-0 rounded-full bg-zinc-400';
    }
}
