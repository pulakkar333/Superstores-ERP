import type { ReactNode } from 'react';
import { cn } from '@/lib/utils';

const tones = {
    neutral: 'bg-raised text-muted ring-line',
    success: 'bg-accent-soft text-accent ring-accent/20',
    warning: 'bg-warning-soft text-warning ring-warning/25',
    danger: 'bg-danger-soft text-danger ring-danger/20',
    info: 'bg-info-soft text-info ring-info/20',
};

export type Tone = keyof typeof tones;

export function Badge({ tone = 'neutral', children }: { tone?: Tone; children: ReactNode }) {
    return (
        <span
            className={cn(
                'inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-[11px] font-medium whitespace-nowrap ring-1 ring-inset',
                tones[tone],
            )}
        >
            {children}
        </span>
    );
}

const statuses: Record<string, Tone> = {
    active: 'success',
    inactive: 'neutral',
    suspended: 'danger',
    sent: 'success',
    failed: 'danger',
    showing: 'success',
    scheduled: 'info',
};

export function StatusBadge({ status }: { status: string }) {
    return (
        <Badge tone={statuses[status] ?? 'neutral'}>
            <span className="capitalize">{status}</span>
        </Badge>
    );
}
