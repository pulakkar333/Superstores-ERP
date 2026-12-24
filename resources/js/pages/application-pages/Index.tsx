import { Link } from '@inertiajs/react';
import { Lock } from 'lucide-react';
import { Badge } from '@/components/badge';
import { DataTable, type Column } from '@/components/data-table';
import { PageHeader } from '@/components/page';
import { Notice } from '@/components/states';
import type { ListQuery } from '@/hooks/use-list-query';
import { modes, type Mode } from '@/lib/modes';
import type { Paginator } from '@/types';

interface PageRow {
    id: number;
    title: string;
    route: string;
    section: string;
    mode: Mode;
    isLocked: boolean;
    isKnown: boolean;
    elements: number;
    companies?: number;
}

interface ApplicationPagesProps {
    pages: Paginator<PageRow>;
    sections: string[];
    added: string[];
    unknown: string[];
    query: ListQuery;
}

const columns: Column<PageRow>[] = [
    {
        accessorKey: 'title',
        header: 'Page',
        cell: ({ row: { original: page } }) => (
            <span className="flex flex-wrap items-center gap-2">
                <Link href={`/application-pages/${page.id}/edit`} className="font-medium text-accent hover:underline">
                    {page.title}
                </Link>
                {!page.isKnown && <Badge tone="danger">No longer in the code</Badge>}
            </span>
        ),
    },
    {
        accessorKey: 'route',
        header: 'Route',
        cell: ({ row }) => <code className="text-[12px] text-muted">{row.original.route}</code>,
    },
    { accessorKey: 'section', header: 'Section' },
    {
        accessorKey: 'mode',
        header: 'Open to',
        cell: ({ row: { original: page } }) => (
            <span className="inline-flex items-center gap-1.5">
                <Badge tone={modes[page.mode].tone}>{modes[page.mode].label}</Badge>
                {page.isLocked && <Lock className="size-3 text-muted" aria-label="Fixed in the code" />}
            </span>
        ),
    },
    {
        id: 'companies',
        header: 'Companies',
        enableSorting: false,
        accessorFn: (page) => (page.mode === 'controlled' ? (page.companies ?? 0) : '—'),
    },
    { id: 'elements', header: 'Fields and buttons', enableSorting: false, accessorFn: (page) => page.elements || '—' },
];

export default function ApplicationPages({ pages, sections, added, unknown, query }: ApplicationPagesProps) {
    return (
        <>
            <PageHeader
                title="Application Pages"
                description="Every page of the software, as registered in the code, and who it is for."
            />
            {added.length > 0 && (
                <Notice tone="warning" title="The code has new pages">
                    Run <code>laravel access:sync</code> to add {added.join(', ')}. Until then, only a Super Admin can
                    open them.
                </Notice>
            )}
            {unknown.length > 0 && (
                <Notice tone="warning" title="Some routes are no longer in the code">
                    {unknown.join(', ')}. Run <code>laravel access:sync --prune</code> to delete them with the access
                    given to them.
                </Notice>
            )}
            <DataTable
                caption="Application pages"
                columns={columns}
                page={pages}
                query={query}
                searchLabel="Search pages"
                filters={[
                    {
                        name: 'mode',
                        label: 'Open to',
                        options: Object.entries(modes).map(([value, mode]) => ({ value, label: mode.label })),
                    },
                    {
                        name: 'section',
                        label: 'Section',
                        options: sections.map((section) => ({ value: section, label: section })),
                    },
                ]}
                empty={{ title: 'No pages yet', hint: 'Run laravel access:sync to add the pages from the code.' }}
            />
        </>
    );
}
