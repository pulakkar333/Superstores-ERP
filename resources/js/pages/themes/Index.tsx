import { Link } from '@inertiajs/react';
import { Badge } from '@/components/badge';
import { DataTable, type Column } from '@/components/data-table';
import { PageHeader } from '@/components/page';
import type { ListQuery } from '@/hooks/use-list-query';
import type { Paginator } from '@/types';

interface CompanyRow {
    id: number;
    name: string;
    accent: string;
    sidebar: string;
    isDefault: boolean;
}

function Swatch({ color }: { color: string }) {
    return (
        <span className="inline-flex items-center gap-2">
            <span className="size-4 rounded border border-line" style={{ backgroundColor: color }} aria-hidden />
            <span className="font-mono text-[12px]">{color}</span>
        </span>
    );
}

const columns: Column<CompanyRow>[] = [
    {
        accessorKey: 'name',
        header: 'Company',
        cell: ({ row: { original: company } }) => (
            <span className="flex flex-wrap items-center gap-2">
                <Link href={`/themes/${company.id}/edit`} className="font-medium text-accent hover:underline">
                    {company.name}
                </Link>
                {company.isDefault && <Badge>Default</Badge>}
            </span>
        ),
    },
    {
        id: 'accent',
        header: 'Main color',
        enableSorting: false,
        cell: ({ row }) => <Swatch color={row.original.accent} />,
    },
    {
        id: 'sidebar',
        header: 'Menu color',
        enableSorting: false,
        cell: ({ row }) => <Swatch color={row.original.sidebar} />,
    },
];

export default function Themes({ companies, query }: { companies: Paginator<CompanyRow>; query: ListQuery }) {
    return (
        <>
            <PageHeader
                title="Themes"
                description="The colors each company's users see. Light or dark is each user's own choice, in the header."
            />
            <DataTable
                caption="Themes by company"
                columns={columns}
                page={companies}
                query={query}
                searchLabel="Search companies"
                empty={{ title: 'No companies yet' }}
            />
        </>
    );
}
