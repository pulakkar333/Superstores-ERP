import { Link, router, usePage } from '@inertiajs/react';
import { Building2, ChevronDown, LogOut, Menu, Monitor, Moon, Store, Sun, UserRound, X } from 'lucide-react';
import { useEffect, useState, type ReactNode } from 'react';
import { toast, Toaster } from 'sonner';
import { IconButton } from '@/components/button';
import { AnnouncementBanners, AnnouncementBell } from '@/components/announcements';
import { CompanyPicker } from '@/components/company-picker';
import { Dropdown, dropdownItem } from '@/components/dropdown';
import { SubscriptionNotice } from '@/components/subscription';
import { useCompanyTheme } from '@/hooks/use-company-theme';
import { useCompanyUrl } from '@/hooks/use-company-url';
import { useTheme } from '@/hooks/use-theme';
import { iconFor } from '@/lib/icons';
import { cn } from '@/lib/utils';
import type { Auth, MenuItem, ThemeMode } from '@/types';

export default function AdminLayout({ children }: { children: ReactNode }) {
    const { props, flash, url } = usePage();
    const [menuOpen, setMenuOpen] = useState(false);
    const [menuUrl, setMenuUrl] = useState(url);
    const auth = props.auth;
    useTheme(auth?.user.themeMode ?? 'system');
    useCompanyTheme(props.companyTheme);

    if (menuUrl !== url) {
        setMenuUrl(url);
        setMenuOpen(false);
    }

    useEffect(() => {
        if (flash.toast) toast(flash.toast);
    }, [flash]);

    useEffect(() => {
        if (props.errors.action) toast.error(props.errors.action, { duration: 8000 });
    }, [props.errors]);

    if (!auth) return children;

    return (
        <div className="flex min-h-dvh bg-canvas text-ink">
            <a
                href="#content"
                className="sr-only z-50 rounded-md bg-accent px-3 py-2 text-[13px] text-accent-ink focus:not-sr-only focus:fixed focus:top-2 focus:left-2"
            >
                Skip to content
            </a>
            {menuOpen && (
                <button
                    type="button"
                    aria-label="Close menu"
                    className="fixed inset-0 z-30 bg-black/45 lg:hidden"
                    onClick={() => setMenuOpen(false)}
                />
            )}
            <aside
                className={cn(
                    'fixed inset-y-0 left-0 z-40 flex w-[220px] flex-col bg-side text-side-ink transition-transform lg:sticky lg:top-0 lg:h-dvh lg:translate-x-0',
                    menuOpen ? 'translate-x-0' : '-translate-x-full max-lg:invisible',
                )}
            >
                <div className="flex h-13 shrink-0 items-center justify-between gap-2 border-b border-white/10 px-4">
                    <Link href="/dashboard" className="truncate text-[14px] font-semibold text-white">
                        {props.name}
                    </Link>
                    <IconButton
                        label="Close menu"
                        onClick={() => setMenuOpen(false)}
                        className="text-side-ink hover:bg-white/10 hover:text-white lg:hidden"
                    >
                        <X className="size-4" />
                    </IconButton>
                </div>
                <Navigation items={props.menu ?? []} current={url} />
            </aside>

            <div className="flex min-w-0 flex-1 flex-col">
                <header className="sticky top-0 z-20 flex h-13 items-center gap-1 border-b border-line bg-surface px-3 sm:px-4">
                    <IconButton label="Open menu" onClick={() => setMenuOpen(true)} className="lg:hidden">
                        <Menu className="size-4.5" />
                    </IconButton>
                    {auth.isSuperAdmin ? <CompanyPicker auth={auth} /> : <CompanyName auth={auth} />}
                    <div className="ml-auto flex items-center gap-1">
                        <BranchSwitcher auth={auth} />
                        <AnnouncementBell />
                        <ThemeSwitcher mode={auth.user.themeMode} />
                        <UserMenu auth={auth} />
                    </div>
                </header>
                <main id="content" className="flex w-full max-w-[1400px] flex-1 flex-col gap-4 p-3 sm:p-5">
                    {props.status && <p role="status">{props.status}</p>}
                    <SubscriptionNotice />
                    <AnnouncementBanners />
                    {children}
                </main>
            </div>
            <Toaster position="bottom-right" toastOptions={{ className: 'bg-surface! text-ink! border-line!' }} />
        </div>
    );
}

function Navigation({ items, current }: { items: MenuItem[]; current: string }) {
    return (
        <nav aria-label="Main" className="flex-1 overflow-y-auto px-2 py-3">
            <ul className="space-y-0.5">
                {items.map((item) => (
                    <NavigationItem key={item.id} item={item} current={current} />
                ))}
            </ul>
        </nav>
    );
}

