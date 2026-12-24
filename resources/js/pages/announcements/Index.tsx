import { router, useForm, usePage } from '@inertiajs/react';
import { Pencil, Plus, Trash2 } from 'lucide-react';
import { useEffect, useId, useState, type FormEvent } from 'react';
import { Badge, StatusBadge } from '@/components/badge';
import { Button, IconButton } from '@/components/button';
import { DataTable, type Column } from '@/components/data-table';
import { ConfirmDialog, Dialog } from '@/components/dialog';
import { InputField, SelectField, TextareaField } from '@/components/field';
import { PageHeader } from '@/components/page';
import type { ListQuery } from '@/hooks/use-list-query';
import { formatDate } from '@/lib/format';
import type { Paginator } from '@/types';

interface AnnouncementRow {
    id: number;
    company_id: number | null;
    company: string | null;
    level: 'info' | 'warning';
    title: string;
    body: string | null;
    starts_on: string;
    ends_on: string | null;
    state: string;
}

interface AnnouncementsProps {
    announcements: Paginator<AnnouncementRow>;
    today: string;
    query: ListQuery;
}

type Open = { kind: 'form'; row: AnnouncementRow | null } | { kind: 'delete'; row: AnnouncementRow } | null;

export default function Announcements({ announcements, today, query }: AnnouncementsProps) {
    const [open, setOpen] = useState<Open>(null);
    const [processing, setProcessing] = useState(false);
    const close = () => setOpen(null);

    const columns: Column<AnnouncementRow>[] = [
        {
            accessorKey: 'title',
            header: 'Title',
            cell: ({ row: { original: row } }) => (
                <div className="min-w-0 max-sm:text-right">
                    <p className="font-medium">{row.title}</p>
                    {row.body && <p className="line-clamp-1 max-w-[48ch] text-muted">{row.body}</p>}
                </div>
            ),
        },
        {
            id: 'level',
            header: 'Shown as',
            enableSorting: false,
            cell: ({ row }) =>
                row.original.level === 'warning' ? (
                    <Badge tone="warning">Warning</Badge>
                ) : (
                    <Badge tone="info">Information</Badge>
                ),
        },
        { id: 'company', header: 'To', enableSorting: false, accessorFn: (row) => row.company ?? 'All companies' },
        {
            accessorKey: 'starts_on',
            header: 'Days',
            cell: ({ row: { original: row } }) => (
                <span className="whitespace-nowrap">
                    {row.ends_on
                        ? `${formatDate(row.starts_on)} – ${formatDate(row.ends_on)}`
                        : `From ${formatDate(row.starts_on)}`}
                </span>
            ),
        },
        {
            id: 'state',
            header: 'State',
            enableSorting: false,
            cell: ({ row }) => <StatusBadge status={row.original.state} />,
        },
        {
            id: 'actions',
            header: () => <span className="sr-only">Actions</span>,
            enableSorting: false,
            cell: ({ row: { original: row } }) => (
                <div className="flex justify-end gap-1 max-sm:w-full">
                    <IconButton label={`Edit ${row.title}`} onClick={() => setOpen({ kind: 'form', row })}>
                        <Pencil className="size-4" />
                    </IconButton>
                    <IconButton label={`Delete ${row.title}`} onClick={() => setOpen({ kind: 'delete', row })}>
                        <Trash2 className="size-4" />
                    </IconButton>
                </div>
            ),
        },
    ];

    return (
        <>
            <PageHeader
                title="Announcements"
                description="Messages to all companies or to one. Everyone finds them under the bell. A warning also shows on top of every page until it's dismissed."
                actions={
                    <Button onClick={() => setOpen({ kind: 'form', row: null })}>
                        <Plus className="size-4" aria-hidden />
                        New announcement
                    </Button>
                }
            />
            <DataTable
                caption="Announcements"
                columns={columns}
                page={announcements}
                query={query}
                searchLabel="Search announcements"
                filters={[
                    {
                        name: 'state',
                        label: 'State',
                        options: [
                            { value: 'showing', label: 'Showing' },
                            { value: 'scheduled', label: 'Scheduled' },
                            { value: 'ended', label: 'Ended' },
                        ],
                    },
                    {
                        name: 'level',
                        label: 'Shown as',
                        options: [
                            { value: 'info', label: 'Information' },
                            { value: 'warning', label: 'Warning' },
                        ],
                    },
                ]}
                empty={{ title: 'No announcements yet', hint: 'Tell companies about new features or planned work.' }}
            />

            <AnnouncementDialog
                key={open?.kind === 'form' ? `form-${open.row?.id ?? 'new'}` : 'closed'}
                open={open?.kind === 'form'}
                row={open?.kind === 'form' ? open.row : null}
                today={today}
                onClose={close}
            />
            <ConfirmDialog
                open={open?.kind === 'delete'}
                onClose={close}
                title={`Delete “${open?.row?.title}”?`}
                description="It disappears for everyone. To keep it in this list, set its last day instead."
                confirmLabel="Delete announcement"
                danger
                processing={processing}
                onConfirm={() =>
                    router.delete(`/announcements/${open?.row?.id}`, {
                        preserveScroll: true,
                        onStart: () => setProcessing(true),
                        onFinish: () => {
                            setProcessing(false);
                            close();
                        },
                    })
                }
            />
        </>
    );
}

