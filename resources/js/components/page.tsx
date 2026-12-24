import type { ReactNode } from 'react';
import { cn } from '@/lib/utils';

export function PageHeader({
    title,
    description,
    actions,
}: {
    title: string;
    description?: ReactNode;
    actions?: ReactNode;
}) {
    return (
        <header className="flex flex-wrap items-end justify-between gap-3">
            <div className="min-w-0">
                <h1 className="text-[20px] leading-tight font-semibold tracking-tight">{title}</h1>
                {description && <p className="mt-1 max-w-[70ch] text-[13px] text-muted">{description}</p>}
            </div>
            {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
        </header>
    );
}

export function Panel({
    title,
    description,
    actions,
    children,
    className,
    flush,
}: {
    title?: string;
    description?: ReactNode;
    actions?: ReactNode;
    children: ReactNode;
    className?: string;
    flush?: boolean;
}) {
    return (
        <section className={cn('rounded-lg border border-line bg-surface', className)}>
            {title && (
                <div className="flex flex-wrap items-center justify-between gap-2 border-b border-line px-4 py-2.5">
                    <div>
                        <h2 className="text-[14px] font-semibold">{title}</h2>
                        {description && <p className="text-[12px] text-muted">{description}</p>}
                    </div>
                    {actions}
                </div>
            )}
            <div className={flush ? undefined : 'p-4'}>{children}</div>
        </section>
    );
}