function NavigationItem({ item, current }: { item: MenuItem; current: string }) {
    const companyUrl = useCompanyUrl();
    const path = current.split('?')[0];
    const active = path === item.href || path.startsWith(`${item.href}/`);
    const Icon = iconFor(item.icon);

    if (item.children?.length) {
        return (
            <li className="pt-3 first:pt-0">
                <p className="px-3 pb-1 text-[11px] font-semibold text-side-ink/65">{item.label}</p>
                <ul className="space-y-0.5">
                    {item.children.map((child) => (
                        <NavigationItem key={child.id} item={child} current={current} />
                    ))}
                </ul>
            </li>
        );
    }

    return (
        <li>
            <Link
                href={companyUrl(item.href)}
                aria-current={active ? 'page' : undefined}
                className={cn(
                    'flex h-8 items-center gap-2.5 rounded-md px-3 text-[13px] transition-colors max-lg:h-10',
                    active ? 'bg-side-active font-medium text-white' : 'hover:bg-white/10 hover:text-white',
                )}
            >
                <Icon className="size-4 shrink-0 opacity-80" aria-hidden />
                <span className="truncate">{item.label}</span>
            </Link>
        </li>
    );
}

function CompanyName({ auth }: { auth: Auth }) {
    return (
        <p className="flex min-w-0 items-center gap-2 px-1 text-[13px] font-medium">
            <Building2 className="size-4 shrink-0 text-muted" aria-hidden />
            <span className="truncate">{auth.company.name}</span>
        </p>
    );
}

function BranchSwitcher({ auth }: { auth: Auth }) {
    if (!auth.branch) return null;

    const trigger = (
        <>
            <Store className="size-4 text-muted" aria-hidden />
            <span className="max-w-36 truncate max-sm:sr-only">{auth.branch.name}</span>
        </>
    );

    if (auth.branches.length < 2 || auth.chosenCompany) {
        return <p className="flex h-8 items-center gap-2 px-2 text-[13px] text-muted">{trigger}</p>;
    }

    return (
        <Dropdown
            label={`Branch: ${auth.branch.name}. Switch branch`}
            trigger={
                <>
                    {trigger}
                    <ChevronDown className="size-3.5 text-muted" aria-hidden />
                </>
            }
        >
            {(close) =>
                auth.branches.map((branch) => (
                    <button
                        key={branch.id}
                        type="button"
                        className={dropdownItem}
                        aria-current={branch.id === auth.branch?.id}
                        onClick={() => {
                            close();
                            router.put('/profile/branch', { branch_id: branch.id }, { preserveScroll: true });
                        }}
                    >
                        {branch.name}
                    </button>
                ))
            }
        </Dropdown>
    );
}

const modes: { mode: ThemeMode; label: string; icon: typeof Sun }[] = [
    { mode: 'light', label: 'Light', icon: Sun },
    { mode: 'dark', label: 'Dark', icon: Moon },
    { mode: 'system', label: 'Match device', icon: Monitor },
];

function ThemeSwitcher({ mode }: { mode: ThemeMode }) {
    const Current = modes.find((option) => option.mode === mode)?.icon ?? Monitor;

    return (
        <Dropdown label="Appearance" trigger={<Current className="size-4 text-muted" aria-hidden />}>
            {(close) =>
                modes.map(({ mode: option, label, icon: Icon }) => (
                    <button
                        key={option}
                        type="button"
                        className={dropdownItem}
                        aria-current={option === mode}
                        onClick={() => {
                            close();
                            router.put(
                                '/profile/theme',
                                { mode: option },
                                { preserveScroll: true, preserveState: true },
                            );
                        }}
                    >
                        <Icon className="size-4" aria-hidden />
                        {label}
                    </button>
                ))
            }
        </Dropdown>
    );
}

function UserMenu({ auth }: { auth: Auth }) {
    return (
        <Dropdown
            label={`Account: ${auth.user.name}`}
            trigger={
                <>
                    <UserRound className="size-4 text-muted" aria-hidden />
                    <span className="max-w-36 truncate max-md:sr-only">{auth.user.name}</span>
                </>
            }
        >
            {(close) => (
                <>
                    <div className="border-b border-line px-2 pt-1 pb-2 text-[12px] text-muted">
                        <p className="font-medium text-ink">{auth.user.name}</p>
                        <p>{auth.user.username}</p>
                    </div>
                    <Link href="/profile" className={cn(dropdownItem, 'mt-1')} onClick={close}>
                        <UserRound className="size-4" aria-hidden />
                        Profile
                    </Link>
                    <button type="button" className={dropdownItem} onClick={() => router.post('/logout')}>
                        <LogOut className="size-4" aria-hidden />
                        Sign out
                    </button>
                </>
            )}
        </Dropdown>
    );
}