interface AnnouncementDialogProps {
    open: boolean;
    row: AnnouncementRow | null;
    today: string;
    onClose: () => void;
}

function AnnouncementDialog({ open, row, today, onClose }: AnnouncementDialogProps) {
    const id = useId();
    const { allCompanies: companies, auth } = usePage().props;
    const form = useForm({
        company_id: row ? String(row.company_id ?? '') : (auth?.chosenCompany ?? ''),
        level: row?.level ?? 'info',
        title: row?.title ?? '',
        body: row?.body ?? '',
        starts_on: row?.starts_on ?? today,
        ends_on: row?.ends_on ?? '',
    });

    useEffect(() => {
        if (open) router.reload({ only: ['allCompanies'] });
    }, [open]);

    const submit = (event: FormEvent) => {
        event.preventDefault();
        const options = { preserveScroll: true, onSuccess: onClose };
        if (row) form.put(`/announcements/${row.id}`, options);
        else form.post('/announcements', options);
    };

    return (
        <Dialog
            open={open}
            onClose={onClose}
            title={row ? 'Edit announcement' : 'New announcement'}
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button type="submit" form={id} loading={form.processing}>
                        {row ? 'Save announcement' : 'Add announcement'}
                    </Button>
                </>
            }
        >
            <form id={id} onSubmit={submit} className="grid gap-4 sm:grid-cols-2" noValidate>
                <SelectField
                    label="To"
                    disabled={!companies}
                    value={form.data.company_id}
                    onChange={(event) => form.setData('company_id', event.target.value)}
                    error={form.errors.company_id}
                >
                    <option value="">All companies</option>
                    {companies?.map((company) => (
                        <option key={company.id} value={company.id}>
                            {company.name}
                        </option>
                    ))}
                </SelectField>
                <SelectField
                    label="Shown as"
                    value={form.data.level}
                    onChange={(event) => form.setData('level', event.target.value as AnnouncementRow['level'])}
                    error={form.errors.level}
                >
                    <option value="info">Information (bell)</option>
                    <option value="warning">Warning (bell and banner)</option>
                </SelectField>
                <InputField
                    label="Title"
                    required
                    className="sm:col-span-2"
                    value={form.data.title}
                    onChange={(event) => form.setData('title', event.target.value)}
                    error={form.errors.title}
                />
                <TextareaField
                    label="Message"
                    className="sm:col-span-2"
                    rows={4}
                    value={form.data.body}
                    onChange={(event) => form.setData('body', event.target.value)}
                    error={form.errors.body}
                />
                <InputField
                    label="First day"
                    required
                    type="date"
                    value={form.data.starts_on}
                    onChange={(event) => form.setData('starts_on', event.target.value)}
                    error={form.errors.starts_on}
                />
                <InputField
                    label="Last day"
                    type="date"
                    hint="Leave empty to keep showing it."
                    value={form.data.ends_on}
                    onChange={(event) => form.setData('ends_on', event.target.value)}
                    error={form.errors.ends_on}
                />
            </form>
        </Dialog>
    );
}
