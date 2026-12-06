import { Card, CardContent, CardHeader, CardTitle, Table, Td, Th, Tr } from '../../components/ui';
import { TenantSettingsLayout } from '../../components/tenant/TenantSettingsLayout';
import AppLayout from '../../layouts/AppLayout';

interface AuditEvent {
    id: number;
    created_at: string;
    actor_email: string;
    action: string;
    subject_type: string;
    subject_id: number | null;
    metadata: Record<string, unknown> | null;
}

interface Props {
    tenant: { slug: string; name: string };
    events: AuditEvent[];
}

export default function Audit({ tenant, events }: Props) {
    return (
        <AppLayout title="Audit log">
            <TenantSettingsLayout tenant={tenant} active="audit">
                <div className="mb-8">
                    <h1 className="text-xl font-semibold tracking-[-0.01em] text-zinc-900">Audit log</h1>
                    <p className="mt-1 text-[13px] text-zinc-500">The latest 50 changes recorded for this tenant.</p>
                </div>

                <Card>
                    <CardHeader>
                        <CardTitle>Recent activity</CardTitle>
                    </CardHeader>

                    {events.length === 0 ? (
                        <CardContent>
                            <p className="text-[13px] text-zinc-500">No audit events yet.</p>
                        </CardContent>
                    ) : (
                        <CardContent className="p-0">
                            <Table>
                                <thead>
                                    <tr>
                                        <Th>Time</Th>
                                        <Th>Actor</Th>
                                        <Th>Action</Th>
                                        <Th>Subject</Th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {events.map((event) => (
                                        <Tr key={event.id}>
                                            <Td className="font-mono text-[11px] whitespace-nowrap">
                                                {event.created_at.replace('T', ' ').slice(0, 19)}
                                            </Td>
                                            <Td className="text-xs">{event.actor_email || 'system'}</Td>
                                            <Td>
                                                <span className="font-mono text-xs text-zinc-900">{event.action}</span>
                                            </Td>
                                            <Td className="text-xs">
                                                {event.subject_type}
                                                {event.subject_id !== null ? ` #${event.subject_id}` : ''}
                                            </Td>
                                        </Tr>
                                    ))}
                                </tbody>
                            </Table>
                        </CardContent>
                    )}
                </Card>
            </TenantSettingsLayout>
        </AppLayout>
    );
}
