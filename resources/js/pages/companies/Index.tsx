import { Link, usePage } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { Badge, StatusBadge } from '@/components/badge';
import { LinkButton } from '@/components/button';
import { DataTable, type Column } from '@/components/data-table';
import { PageHeader } from '@/components/page';
import type { ListQuery } from '@/hooks/use-list-query';
import { formatDateTime } from '@/lib/format';
import type { Paginator } from '@/types';

interface CompanyRow {
    id: number;
    name: string;
    isSystem: boolean;
    status: string;
    branches: number;
    users: number;
    created_at: string;
}

export default function Companies({ companies, query }: { companies: Paginator<CompanyRow>; query: ListQuery }) {
    const timeZone = usePage().props.auth?.company.timezone ?? 'UTC';

    const columns: Column<CompanyRow>[] = [
        {
            accessorKey: 'name',
            header: 'Name',
            cell: ({ row: { original: company } }) => (
                <span className="flex flex-wrap items-center gap-2">
                    <Link href={`/companies/${company.id}/edit`} className="font-medium text-accent hover:underline">
                        {company.name}
                    </Link>
                    {company.isSystem && <Badge tone="info">System</Badge>}
                </span>
            ),
        },
        { accessorKey: 'branches', header: 'Branches', enableSorting: false },
        { accessorKey: 'users', header: 'Users', enableSorting: false },
        {
            accessorKey: 'created_at',
            header: 'Added',
            cell: ({ row }) => formatDateTime(row.original.created_at, timeZone),
        },
        { accessorKey: 'status', header: 'Status', cell: ({ row }) => <StatusBadge status={row.original.status} /> },
    ];

    return (
        <>
            <PageHeader
                title="Companies"
                actions={
                    <LinkButton href="/companies/create">
                        <Plus className="size-4" aria-hidden />
                        New company
                    </LinkButton>
                }
            />
            <DataTable
                caption="Companies"
                columns={columns}
                page={companies}
                query={query}
                searchLabel="Search companies"
                filters={[
                    {
                        name: 'status',
                        label: 'Status',
                        options: [
                            { value: 'active', label: 'Active' },
                            { value: 'inactive', label: 'Inactive' },
                        ],
                    },
                ]}
                empty={{ title: 'No companies yet' }}
            />
        </>
    );
}
