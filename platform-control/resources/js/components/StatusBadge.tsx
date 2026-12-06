import { Badge, type BadgeTone } from './ui';

const tones: Record<string, BadgeTone> = {
    ready: 'positive',
    failed: 'danger',
    provisioning: 'warning',
    pending: 'warning',
    unknown: 'neutral',
};

export function StatusBadge({ status }: { status: string }) {
    return (
        <Badge tone={tones[status] ?? 'neutral'} dot>
            {status}
        </Badge>
    );
}
