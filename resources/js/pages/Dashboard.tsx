import { Link, router, usePage } from '@inertiajs/react';
import { Ban, LogOut } from 'lucide-react';
import { useState, type ReactNode } from 'react';
import { Badge } from '@/components/badge';
import { Button, IconButton } from '@/components/button';
import { DataTable, type Column } from '@/components/data-table';
import { ConfirmDialog } from '@/components/dialog';
import { PageHeader, Panel } from '@/components/page';
import { describeState, SubscriptionBadge } from '@/components/subscription';
import { useCompanyUrl } from '@/hooks/use-company-url';
import type { ListQuery } from '@/hooks/use-list-query';
import { formatAgo } from '@/lib/format';
import type { Option, Paginator, SubscriptionState } from '@/types';

interface OnlineUser {
    id: number;
    name: string;
    username: string;
    company: string;
    branches?: string | null;
    last_seen_at: string;
}

interface DashboardProps {
    query: ListQuery;
    online?: Paginator<OnlineUser>;
    people?: { online: number; active: number; locked: number };
    can?: { suspend: boolean; signOut: boolean; signOutEveryone: boolean };
    subscription?: SubscriptionState;
    companyStates?: {
        companies: number;
        lapsed: number;
        ending: number;
        urgent: (Option & { state: SubscriptionState })[];
    };
}

type Open = { kind: 'suspend' | 'sign-out'; user: OnlineUser } | { kind: 'everyone' } | null;

export default function Dashboard({ query, online, people, can, subscription, companyStates }: DashboardProps) {
    const { auth } = usePage().props;
    const companyUrl = useCompanyUrl();
    const [open, setOpen] = useState<Open>(null);
    const [processing, setProcessing] = useState(false);
    const close = () => setOpen(null);
    const visit = {
        preserveScroll: true,
        onStart: () => setProcessing(true),
        onFinish: () => {
            setProcessing(false);
            close();
        },
    };
    const chosen = open && 'user' in open ? open.user : null;
    const allCompanies = Boolean(auth?.isSuperAdmin && !auth.chosenCompany);
    const nothing = !online && !subscription && !companyStates;

    return (
        <>
            <PageHeader
                title="Dashboard"
                description={allCompanies ? 'All companies' : auth?.company.name}
                actions={
                    can?.signOutEveryone && (
                        <Button variant="secondary" onClick={() => setOpen({ kind: 'everyone' })}>
                            <LogOut className="size-4" aria-hidden />
                            Sign out everyone
                        </Button>
                    )
                }
            />
            {nothing && (
                <Panel>
                    <p className="text-[14px] font-medium">Welcome, {auth?.user.name}.</p>
                    <p className="mt-1 text-[13px] text-muted">
                        The menu shows the pages you may open. Ask your administrator if one is missing.
                    </p>
                </Panel>
            )}

            {(people || companyStates) && (
                <dl className="grid grid-cols-[repeat(auto-fit,minmax(105px,1fr))] gap-3 sm:grid-cols-[repeat(auto-fit,minmax(150px,1fr))]">
                    {people && (
                        <>
                            <Count label="Online now" value={people.online} />
                            <Count label="Active users" value={people.active} href="/users?status=active" />
                            <Count
                                label="Locked users"
                                value={people.locked}
                                href="/users?status=locked"
                                urgent={people.locked > 0}
                            />
                        </>
                    )}
                    {companyStates && (
                        <>
                            <Count
                                label="Active companies"
                                value={companyStates.companies}
                                href="/companies?status=active"
                            />
                            <Count
                                label="Lapsed subscriptions"
                                value={companyStates.lapsed}
                                href="/subscriptions?state=lapsed"
                                urgent={companyStates.lapsed > 0}
                            />
                        </>
                    )}
                </dl>
            )}

            {subscription && (
                <Panel title="Subscription" actions={<SubscriptionBadge state={subscription} />}>
                    <div className="flex flex-wrap items-center justify-between gap-2 text-[13px]">
                        <p>{describeState(subscription)}</p>
                        <Link href={companyUrl('/subscription')} className="text-accent hover:underline">
                            Payments and tokens
                        </Link>
                    </div>
                </Panel>
            )}

            {companyStates && companyStates.urgent.length > 0 && (
                <Panel title="Subscriptions that need attention" flush>
                    <ul className="divide-y divide-line text-[13px]">
                        {companyStates.urgent.map((company) => (
                            <li
                                key={company.id}
                                className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 px-4 py-2"
                            >
                                <Link
                                    href={`/subscriptions/${company.id}/edit`}
                                    className="font-medium text-accent hover:underline"
                                >
                                    {company.name}
                                </Link>
                                <span className="flex flex-wrap items-center gap-2 text-muted">
                                    {describeState(company.state)}
                                    <SubscriptionBadge state={company.state} />
                                </span>
                            </li>
                        ))}
                    </ul>
                </Panel>
            )}

            {online && can && (
                <>
                    <h2 className="mt-2 text-[15px] font-semibold">Who is online</h2>
                    <DataTable
                        caption="Users online"
                        columns={onlineColumns({ allCompanies, can, self: auth?.user.id, open: setOpen })}
                        page={online}
                        query={query}
                        searchLabel="Search people online"
                        empty={{ title: 'Nobody is online', hint: 'People show here for 5 minutes after a click.' }}
                    />
                </>
            )}

            <ConfirmDialog
                open={open?.kind === 'suspend'}
                onClose={close}
                title={`Suspend ${chosen?.name}?`}
                description="They are signed out by their next click and can't sign in until someone activates them again."
                confirmLabel="Suspend user"
                danger
                processing={processing}
                onConfirm={() => router.put(companyUrl(`/users/${chosen?.id}/status`), { status: 'suspended' }, visit)}
            />
            <ConfirmDialog
                open={open?.kind === 'sign-out'}
                onClose={close}
                title={`Sign out ${chosen?.name}?`}
                description="They are signed out on every device by their next click, and can sign in again."
                confirmLabel="Sign out"
                processing={processing}
                onConfirm={() => router.delete(companyUrl(`/users/${chosen?.id}/sessions`), visit)}
            />
            <ConfirmDialog
                open={open?.kind === 'everyone'}
                onClose={close}
                title={`Sign out everyone in ${auth?.company.name}?`}
                description="Everyone except you is signed out by their next click. They lose what they haven't saved, and can sign in again."
                confirmLabel="Sign out everyone"
                danger
                processing={processing}
                onConfirm={() => router.delete(companyUrl('/company-sessions'), visit)}
            />
        </>
    );
}

