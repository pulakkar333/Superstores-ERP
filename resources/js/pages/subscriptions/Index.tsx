import { Link } from '@inertiajs/react';
import { DataTable, type Column } from '@/components/data-table';
import { PageHeader } from '@/components/page';
import { daysLeft, SubscriptionBadge } from '@/components/subscription';
import type { ListQuery } from '@/hooks/use-list-query';
import { formatDate } from '@/lib/format';
import type { Paginator, SubscriptionState } from '@/types';

interface CompanyRow {
    id: number;
    name: string;
    trial_ends_on: string | null;
    state: SubscriptionState;
}

const columns: Column<CompanyRow>[] = [
    {
        accessorKey: 'name',
        header: 'Company',
        cell: ({ row: { original: company } }) => (
            <Link href={`/subscriptions/${company.id}/edit`} className="font-medium text-accent hover:underline">
                {company.name}
            </Link>
        ),
    },
    {
        id: 'state',
        header: 'State',
        enableSorting: false,
        cell: ({ row }) => <SubscriptionBadge state={row.original.state} />,
    },
    { id: 'plan', header: 'Plan', enableSorting: false, accessorFn: (company) => company.state.plan || '—' },
    {
        id: 'ends',
        header: 'Covered until',
        enableSorting: false,
        cell: ({ row: { original: company } }) => {
            const { kind, endsOn, daysLeft: days } = company.state;
            if (!endsOn) return '—';

            return (
                <span>
                    {formatDate(endsOn)}
                    <span className="ml-2 text-muted">{kind === 'lapsed' ? 'ended' : daysLeft(days)}</span>
                </span>
            );
        },
    },
    {
        accessorKey: 'trial_ends_on',
        header: 'Trial ends',
        cell: ({ row }) => formatDate(row.original.trial_ends_on),
    },
];

export default function Subscriptions({ companies, query }: { companies: Paginator<CompanyRow>; query: ListQuery }) {
    return (
        <>
            <PageHeader
                title="Subscriptions"
                description="What each company has paid for. A company whose subscription lapses can read everything but change nothing."
            />
            <DataTable
                caption="Subscriptions"
                columns={columns}
                page={companies}
                query={query}
                searchLabel="Search companies"
                filters={[
                    {
                        name: 'state',
                        label: 'State',
                        options: [
                            { value: 'lapsed', label: 'Lapsed' },
                            { value: 'ending', label: 'Ending soon' },
                            { value: 'trial', label: 'Trial' },
                            { value: 'paid', label: 'Paid' },
                            { value: 'free', label: 'Not billed' },
                        ],
                    },
                ]}
                empty={{ title: 'No companies yet', hint: 'Add a company first. Its trial starts right away.' }}
            />
        </>
    );
}
