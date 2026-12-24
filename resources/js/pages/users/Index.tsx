import { Link, usePage } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { Badge, StatusBadge } from '@/components/badge';
import { LinkButton } from '@/components/button';
import { DataTable, type Column, type Filter } from '@/components/data-table';
import { PageHeader } from '@/components/page';
import { ReadOnlyNotice } from '@/components/states';
import { useAccess } from '@/hooks/use-access';
import { useCompanyUrl } from '@/hooks/use-company-url';
import type { ListQuery } from '@/hooks/use-list-query';
import { formatDate, formatDateTime } from '@/lib/format';
import type { Option, Paginator } from '@/types';

interface UserRow {
    id: number;
    name: string;
    username: string;
    email: string;
    phone?: string | null;
    status: string;
    isLocked: boolean;
    account_type?: string;
    access_until?: string | null;
    roles?: string[];
    branches?: string[];
    lastSignedIn: string | null;
    company: string;
}

interface UsersProps {
    users: Paginator<UserRow>;
    query: ListQuery;
    roles: Option[];
    branches: Option[];
}

const options = (items: Option[]) => items.map((item) => ({ value: String(item.id), label: item.name }));

export default function Users({ users, query, roles, branches }: UsersProps) {
    const auth = usePage().props.auth;
    const access = useAccess();
    const companyUrl = useCompanyUrl();
    const allCompanies = auth?.isSuperAdmin && !auth.chosenCompany;
    const timeZone = auth?.company.timezone ?? 'UTC';

    const columns: Column<UserRow>[] = [
        {
            accessorKey: 'name',
            header: 'Name',
            cell: ({ row: { original: user } }) => (
                <div className="min-w-0 max-sm:text-right">
                    <Link
                        href={companyUrl(`/users/${user.id}/edit`)}
                        className="font-medium text-accent hover:underline"
                    >
                        {user.name}
                    </Link>
                    <p className="text-[12px] break-all text-muted">{user.username}</p>
                </div>
            ),
        },
        { accessorKey: 'email', header: 'Email' },
        ...(allCompanies ? [{ accessorKey: 'company', header: 'Company', enableSorting: false } as const] : []),
        ...(access.shows('phone')
            ? [{ id: 'phone', header: 'Phone', enableSorting: false, accessorFn: (user: UserRow) => user.phone || '—' }]
            : []),
        ...(access.shows('roles')
            ? [
                  {
                      id: 'roles',
                      header: 'Roles',
                      enableSorting: false,
                      accessorFn: (user: UserRow) => user.roles?.join(', ') || 'No role',
                  },
              ]
            : []),
        ...(access.shows('branches')
            ? [
                  {
                      id: 'branches',
                      header: 'Branches',
                      enableSorting: false,
                      accessorFn: (user: UserRow) => user.branches?.join(', '),
                  },
              ]
            : []),
        {
            id: 'last_signed_in_at',
            header: 'Last sign-in',
            accessorFn: (user) => (user.lastSignedIn ? formatDateTime(user.lastSignedIn, timeZone) : 'Never'),
        },
        {
            accessorKey: 'status',
            header: 'Status',
            enableSorting: false,
            cell: ({ row: { original: user } }) => (
                <span className="flex flex-wrap gap-1 max-sm:justify-end">
                    <StatusBadge status={user.status} />
                    {user.isLocked && <Badge tone="danger">Locked</Badge>}
                    {user.account_type === 'temporary' && (
                        <Badge tone="warning">Until {formatDate(user.access_until ?? null)}</Badge>
                    )}
                    {user.account_type === 'demo' && <Badge tone="info">Demo</Badge>}
                </span>
            ),
        },
    ];

    const filters: Filter[] = [
        {
            name: 'status',
            label: 'Status',
            options: [
                { value: 'active', label: 'Active' },
                { value: 'inactive', label: 'Inactive' },
                { value: 'suspended', label: 'Suspended' },
                { value: 'locked', label: 'Locked' },
            ],
        },
        ...(access.shows('account')
            ? [
                  {
                      name: 'type',
                      label: 'Account',
                      options: [
                          { value: 'standard', label: 'Standard' },
                          { value: 'temporary', label: 'Temporary' },
                          { value: 'demo', label: 'Demo' },
                      ],
                  },
              ]
            : []),
        ...(roles.length > 0 ? [{ name: 'role', label: 'Role', options: options(roles) }] : []),
        ...(branches.length > 1 ? [{ name: 'branch', label: 'Branch', options: options(branches) }] : []),
    ];

    return (
        <>
            <PageHeader
                title="Users"
                description={allCompanies ? 'Choose a company in the header to add a user to it.' : undefined}
                actions={
                    access.canEdit &&
                    !allCompanies && (
                        <LinkButton href={companyUrl('/users/create')}>
                            <Plus className="size-4" aria-hidden />
                            New user
                        </LinkButton>
                    )
                }
            />
            {!access.canEdit && <ReadOnlyNotice />}
            <DataTable
                caption="Users"
                columns={columns}
                page={users}
                query={query}
                searchLabel="Search users"
                filters={filters}
                empty={{ title: 'No users yet', hint: 'Add the people who work in this company.' }}
            />
        </>
    );
}
