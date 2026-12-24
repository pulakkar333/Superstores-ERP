import {
    rowPaginationFeature,
    rowSortingFeature,
    tableFeatures,
    useTable,
    type ColumnDef,
    type SortingState,
} from '@tanstack/react-table';
import { ArrowDown, ArrowUp, ChevronsUpDown, ChevronLeft, ChevronRight, Search, X } from 'lucide-react';
import { useState, type ReactNode } from 'react';
import { IconButton } from '@/components/button';
import { control } from '@/components/field';
import { EmptyState } from '@/components/states';
import { useListQuery, type ListQuery } from '@/hooks/use-list-query';
import { cn } from '@/lib/utils';
import type { Paginator } from '@/types';

const features = tableFeatures({ rowSortingFeature, rowPaginationFeature });

export type Column<T extends object> = ColumnDef<typeof features, T>;

export type Filter = { name: string; label: string } & (
    | { type?: 'select'; options: { value: string; label: string }[] }
    | { type: 'date' }
);

interface DataTableProps<T extends object> {
    caption: string;
    columns: Column<T>[];
    page: Paginator<T>;
    query: ListQuery;
    searchLabel?: string;
    filters?: Filter[];
    toolbar?: ReactNode;
    empty: { title: string; hint?: ReactNode };
}

/** A list whose search, sorting, filters and pages all run on the server. */
export function DataTable<T extends object>({
    caption,
    columns,
    page,
    query,
    searchLabel,
    filters = [],
    toolbar,
    empty,
}: DataTableProps<T>) {
    const { update, loading } = useListQuery(query);
    const sort = String(query.sort ?? '');
    const sorting: SortingState = sort ? [{ id: sort.replace(/^-/, ''), desc: sort.startsWith('-') }] : [];
    const filtered = Object.entries(query).some(([name, value]) => name !== 'sort' && value);

    const table = useTable({
        features,
        columns,
        data: page.data,
        manualSorting: true,
        manualPagination: true,
        rowCount: page.total,
        enableMultiSort: false,
        state: { sorting, pagination: { pageIndex: page.current_page - 1, pageSize: page.per_page } },
        onSortingChange: (change) => {
            const [next] = typeof change === 'function' ? change(sorting) : change;
            update({ sort: next ? `${next.desc ? '-' : ''}${next.id}` : undefined });
        },
    });

    return (
        <div className="overflow-hidden rounded-lg border border-line bg-surface">
            {(searchLabel || filters.length > 0 || toolbar) && (
                <div className="flex flex-wrap items-center gap-2 border-b border-line px-3 py-2">
                    {searchLabel && (
                        <SearchBox
                            label={searchLabel}
                            value={String(query.search ?? '')}
                            onChange={(search) => update({ search }, 300)}
                        />
                    )}
                    {filters.map((filter) => (
                        <FilterControl
                            key={filter.name}
                            filter={filter}
                            value={String(query[filter.name] ?? '')}
                            onChange={(value) => update({ [filter.name]: value })}
                        />
                    ))}
                    {toolbar && <div className="ml-auto flex flex-wrap items-center gap-2">{toolbar}</div>}
                </div>
            )}

            <div className={cn('overflow-x-auto transition-opacity', loading && 'opacity-55')} aria-busy={loading}>
                {page.data.length === 0 ? (
                    <EmptyState title={filtered ? 'Nothing matches these filters' : empty.title}>
                        {filtered ? 'Change the search or filters to see more.' : empty.hint}
                    </EmptyState>
                ) : (
                    <table role="table" className="w-full border-collapse text-[13px] max-sm:block">
                        <caption className="sr-only">{caption}</caption>
                        <thead role="rowgroup" className="max-sm:sr-only">
                            {table.getHeaderGroups().map((group) => (
                                <tr key={group.id} role="row" className="border-b border-line bg-raised text-left">
                                    {group.headers.map((header) => {
                                        const direction = header.column.getIsSorted();

                                        return (
                                            <th
                                                key={header.id}
                                                role="columnheader"
                                                scope="col"
                                                aria-sort={
                                                    direction === 'asc'
                                                        ? 'ascending'
                                                        : direction === 'desc'
                                                          ? 'descending'
                                                          : undefined
                                                }
                                                className="px-3 py-2 text-[12px] font-medium whitespace-nowrap text-muted"
                                            >
                                                {header.column.getCanSort() ? (
                                                    <button
                                                        type="button"
                                                        onClick={header.column.getToggleSortingHandler()}
                                                        className="-mx-1 inline-flex items-center gap-1 rounded px-1 hover:text-ink"
                                                    >
                                                        <table.FlexRender header={header} />
                                                        <SortIcon direction={direction} />
                                                    </button>
                                                ) : (
                                                    <table.FlexRender header={header} />
                                                )}
                                            </th>
                                        );
                                    })}
                                </tr>
                            ))}
                        </thead>
                        <tbody role="rowgroup" className="max-sm:block">
                            {table.getRowModel().rows.map((row) => (
                                <tr
                                    key={row.id}
                                    role="row"
                                    className="border-b border-line last:border-0 hover:bg-raised/60 max-sm:block max-sm:px-3 max-sm:py-2.5"
                                >
                                    {row.getAllCells().map((cell) => (
                                        <td
                                            key={cell.id}
                                            role="cell"
                                            className="px-3 py-2 align-middle max-sm:flex max-sm:items-start max-sm:justify-between max-sm:gap-4 max-sm:px-0 max-sm:py-1"
                                        >
                                            {typeof cell.column.columnDef.header === 'string' && (
                                                <span className="shrink-0 text-[12px] text-muted sm:hidden" aria-hidden>
                                                    {cell.column.columnDef.header}
                                                </span>
                                            )}
                                            <table.FlexRender cell={cell} />
                                        </td>
                                    ))}
                                </tr>
                            ))}
                        </tbody>
                    </table>
                )}
            </div>

            {page.total > 0 && (
                <nav
                    aria-label="Pages"
                    className="flex items-center justify-between gap-3 border-t border-line px-3 py-1.5 text-[12px] text-muted"
                >
                    <p>
                        {page.from ?? 0}–{page.to ?? 0} of {page.total}
                    </p>
                    <div className="flex items-center gap-1">
                        <IconButton
                            label="Previous page"
                            disabled={page.current_page <= 1}
                            onClick={() => update({ page: page.current_page - 1 })}
                        >
                            <ChevronLeft className="size-4" />
                        </IconButton>
                        <span>
                            Page {page.current_page} of {page.last_page}
                        </span>
                        <IconButton
                            label="Next page"
                            disabled={page.current_page >= page.last_page}
                            onClick={() => update({ page: page.current_page + 1 })}
                        >
                            <ChevronRight className="size-4" />
                        </IconButton>
                    </div>
                </nav>
            )}
        </div>
    );
}

