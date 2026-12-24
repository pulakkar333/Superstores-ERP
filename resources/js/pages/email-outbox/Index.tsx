import { Link, usePage } from '@inertiajs/react';
import { StatusBadge } from '@/components/badge';
import { DataTable, type Column } from '@/components/data-table';
import { PageHeader } from '@/components/page';
import type { ListQuery } from '@/hooks/use-list-query';
import { formatDateTime } from '@/lib/format';
import type { Paginator } from '@/types';

interface EmailRow {
    id: number;
    recipient: string;
    subject: string;
    status: 'sent' | 'failed';
    error: string | null;
    created_at: string;
    user: { id: number; name: string; companyId: number; company: string } | null;
}

export default function EmailOutbox({ emails, query }: { emails: Paginator<EmailRow>; query: ListQuery }) {
    const timezone = usePage().props.auth?.company.timezone ?? 'UTC';

    const columns: Column<EmailRow>[] = [
        {
            accessorKey: 'created_at',
            header: 'Time',
            cell: ({ row }) => (
                <span className="whitespace-nowrap">{formatDateTime(row.original.created_at, timezone)}</span>
            ),
        },
        {
            accessorKey: 'recipient',
            header: 'To',
            cell: ({ row: { original: email } }) => (
                <div className="min-w-0 break-words max-sm:text-right">
                    {email.user ? (
                        <Link
                            href={`/users/${email.user.id}/edit?company=${email.user.companyId}`}
                            className="font-medium text-accent hover:underline"
                        >
                            {email.user.name}
                        </Link>
                    ) : null}
                    <p className={email.user ? 'text-muted' : undefined}>{email.recipient}</p>
                </div>
            ),
        },
        {
            id: 'company',
            header: 'Company',
            enableSorting: false,
            accessorFn: (email) => email.user?.company ?? '—',
        },
        { accessorKey: 'subject', header: 'Subject', enableSorting: false },
        {
            id: 'status',
            header: 'Status',
            enableSorting: false,
            cell: ({ row: { original: email } }) => (
                <div className="flex min-w-0 flex-col items-start gap-1 max-sm:items-end">
                    <StatusBadge status={email.status} />
                    {email.error && <p className="max-w-[40ch] text-[12px] break-words text-danger">{email.error}</p>}
                </div>
            ),
        },
    ];

    return (
        <>
            <PageHeader
                title="Email Outbox"
                description="Every attempt to send an email. The text isn't kept, because it holds links that sign people in. To send one again, open the user and send a new reset link."
            />
            <DataTable
                caption="Emails"
                columns={columns}
                page={emails}
                query={query}
                searchLabel="Search address or subject"
                filters={[
                    {
                        name: 'status',
                        label: 'Status',
                        options: [
                            { value: 'sent', label: 'Sent' },
                            { value: 'failed', label: 'Failed' },
                        ],
                    },
                ]}
                empty={{ title: 'No emails yet', hint: 'Password links show here once the queue worker sends them.' }}
            />
        </>
    );
}
