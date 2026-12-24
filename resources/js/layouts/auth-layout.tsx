import { usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { useCompanyTheme } from '@/hooks/use-company-theme';
import { useTheme } from '@/hooks/use-theme';

export default function AuthLayout({ children }: { children: ReactNode }) {
    const { props, flash } = usePage();
    const status = flash.status ?? props.status;
    useTheme('system');
    useCompanyTheme('');

    return (
        <div className="flex min-h-dvh flex-col bg-canvas text-ink sm:items-center sm:justify-center sm:p-6">
            <div className="w-full overflow-hidden bg-surface sm:max-w-sm sm:rounded-lg sm:border sm:border-line">
                <p className="bg-side px-6 py-4 text-[15px] font-semibold tracking-wide text-white">{props.name}</p>
                <main className="px-6 py-6">
                    {status && (
                        <p role="status" className="mb-5 rounded-md bg-accent-soft px-3 py-2 text-[13px] text-accent">
                            {status}
                        </p>
                    )}
                    {children}
                </main>
            </div>
        </div>
    );
}
