import { router, useForm, usePage } from '@inertiajs/react';
import { Pencil, Plus, Star, Trash2 } from 'lucide-react';
import { useId, useState, type FormEvent } from 'react';
import { Badge, StatusBadge } from '@/components/badge';
import { Button, IconButton } from '@/components/button';
import { DataTable, type Column } from '@/components/data-table';
import { ConfirmDialog, Dialog } from '@/components/dialog';
import { InputField, SelectField, TextareaField } from '@/components/field';
import { PageHeader } from '@/components/page';
import { ReadOnlyNotice } from '@/components/states';
import { useAccess } from '@/hooks/use-access';
import { useCompanyUrl } from '@/hooks/use-company-url';
import type { ListQuery } from '@/hooks/use-list-query';
import type { Paginator } from '@/types';

interface Branch {
    id: number;
    name: string;
    code: string;
    phone?: string | null;
    address?: string | null;
    status: string;
    users: number;
    company: string;
    isMain: boolean;
}

type Open = { kind: 'form'; branch: Branch | null } | { kind: 'main' | 'delete'; branch: Branch } | null;

export default function Branches({ branches, query }: { branches: Paginator<Branch>; query: ListQuery }) {
    const auth = usePage().props.auth;
    const access = useAccess();
    const companyUrl = useCompanyUrl();
    const [open, setOpen] = useState<Open>(null);
    const [processing, setProcessing] = useState(false);
    const allCompanies = auth?.isSuperAdmin && !auth.chosenCompany;
    const close = () => setOpen(null);
    const visit = {
        preserveScroll: true,
        onStart: () => setProcessing(true),
        onFinish: () => {
            setProcessing(false);
            close();
        },
    };

    const columns: Column<Branch>[] = [
        {
            accessorKey: 'name',
            header: 'Name',
            cell: ({ row }) => (
                <span className="flex flex-wrap items-center gap-2 font-medium">
                    {row.original.name}
                    {row.original.isMain && <Badge tone="info">Main</Badge>}
                </span>
            ),
        },
        { accessorKey: 'code', header: 'Code' },
        ...(allCompanies ? [{ accessorKey: 'company', header: 'Company', enableSorting: false } as const] : []),
        ...(access.shows('phone')
            ? [
                  {
                      id: 'phone',
                      header: 'Phone',
                      enableSorting: false,
                      accessorFn: (branch: Branch) => branch.phone || '—',
                  },
              ]
            : []),
        ...(access.shows('address')
            ? [
                  {
                      id: 'address',
                      header: 'Address',
                      enableSorting: false,
                      accessorFn: (branch: Branch) => branch.address || '—',
                  },
              ]
            : []),
        { accessorKey: 'users', header: 'Users', enableSorting: false },
        { accessorKey: 'status', header: 'Status', cell: ({ row }) => <StatusBadge status={row.original.status} /> },
        ...(access.canEdit
            ? [
                  {
                      id: 'actions',
                      header: () => <span className="sr-only">Actions</span>,
                      enableSorting: false,
                      cell: ({ row: { original: branch } }: { row: { original: Branch } }) => (
                          <div className="flex justify-end gap-1 max-sm:w-full">
                              <IconButton
                                  label={`Edit ${branch.name}`}
                                  onClick={() => setOpen({ kind: 'form', branch })}
                              >
                                  <Pencil className="size-4" />
                              </IconButton>
                              {!branch.isMain && (
                                  <IconButton
                                      {...access.button('make_main')}
                                      label={`Make ${branch.name} the main branch`}
                                      onClick={() => setOpen({ kind: 'main', branch })}
                                  >
                                      <Star className="size-4" />
                                  </IconButton>
                              )}
                              {!branch.isMain && access.canDelete && (
                                  <IconButton
                                      label={`Delete ${branch.name}`}
                                      onClick={() => setOpen({ kind: 'delete', branch })}
                                  >
                                      <Trash2 className="size-4" />
                                  </IconButton>
                              )}
                          </div>
                      ),
                  },
              ]
            : []),
    ];

    return (
        <>
            <PageHeader
                title="Branches"
                description={allCompanies ? 'Choose a company in the header to add a branch to it.' : undefined}
                actions={
                    access.canEdit &&
                    !allCompanies && (
                        <Button onClick={() => setOpen({ kind: 'form', branch: null })}>
                            <Plus className="size-4" aria-hidden />
                            New branch
                        </Button>
                    )
                }
            />
            {!access.canEdit && <ReadOnlyNotice />}

            <DataTable
                caption="Branches"
                columns={columns}
                page={branches}
                query={query}
                searchLabel="Search branches"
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
                empty={{ title: 'No branches yet', hint: 'Add the stores this company runs.' }}
            />

            <BranchDialog
                key={open?.kind === 'form' ? `form-${open.branch?.id ?? 'new'}` : 'closed'}
                open={open?.kind === 'form'}
                branch={open?.kind === 'form' ? open.branch : null}
                onClose={close}
            />
            <ConfirmDialog
                open={open?.kind === 'main'}
                onClose={close}
                title="Change the main branch?"
                description={`${open?.branch?.name} becomes the main branch. The main branch can't be deleted.`}
                confirmLabel="Make main branch"
                processing={processing}
                onConfirm={() => router.put(companyUrl(`/branches/${open?.branch?.id}/main`), {}, visit)}
            />
            <ConfirmDialog
                open={open?.kind === 'delete'}
                onClose={close}
                title={`Delete ${open?.branch?.name}?`}
                description="This can't be undone. To keep its history, deactivate the branch instead."
                confirmLabel="Delete branch"
                danger
                processing={processing}
                onConfirm={() => router.delete(companyUrl(`/branches/${open?.branch?.id}`), visit)}
            />
        </>
    );
}

