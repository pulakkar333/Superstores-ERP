import { usePage } from '@inertiajs/react';
import { Download } from 'lucide-react';
import { useState } from 'react';
import { Button } from '@/components/button';
import { DataTable, type Column } from '@/components/data-table';
import { Dialog } from '@/components/dialog';
import { PageHeader } from '@/components/page';
import { useAccess } from '@/hooks/use-access';
import type { ListQuery } from '@/hooks/use-list-query';
import { displayValue, humanize } from '@/lib/audit';
import { formatDateTime } from '@/lib/format';
import type { Paginator } from '@/types';

interface Entry {
    id: number;
    action: string;
    actor_name: string | null;
    company: string | null;
    subject_type: string;
    subject_name: string | null;
    changes: Record<string, { old: unknown; new: unknown }>;
    /** False when some values are hidden from this user. */
    isComplete: boolean;
    ip_address?: string | null;
    created_at: string;
}

interface AuditHistoryProps {
    entries: Paginator<Entry>;
    actions: string[];
    types: string[];
    query: ListQuery;
}

export default function AuditHistory({ entries, actions, types, query }: AuditHistoryProps) {
    const auth = usePage().props.auth;
    const access = useAccess();
    const [open, setOpen] = useState<Entry | null>(null);
    const timeZone = auth?.company.timezone ?? 'UTC';
    const allCompanies = auth?.isSuperAdmin && !auth.chosenCompany;
    const names = (values: string[]) => values.map((value) => ({ value, label: humanize(value) }));

    const exportUrl = () => {
        const filled = Object.entries({ company: auth?.chosenCompany, ...query, sort: undefined }).filter(
            ([, value]) => value,
        );

        return `/audit-history/export?${new URLSearchParams(filled as [string, string][])}`;
    };

    const columns: Column<Entry>[] = [
        {
            accessorKey: 'created_at',
            header: 'When',
            cell: ({ row }) => (
                <span className="whitespace-nowrap">{formatDateTime(row.original.created_at, timeZone)}</span>
            ),
        },
        ...(allCompanies
            ? [
                  {
                      id: 'company',
                      header: 'Company',
                      enableSorting: false,
                      accessorFn: (entry: Entry) => entry.company ?? '—',
                  },
              ]
            : []),
        { accessorKey: 'actor_name', header: 'Who', cell: ({ row }) => row.original.actor_name ?? '—' },
        { accessorKey: 'action', header: 'What', cell: ({ row }) => humanize(row.original.action) },
        { id: 'subject', header: 'Record', enableSorting: false, accessorFn: (entry) => entry.subject_name ?? '—' },
        ...(access.shows('ip_address')
            ? [
                  {
                      id: 'ip_address',
                      header: 'IP address',
                      enableSorting: false,
                      accessorFn: (entry: Entry) => entry.ip_address ?? '—',
                  },
              ]
            : []),
        {
            id: 'changes',
            header: 'Changes',
            enableSorting: false,
            cell: ({ row: { original: entry } }) => {
                const count = Object.keys(entry.changes).length;
                if (count === 0) return entry.isComplete ? '—' : 'Hidden from you';

                return (
                    <button
                        type="button"
                        className="font-medium whitespace-nowrap text-accent hover:underline"
                        onClick={() => setOpen(entry)}
                    >
                        View {count === 1 ? '1 value' : `${count} values`}
                    </button>
                );
            },
        },
    ];

    return (
        <>
            <PageHeader
                title="Audit History"
                description="Who changed what, and when. Nothing here can be changed or deleted."
            />
            <DataTable
                caption="Audit history"
                columns={columns}
                page={entries}
                query={query}
                searchLabel="Search people and records"
                filters={[
                    { name: 'action', label: 'What', options: names(actions) },
                    { name: 'type', label: 'Record', options: names(types) },
                    { name: 'from', label: 'From', type: 'date' },
                    { name: 'until', label: 'Until', type: 'date' },
                ]}
                toolbar={
                    <Button
                        variant="secondary"
                        {...access.button('export')}
                        onClick={() => window.location.assign(exportUrl())}
                    >
                        <Download className="size-4" aria-hidden />
                        Export CSV
                    </Button>
                }
                empty={{ title: 'Nothing has happened yet' }}
            />
            <Dialog
                wide
                open={open !== null}
                onClose={() => setOpen(null)}
                title={open ? humanize(open.action) : ''}
                description={
                    open &&
                    `${open.subject_name ?? 'No record'} · ${open.actor_name ?? 'Unknown'} · ${formatDateTime(open.created_at, timeZone)}`
                }
            >
                {open && <Changes entry={open} />}
            </Dialog>
        </>
    );
}

function Changes({ entry }: { entry: Entry }) {
    return (
        <>
            <div className="overflow-x-auto">
                <table className="w-full border-collapse text-[13px]">
                    <thead>
                        <tr className="border-b border-line text-left text-[12px] text-muted">
                            <th scope="col" className="py-1.5 pr-4 font-medium">
                                Value
                            </th>
                            <th scope="col" className="py-1.5 pr-4 font-medium">
                                Before
                            </th>
                            <th scope="col" className="py-1.5 font-medium">
                                After
                            </th>
                        </tr>
                    </thead>
                    <tbody>
                        {Object.entries(entry.changes)
                            .toSorted(([a], [b]) => a.localeCompare(b))
                            .map(([name, change]) => (
                                <tr key={name} className="border-b border-line align-top last:border-0">
                                    <th scope="row" className="py-1.5 pr-4 text-left font-medium">
                                        {humanize(name)}
                                    </th>
                                    <td className="py-1.5 pr-4 break-words text-muted">{displayValue(change.old)}</td>
                                    <td className="py-1.5 break-words">{displayValue(change.new)}</td>
                                </tr>
                            ))}
                    </tbody>
                </table>
            </div>
            {!entry.isComplete && (
                <p className="mt-3 text-[12px] text-muted">Some values are left out, because you may not see them.</p>
            )}
        </>
    );
}
