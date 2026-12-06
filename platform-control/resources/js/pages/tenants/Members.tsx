import { Avatar } from '../../components/ui/Avatar';
import { Badge } from '../../components/ui/Badge';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import { TenantSettingsLayout } from '../../components/tenant/TenantSettingsLayout';
import AppLayout from '../../layouts/AppLayout';

interface Member {
    id: number;
    name: string;
    email: string;
    provider: string;
    external_id: string | null;
}

interface RoleMembers {
    role: string;
    group: string;
    users: Member[];
}

interface Props {
    tenant: { slug: string; name: string };
    roles: RoleMembers[];
}

export default function Members({ tenant, roles }: Props) {
    return (
        <AppLayout title="Members">
            <TenantSettingsLayout tenant={tenant} active="members">
                <div className="mb-8">
                    <h1 className="text-xl font-semibold tracking-[-0.01em] text-zinc-900">Members</h1>
                    <p className="mt-1 text-[13px] text-zinc-500">
                        Access comes from identity-provider groups. This page is read-only.
                    </p>
                </div>

                <div className="grid gap-4">
                    {roles.map((role) => (
                        <Card key={role.role}>
                            <CardHeader>
                                <div>
                                    <CardTitle className="flex items-center gap-2">
                                        <Badge tone="neutral">{role.role}</Badge>
                                        <span className="font-mono text-xs text-zinc-500">{role.group}</span>
                                    </CardTitle>
                                </div>
                                <span className="text-xs text-zinc-500">
                                    {role.users.length} {role.users.length === 1 ? 'member' : 'members'}
                                </span>
                            </CardHeader>

                            <CardContent>
                                {role.users.length === 0 ? (
                                    <p className="text-[13px] text-zinc-500">
                                        No one has signed in with this group yet.
                                    </p>
                                ) : (
                                    <ul className="divide-y divide-zinc-100">
                                        {role.users.map((member) => (
                                            <li
                                                key={member.id}
                                                className="flex items-center gap-3 py-2.5 first:pt-0 last:pb-0"
                                            >
                                                <Avatar letter={member.name} tone="zinc" size="sm" />
                                                <div className="min-w-0">
                                                    <p className="truncate text-[13px] font-medium text-zinc-900">
                                                        {member.name}
                                                    </p>
                                                    <p className="truncate text-xs text-zinc-500">{member.email}</p>
                                                </div>
                                                <span className="ml-auto text-[11px] text-zinc-400">
                                                    {member.provider}
                                                </span>
                                            </li>
                                        ))}
                                    </ul>
                                )}
                            </CardContent>
                        </Card>
                    ))}
                </div>
            </TenantSettingsLayout>
        </AppLayout>
    );
}