function BranchDialog({ open, branch, onClose }: { open: boolean; branch: Branch | null; onClose: () => void }) {
    const id = useId();
    const access = useAccess();
    const companyUrl = useCompanyUrl();
    const form = useForm({
        name: branch?.name ?? '',
        code: branch?.code ?? '',
        phone: branch?.phone ?? '',
        address: branch?.address ?? '',
        status: branch?.status ?? 'active',
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        const options = { preserveScroll: true, onSuccess: onClose };
        if (branch) form.put(companyUrl(`/branches/${branch.id}`), options);
        else form.post(companyUrl('/branches'), options);
    };

    return (
        <Dialog
            open={open}
            onClose={onClose}
            title={branch ? `Edit ${branch.name}` : 'New branch'}
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button type="submit" form={id} loading={form.processing}>
                        {branch ? 'Save branch' : 'Add branch'}
                    </Button>
                </>
            }
        >
            <form id={id} onSubmit={submit} className="grid gap-4 sm:grid-cols-2" noValidate>
                <InputField
                    label="Name"
                    required
                    value={form.data.name}
                    onChange={(event) => form.setData('name', event.target.value)}
                    error={form.errors.name}
                />
                <InputField
                    label="Code"
                    required
                    hint="Short and unique in the company, such as DHN."
                    value={form.data.code}
                    onChange={(event) => form.setData('code', event.target.value.toUpperCase())}
                    error={form.errors.code}
                />
                {access.shows('phone') && (
                    <InputField
                        label="Phone"
                        type="tel"
                        locked={access.locks('phone')}
                        value={form.data.phone}
                        onChange={(event) => form.setData('phone', event.target.value)}
                        error={form.errors.phone}
                    />
                )}
                <SelectField
                    label="Status"
                    locked={branch?.isMain}
                    hint={branch?.isMain ? 'The main branch stays active.' : undefined}
                    value={form.data.status}
                    onChange={(event) => form.setData('status', event.target.value)}
                    error={form.errors.status}
                >
                    <option value="active">Active</option>
                    <option value="inactive">Inactive</option>
                </SelectField>
                {access.shows('address') && (
                    <TextareaField
                        label="Address"
                        className="sm:col-span-2"
                        locked={access.locks('address')}
                        value={form.data.address}
                        onChange={(event) => form.setData('address', event.target.value)}
                        error={form.errors.address}
                    />
                )}
            </form>
        </Dialog>
    );
}