interface OnlineColumns {
    allCompanies: boolean;
    can: NonNullable<DashboardProps['can']>;
    self?: number;
    open: (open: Open) => void;
}

function onlineColumns({ allCompanies, can, self, open }: OnlineColumns): Column<OnlineUser>[] {
    return [
        {
            accessorKey: 'name',
            header: 'Name',
            cell: ({ row: { original: user } }) => (
                <span className="flex flex-wrap items-center gap-2">
                    <span className="font-medium">{user.name}</span>
                    <span className="text-muted">{user.username}</span>
                    {user.id === self && <Badge>You</Badge>}
                </span>
            ),
        },
        ...(allCompanies ? [{ accessorKey: 'company', header: 'Company', enableSorting: false } as const] : []),
        {
            id: 'branches',
            header: 'Branch',
            enableSorting: false,
            accessorFn: (user) => user.branches ?? '—',
        },
        {
            accessorKey: 'last_seen_at',
            header: 'Last click',
            cell: ({ row }) => formatAgo(row.original.last_seen_at),
        },
        {
            id: 'actions',
            header: () => <span className="sr-only">Actions</span>,
            enableSorting: false,
            cell: ({ row: { original: user } }) =>
                user.id !== self && (
                    <div className="flex justify-end gap-1 max-sm:w-full">
                        {can.signOut && (
                            <IconButton
                                label={`Sign out ${user.name}`}
                                onClick={() => open({ kind: 'sign-out', user })}
                            >
                                <LogOut className="size-4" />
                            </IconButton>
                        )}
                        {can.suspend && (
                            <IconButton label={`Suspend ${user.name}`} onClick={() => open({ kind: 'suspend', user })}>
                                <Ban className="size-4" />
                            </IconButton>
                        )}
                    </div>
                ),
        },
    ];
}

function Count({ label, value, href, urgent }: { label: string; value: number; href?: string; urgent?: boolean }) {
    const companyUrl = useCompanyUrl();
    const number: ReactNode = (
        <span className={urgent ? 'text-danger' : undefined}>{value.toLocaleString('en-GB')}</span>
    );

    return (
        <div className="rounded-lg border border-line bg-surface px-4 py-3">
            <dt className="text-[12px] text-muted">{label}</dt>
            <dd className="mt-0.5 text-[22px] leading-tight font-semibold tabular-nums">
                {href ? (
                    <Link href={companyUrl(href)} className="hover:underline">
                        {number}
                    </Link>
                ) : (
                    number
                )}
            </dd>
        </div>
    );
}
