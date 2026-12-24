export interface Option {
    id: number;
    name: string;
}

export type ThemeMode = 'system' | 'light' | 'dark';

export type Level = 'none' | 'hidden' | 'read' | 'edit' | 'full';

export interface PageAccess {
    page: string;
    level: Level;
    /** The fields, sections and buttons below "edit". */
    elements: Record<string, Level>;
}

export interface MenuItem {
    id: string;
    label: string;
    icon: string;
    href: string;
    children: MenuItem[] | null;
}

export interface Auth {
    user: {
        id: number;
        name: string;
        username: string;
        email: string;
        themeMode: ThemeMode;
    };
    isSuperAdmin: boolean;
    company: Option & { timezone: string };
    /** The company a Super Admin chose with the "company" parameter, or "". */
    chosenCompany: string;
    branch: Option | null;
    branches: Option[];
}

export interface Paginator<T> {
    data: T[];
    current_page: number;
    last_page: number;
    per_page: number;
    total: number;
    from: number | null;
    to: number | null;
}

export interface Announcement {
    id: number;
    level: 'info' | 'warning';
    title: string;
    body: string | null;
    startsOn: string;
    isRead: boolean;
}

export interface SubscriptionState {
    kind: 'free' | 'trial' | 'paid' | 'lapsed';
    plan: string;
    endsOn: string | null;
    daysLeft: number;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        flashDataType: { toast?: string; status?: string; token?: string };
        sharedPageProps: {
            name: string;
            status: string | null;
            auth: Auth | null;
            menu?: MenuItem[];
            access?: PageAccess | null;
            currentAnnouncements?: Announcement[];
            /** Set when the company is read-only, or soon will be. */
            subscriptionNotice?: (SubscriptionState & { canRenew: boolean }) | null;
            /** The CSS of the company's colors, or "" for the default ones. */
            companyTheme?: string;
            /** Loaded when a Super Admin opens the company picker. */
            allCompanies?: Option[];
        };
    }
}
