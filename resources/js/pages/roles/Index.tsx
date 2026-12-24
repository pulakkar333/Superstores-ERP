import { Link, usePage } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { Badge } from '@/components/badge';
import { LinkButton } from '@/components/button';
import { DataTable, type Column } from '@/components/data-table';
import { PageHeader } from '@/components/page';
import { ReadOnlyNotice } from '@/components/states';
import { useAccess } from '@/hooks/use-access';
import { useCompanyUrl } from '@/hooks/use-company-url';
import type { ListQuery } from '@/hooks/use-list-query';
import { formatDateTime } from '@/lib/format';
import type { Paginator } from '@/types';

interface RoleRow {
    id: number;
    name: string;
    description: string | null;
    isBuiltIn: boolean;
    users: number;
    updated_at: string;
    company: string;
}

export default function Roles({ roles, query }: { roles: Paginator<RoleRow>; query: ListQuery }) {
    const auth = usePage().props.auth;
    const access = useAccess();
    const companyUrl = useCompanyUrl();
    const allCompanies = auth?.isSuperAdmin && !auth.chosenCompany;

    const columns: Column<RoleRow>[] = [
        {
            accessorKey: 'name',
            header: 'Name',
            cell: ({ row: { original: role } }) => (
                <span className="flex flex-wrap items-center gap-2">
                    <Link
                        href={companyUrl(`/roles/${role.id}/edit`)}
                        className="font-medium text-accent hover:underline"
                    >
                        {role.name}
                    </Link>
                    {role.isBuiltIn && <Badge>Built in</Badge>}
                </span>
            ),
        },
        ...(allCompanies ? [{ accessorKey: 'company', header: 'Company', enableSorting: false } as const] : []),
        {
            id: 'description',
            header: 'Description',
            enableSorting: false,
            accessorFn: (role) => role.description || '—',
        },
        { accessorKey: 'users', header: 'Users', enableSorting: false },
        {
            accessorKey: 'updated_at',
            header: 'Last changed',
            cell: ({ row }) => formatDateTime(row.original.updated_at, auth?.company.timezone ?? 'UTC'),
        },
    ];

    return (
        <>
            <PageHeader
                title="Roles"
                description={
                    allCompanies
                        ? 'Choose a company in the header to add a role to it.'
                        : 'A role gives its members access to pages. Someone with several roles gets the most generous of them.'
                }
                actions={
                    access.canEdit &&
                    !allCompanies && (
                        <LinkButton href={companyUrl('/roles/create')}>
                            <Plus className="size-4" aria-hidden />
                            New role
                        </LinkButton>
                    )
                }
            />
            {!access.canEdit && <ReadOnlyNotice />}
            <DataTable
                caption="Roles"
                columns={columns}
                page={roles}
                query={query}
                searchLabel="Search roles"
                empty={{ title: 'No roles yet', hint: 'Add a role such as Cashier or Branch Manager.' }}
            />
        </>
    );
}