function FilterControl({
    filter,
    value,
    onChange,
}: {
    filter: Filter;
    value: string;
    onChange: (value: string) => void;
}) {
    if (filter.type === 'date') {
        return (
            <label className="flex items-center gap-1.5 text-[12px] text-muted max-sm:flex-1">
                {filter.label}
                <input
                    type="date"
                    value={value.slice(0, 10)}
                    onChange={(event) => onChange(event.target.value)}
                    className={cn(control, 'h-8 w-auto max-sm:h-10 max-sm:w-full')}
                />
            </label>
        );
    }

    return (
        <select
            aria-label={filter.label}
            value={value}
            onChange={(event) => onChange(event.target.value)}
            className={cn(control, 'h-8 w-auto max-w-52 max-sm:h-10 max-sm:max-w-none max-sm:flex-1')}
        >
            <option value="">{filter.label}: all</option>
            {filter.options.map((option) => (
                <option key={option.value} value={option.value}>
                    {option.label}
                </option>
            ))}
        </select>
    );
}

function SortIcon({ direction }: { direction: false | 'asc' | 'desc' }) {
    if (direction === 'asc') return <ArrowUp className="size-3" aria-hidden />;
    if (direction === 'desc') return <ArrowDown className="size-3" aria-hidden />;

    return <ChevronsUpDown className="size-3 opacity-50" aria-hidden />;
}

function SearchBox({ label, value, onChange }: { label: string; value: string; onChange: (value: string) => void }) {
    const [text, setText] = useState(value);
    const change = (next: string) => {
        setText(next);
        onChange(next);
    };

    return (
        <div className="relative w-64 max-sm:w-full">
            <Search className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted" />
            <input
                type="search"
                aria-label={label}
                placeholder={label}
                value={text}
                onChange={(event) => change(event.target.value)}
                className={cn(control, 'h-8 pr-8 pl-8 max-sm:h-10 [&::-webkit-search-cancel-button]:hidden')}
            />
            {text && (
                <button
                    type="button"
                    aria-label="Clear search"
                    onClick={() => change('')}
                    className="absolute inset-y-0 right-0 flex w-8 items-center justify-center text-muted hover:text-ink"
                >
                    <X className="size-3.5" />
                </button>
            )}
        </div>
    );
}
