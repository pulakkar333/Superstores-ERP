import { Link } from '@inertiajs/react';
import { Badge } from '@/components/badge';
import { DataTable, type Column } from '@/components/data-table';
import { PageHeader } from '@/components/page';
import type { ListQuery } from '@/hooks/use-list-query';
import type { Paginator } from '@/types';

interface CompanyRow {
    id: number;
    name: string;
    status: string;
    entries: number;
}

const columns: Column<CompanyRow>[] = [
    {
        accessorKey: 'name',
        header: 'Company',
        cell: ({ row: { original: company } }) => (
            <Link href={`/navigation/${company.id}/edit`} className="font-medium text-accent hover:underline">
                {company.name}
            </Link>
        ),
    },
    {
        id: 'menu',
        header: 'Menu',
        enableSorting: false,
        cell: ({ row: { original: company } }) =>
            company.entries ? <Badge tone="info">{company.entries} entries of its own</Badge> : <Badge>Default</Badge>,
    },
];

export default function Navigation({ companies, query }: { companies: Paginator<CompanyRow>; query: ListQuery }) {
    return (
        <>
            <PageHeader
                title="Navigation"
                description="The menu of each company. People only see the entries they can open."
            />
            <DataTable
                caption="Menus by company"
                columns={columns}
                page={companies}
                query={query}
                searchLabel="Search companies"
                empty={{ title: 'No companies yet' }}
            />
        </>
    );
}
