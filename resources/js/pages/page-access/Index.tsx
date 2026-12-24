import { Link } from '@inertiajs/react';
import { Badge } from '@/components/badge';
import { DataTable, type Column } from '@/components/data-table';
import { PageHeader, Panel } from '@/components/page';
import { EmptyState, ReadOnlyNotice } from '@/components/states';
import { useAccess } from '@/hooks/use-access';
import { useCompanyUrl } from '@/hooks/use-company-url';
import type { ListQuery } from '@/hooks/use-list-query';
import { levelNames } from '@/lib/levels';
import type { Level, Paginator } from '@/types';

interface PageRow {
    id: number;
    title: string;
    section: string;
    level: Level;
    roles: { name: string; level: Level }[];
    restricted: number;
}

export default function PageAccess({ pages, query }: { pages: Paginator<PageRow> | null; query: ListQuery }) {
    const access = useAccess();
    const companyUrl = useCompanyUrl();

    const columns: Column<PageRow>[] = [
        {
            accessorKey: 'title',
            header: 'Page',
            cell: ({ row: { original: page } }) => (
                <Link
                    href={companyUrl(`/page-access/${page.id}/edit`)}
                    className="font-medium text-accent hover:underline"
                >
                    {page.title}
                </Link>
            ),
        },
        { accessorKey: 'section', header: 'Section' },
        {
            accessorKey: 'level',
            header: 'Everyone',
            enableSorting: false,
            cell: ({ row }) => levelNames[row.original.level],
        },
        {
            id: 'roles',
            header: 'Roles',
            enableSorting: false,
            cell: ({ row: { original: page } }) =>
                page.roles.length === 0 ? (
                    <span className="text-muted">Company Admin only</span>
                ) : (
                    <span className="flex flex-wrap gap-1 max-sm:justify-end">
                        {page.roles.map((role) => (
                            <Badge key={role.name}>
                                {role.name}: {levelNames[role.level]}
                            </Badge>
                        ))}
                    </span>
                ),
        },
        {
            id: 'restricted',
            header: 'Restricted fields and buttons',
            enableSorting: false,
            accessorFn: (page) => page.restricted || 'None',
        },
    ];

    return (
        <>
            <PageHeader title="Page Access" description="The same rules as in Roles, seen page by page." />
            {!access.canEdit && <ReadOnlyNotice />}
            {pages ? (
                <DataTable
                    caption="Pages"
                    columns={columns}
                    page={pages}
                    query={query}
                    searchLabel="Search pages"
                    empty={{ title: 'No pages yet', hint: 'The Super Admin decides which pages this company may use.' }}
                />
            ) : (
                <Panel>
                    <EmptyState title="Choose a company">
                        Page access is set for each company. Pick one in the header.
                    </EmptyState>
                </Panel>
            )}
        </>
    );
}
