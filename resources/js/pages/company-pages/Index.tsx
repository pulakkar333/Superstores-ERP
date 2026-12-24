import { Link } from '@inertiajs/react';
import { StatusBadge } from '@/components/badge';
import { DataTable, type Column } from '@/components/data-table';
import { PageHeader } from '@/components/page';
import type { ListQuery } from '@/hooks/use-list-query';
import type { Paginator } from '@/types';

interface CompanyRow {
    id: number;
    name: string;
    status: string;
    enabled: number;
}

interface CompanyPagesProps {
    companies: Paginator<CompanyRow>;
    available: number;
    query: ListQuery;
}

export default function CompanyPages({ companies, available, query }: CompanyPagesProps) {
    const columns: Column<CompanyRow>[] = [
        {
            accessorKey: 'name',
            header: 'Company',
            cell: ({ row: { original: company } }) => (
                <Link href={`/company-pages/${company.id}/edit`} className="font-medium text-accent hover:underline">
                    {company.name}
                </Link>
            ),
        },
        {
            id: 'enabled',
            header: 'Pages it may use',
            enableSorting: false,
            accessorFn: (company) => `${company.enabled} of ${available}`,
        },
        {
            id: 'status',
            header: 'Status',
            enableSorting: false,
            cell: ({ row }) => <StatusBadge status={row.original.status} />,
        },
    ];

    return (
        <>
            <PageHeader
                title="Company Pages"
                description="Which pages each company may use. Its admins then decide who in the company can open them."
            />
            <DataTable
                caption="Pages by company"
                columns={columns}
                page={companies}
                query={query}
                searchLabel="Search companies"
                empty={{ title: 'No companies yet' }}
            />
        </>
    );
}
