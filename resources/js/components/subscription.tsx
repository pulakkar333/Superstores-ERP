import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { Badge, type Tone } from '@/components/badge';
import { DataTable, type Column } from '@/components/data-table';
import { Notice } from '@/components/states';
import type { ListQuery } from '@/hooks/use-list-query';
import { formatDate, formatMoney } from '@/lib/format';
import type { Paginator, SubscriptionState } from '@/types';

const kinds: Record<SubscriptionState['kind'], { label: string; tone: Tone }> = {
    free: { label: 'Not billed', tone: 'neutral' },
    trial: { label: 'Trial', tone: 'info' },
    paid: { label: 'Paid', tone: 'success' },
    lapsed: { label: 'Lapsed', tone: 'danger' },
};

export function SubscriptionBadge({ state }: { state: SubscriptionState }) {
    return <Badge tone={kinds[state.kind].tone}>{kinds[state.kind].label}</Badge>;
}

export function daysLeft(days: number) {
    if (days === 0) return 'ends today';

    return days === 1 ? '1 day left' : `${days} days left`;
}

/** Says in one line how long the company may keep working. */
export function describeState(state: SubscriptionState) {
    const until = `until ${formatDate(state.endsOn)}, ${daysLeft(state.daysLeft)}`;

    switch (state.kind) {
        case 'free':
            return 'Billing is off, so nothing ends.';
        case 'trial':
            return `Covered ${until}.`;
        case 'paid':
            return `${state.plan}, covered ${until}.`;
        case 'lapsed':
            return state.endsOn ? `Read-only since the end of ${formatDate(state.endsOn)}.` : 'Read-only. Never paid.';
    }
}

/** Shown on every page while the company is read-only, or shortly before. */
export function SubscriptionNotice() {
    const { subscriptionNotice: state, auth, access } = usePage().props;
    if (!state || !auth) return null;

    const outside = auth.isSuperAdmin;
    const lapsed = state.kind === 'lapsed';
    const href = outside ? `/subscriptions/${auth.company.id}/edit?company=${auth.company.id}` : '/subscription';
    const onSubscription = access?.page === (outside ? 'subscriptions.index' : 'subscription.show');
    const whose = outside ? `${auth.company.name}'s` : 'Your';
    const title = lapsed
        ? `${whose} subscription has ended`
        : `${whose} ${state.kind === 'trial' ? 'trial' : 'subscription'} ${state.daysLeft === 0 ? 'ends today' : `ends in ${state.daysLeft} ${state.daysLeft === 1 ? 'day' : 'days'}`}`;

    return (
        <Notice
            tone={lapsed ? 'danger' : 'warning'}
            title={title}
            action={
                state.canRenew &&
                !onSubscription && (
                    <Link href={href} className="text-[13px] font-medium underline underline-offset-2">
                        {outside ? 'Record a payment' : 'Open subscription'}
                    </Link>
                )
            }
        >
            {lapsed
                ? 'Everything can still be read, but nothing can be changed until a new payment counts.'
                : 'After that, everything can still be read, but nothing can be changed.'}
        </Notice>
    );
}

export interface Payment {
    id: number;
    plan: string;
    amount: string | number;
    starts_on: string;
    ends_on: string;
    note: string | null;
    status: 'active' | 'pending' | 'void';
}

const statuses: Record<Payment['status'], { label: string; tone: Tone }> = {
    active: { label: 'Counts', tone: 'success' },
    pending: { label: 'Waiting for token', tone: 'warning' },
    void: { label: 'Void', tone: 'neutral' },
};

interface PaymentHistoryProps {
    payments: Paginator<Payment>;
    query: ListQuery;
    actions?: (payment: Payment) => ReactNode;
    hint: string;
}

export function PaymentHistory({ payments, query, actions, hint }: PaymentHistoryProps) {
    const columns: Column<Payment>[] = [
        {
            accessorKey: 'starts_on',
            header: 'Period',
            cell: ({ row: { original: payment } }) => (
                <span className="whitespace-nowrap">
                    {formatDate(payment.starts_on)} – {formatDate(payment.ends_on)}
                </span>
            ),
        },
        { accessorKey: 'plan', header: 'Plan', enableSorting: false },
        {
            accessorKey: 'amount',
            header: 'Amount',
            cell: ({ row }) => <span className="tabular-nums">{formatMoney(row.original.amount)}</span>,
        },
        {
            accessorKey: 'status',
            header: 'Status',
            enableSorting: false,
            cell: ({ row }) => (
                <Badge tone={statuses[row.original.status].tone}>{statuses[row.original.status].label}</Badge>
            ),
        },
        { id: 'note', header: 'Note', enableSorting: false, accessorFn: (payment) => payment.note || '—' },
        ...(actions
            ? [
                  {
                      id: 'actions',
                      header: () => <span className="sr-only">Actions</span>,
                      enableSorting: false,
                      cell: ({ row }: { row: { original: Payment } }) => (
                          <div className="flex justify-end gap-1 max-sm:w-full">{actions(row.original)}</div>
                      ),
                  },
              ]
            : []),
    ];

    return (
        <DataTable
            caption="Payments"
            columns={columns}
            page={payments}
            query={query}
            searchLabel="Search plan or note"
            filters={[
                {
                    name: 'status',
                    label: 'Status',
                    options: Object.entries(statuses).map(([value, { label }]) => ({ value, label })),
                },
            ]}
            empty={{ title: 'No payments yet', hint }}
        />
    );
}
