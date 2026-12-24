import { Inbox, Lock, TriangleAlert } from 'lucide-react';
import type { ReactNode } from 'react';
import { cn } from '@/lib/utils';

export function EmptyState({ title, children }: { title: string; children?: ReactNode }) {
    return (
        <div className="flex flex-col items-center gap-2 px-6 py-12 text-center">
            <Inbox className="size-6 text-muted" aria-hidden />
            <p className="text-[14px] font-medium text-ink">{title}</p>
            {children && <div className="max-w-sm text-[13px] text-muted">{children}</div>}
        </div>
    );
}

const notices = {
    info: 'border-info/25 bg-info-soft text-info',
    warning: 'border-warning/30 bg-warning-soft text-warning',
    danger: 'border-danger/25 bg-danger-soft text-danger',
};

export function Notice({
    tone = 'info',
    title,
    children,
    action,
}: {
    tone?: keyof typeof notices;
    title?: string;
    children?: ReactNode;
    action?: ReactNode;
}) {
    return (
        <div
            role={tone === 'danger' ? 'alert' : 'status'}
            className={cn('flex flex-wrap items-center gap-x-3 gap-y-2 rounded-md border px-3 py-2', notices[tone])}
        >
            <TriangleAlert className="size-4 shrink-0" aria-hidden />
            <div className="min-w-0 flex-1 text-[13px]">
                {title && <p className="font-semibold">{title}</p>}
                {children && <div className="text-ink">{children}</div>}
            </div>
            {action}
        </div>
    );
}

export function ReadOnlyNotice({ children }: { children?: ReactNode }) {
    return (
        <p className="flex items-center gap-2 rounded-md border border-line bg-raised px-3 py-2 text-[13px] text-muted">
            <Lock className="size-3.5 shrink-0" aria-hidden />
            {children ?? 'You can view this page but not change it.'}
        </p>
    );
}

export function Skeleton({ rows = 6 }: { rows?: number }) {
    return (
        <div className="animate-pulse space-y-2 p-4" role="status" aria-label="Loading">
            {Array.from({ length: rows }, (_, index) => (
                <div key={index} className="h-7 rounded bg-raised" />
            ))}
        </div>
    );
}
