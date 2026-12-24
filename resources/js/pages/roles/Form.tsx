import { router, usePage } from '@inertiajs/react';
import { ChevronRight, X } from 'lucide-react';
import { useState } from 'react';
import { Controller, useWatch } from 'react-hook-form';
import { z } from 'zod';
import { Badge, StatusBadge } from '@/components/badge';
import { Button, IconButton, LinkButton } from '@/components/button';
import { Choice } from '@/components/choice';
import { CompanyDialog } from '@/components/company-dialog';
import { ConfirmDialog } from '@/components/dialog';
import { InputField, SelectField, TextareaField } from '@/components/field';
import { PageHeader, Panel } from '@/components/page';
import { ReadOnlyNotice } from '@/components/states';
import { useAccess } from '@/hooks/use-access';
import { useCompanyUrl } from '@/hooks/use-company-url';
import { useServerForm } from '@/hooks/use-server-form';
import { allows, elementLevelName, elementLevels, levelNames, pageLevels, type ElementKind } from '@/lib/levels';
import type { Level, Option } from '@/types';

interface ElementAccess {
    id: number;
    label: string;
    kind: ElementKind;
    in: string;
    rule: Level | '';
    level: Level | '';
    held: Level;
}

interface PageRow {
    id: number;
    route: string;
    title: string;
    section: string;
    companyLevel: Level;
    level: Level;
    canLand: boolean;
    held: Level;
    elements: ElementAccess[];
}

interface Member extends Option {
    username: string;
    status: string;
}

interface Role extends Option {
    kind: string;
    isBuiltIn: boolean;
    canManage: boolean;
}

interface RoleFormProps {
    company: Option;
    role: Role | null;
    values: { name: string; description: string | null; landing_page?: string | null };
    pages: PageRow[];
    memberCount?: number;
    members?: Member[];
    candidates?: Member[];
    canChangeMembers?: boolean;
    alternatives?: Option[];
}

interface Values {
    name: string;
    description: string | null;
    landing_page?: string | null;
    pages: { id: number; level: Level }[];
    elements: { id: number; level: Level | '' }[];
}

const level = z.enum(['none', 'hidden', 'read', 'edit', 'full']);

const schema: z.ZodType<Values, Values> = z.object({
    name: z.string().trim().min(1, 'Enter a name.').max(100),
    description: z.string().max(500).nullable(),
    landing_page: z.string().nullable().optional(),
    pages: z.array(z.object({ id: z.number(), level })),
    elements: z.array(z.object({ id: z.number(), level: z.union([level, z.literal('')]) })),
});

export default function RoleForm(props: RoleFormProps) {
    const { company, role, pages } = props;
    const access = useAccess();
    const companyUrl = useCompanyUrl();
    const isSuperAdmin = usePage().props.auth?.isSuperAdmin;
    const [deleting, setDeleting] = useState(false);
    const [copying, setCopying] = useState(false);
    const readOnly = !access.canEdit || role?.isBuiltIn === true || role?.canManage === false;
    const { register, control, formState, processing, submit } = useServerForm<Values>(schema, {
        ...props.values,
        pages: pages.map(({ id, level }) => ({ id, level })),
        elements: pages.flatMap((page) => page.elements.map(({ id, level }) => ({ id, level }))),
    });
    const { errors } = formState;
    const levels = useWatch({ control, name: 'pages' });
    const openable = pages.filter(
        (page, index) =>
            page.canLand && (allows(levels[index]?.level ?? 'none', 'read') || allows(page.companyLevel, 'read')),
    );
    const sections = [...new Set(pages.map((page) => page.section))];

    return (
        <>
            <PageHeader
                title={role?.name ?? 'New role'}
                description={company.name}
                actions={
                    role &&
                    !readOnly && (
                        <>
                            <Button
                                variant="secondary"
                                {...access.button('duplicate')}
                                onClick={() => router.post(companyUrl(`/roles/${role.id}/duplicate`))}
                            >
                                Duplicate
                            </Button>
                            {isSuperAdmin && (
                                <Button variant="secondary" onClick={() => setCopying(true)}>
                                    Copy to a company
                                </Button>
                            )}
                            {access.canDelete && (
                                <Button variant="secondary" className="text-danger" onClick={() => setDeleting(true)}>
                                    Delete
                                </Button>
                            )}
                        </>
                    )
                }
            />
            {readOnly && <ReadOnlyNotice>{reason(role, access.canEdit)}</ReadOnlyNotice>}

            <div className="grid items-start gap-4 xl:grid-cols-[minmax(0,1fr)_320px]">
                <form
                    onSubmit={submit(role ? 'put' : 'post', companyUrl(role ? `/roles/${role.id}` : '/roles'))}
                    className="flex min-w-0 flex-col gap-4"
                    noValidate
                >
                    <Panel title="Details">
                        <div className="grid gap-4 sm:grid-cols-2">
                            <InputField
                                label="Name"
                                required
                                locked={readOnly}
                                autoComplete="off"
                                error={errors.name?.message}
                                {...register('name')}
                            />
                            {access.shows('landing_page') && (
                                <SelectField
                                    label="Landing page"
                                    locked={readOnly || access.locks('landing_page')}
                                    hint="The first page its members see after signing in."
                                    error={errors.landing_page?.message}
                                    {...register('landing_page')}
                                >
                                    <option value="">Dashboard</option>
                                    {openable.map((page) => (
                                        <option key={page.id} value={page.route}>
                                            {page.title}
                                        </option>
                                    ))}
                                </SelectField>
                            )}
                            <TextareaField
                                label="Description"
                                rows={2}
                                className="sm:col-span-2"
                                locked={readOnly}
                                error={errors.description?.message}
                                {...register('description')}
                            />
                        </div>
                    </Panel>

                    <Panel
                        title="Page access"
                        description="Read shows the page, Edit adds and changes, Full also deletes."
                        flush
                    >
                        {sections.map((section) => (
                            <section key={section} aria-label={section}>
                                <h3 className="border-b border-line bg-raised px-4 py-1.5 text-[12px] font-medium text-muted">
                                    {section}
                                </h3>
                                <ul>
                                    {pages.map(
                                        (page, index) =>
                                            page.section === section && (
                                                <li key={page.id} className="border-b border-line last:border-0">
                                                    <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 px-4 py-2">
                                                        <div className="text-[13px]">
                                                            <span className="font-medium">{page.title}</span>
                                                            {page.companyLevel !== 'none' && (
                                                                <span className="ml-2 text-[12px] text-muted">
                                                                    Everyone has {levelNames[page.companyLevel]}
                                                                </span>
                                                            )}
                                                        </div>
                                                        <Controller
                                                            control={control}
                                                            name={`pages.${index}.level`}
                                                            render={({ field }) => (
                                                                <Choice
                                                                    label={`Access to ${page.title}`}
                                                                    options={pageLevels.map((option) => ({
                                                                        ...option,
                                                                        disabled: !allows(page.held, option.value),
                                                                    }))}
                                                                    value={field.value}
                                                                    onChange={field.onChange}
                                                                    disabled={readOnly}
                                                                />
                                                            )}
                                                        />
                                                    </div>
                                                    {page.elements.length > 0 && !role?.isBuiltIn && (
                                                        <details className="group border-t border-line/60">
                                                            <summary className="flex list-none items-center gap-1 px-4 py-1.5 text-[12px] text-muted hover:text-ink">
                                                                <ChevronRight
                                                                    className="size-3.5 transition-transform group-open:rotate-90"
                                                                    aria-hidden
                                                                />
                                                                Fields and buttons
                                                                <Restricted elements={page.elements} />
                                                            </summary>
                                                            <ul className="space-y-1 bg-raised/60 px-4 py-2">
                                                                {page.elements.map((element) => (
                                                                    <li
                                                                        key={element.id}
                                                                        className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1"
                                                                    >
                                                                        <span
                                                                            className={
                                                                                element.in
                                                                                    ? 'pl-4 text-[13px]'
                                                                                    : 'text-[13px]'
                                                                            }
                                                                        >
                                                                            {element.label}
                                                                            <span className="ml-1.5 text-[11px] text-muted">
                                                                                {element.kind}
                                                                            </span>
                                                                        </span>
                                                                        <Controller
                                                                            control={control}
                                                                            name={`elements.${elementIndex(pages, element.id)}.level`}
                                                                            render={({ field }) => (
                                                                                <Choice
                                                                                    label={`${element.label} on ${page.title}`}
                                                                                    options={[
                                                                                        {
                                                                                            value: '',
                                                                                            label: `Default: ${elementLevelName(element.kind, element.rule || 'edit')}`,
                                                                                        },
                                                                                        ...elementLevels(
                                                                                            element.kind,
                                                                                        ).map((option) => ({
                                                                                            ...option,
                                                                                            disabled: !allows(
                                                                                                element.held,
                                                                                                option.value,
                                                                                            ),
                                                                                        })),
                                                                                    ]}
                                                                                    value={field.value}
                                                                                    onChange={field.onChange}
                                                                                    disabled={readOnly}
                                                                                />
                                                                            )}
                                                                        />
                                                                    </li>
                                                                ))}
                                                            </ul>
                                                        </details>
                                                    )}
                                                </li>
                                            ),
                                    )}
                                </ul>
                            </section>
                        ))}
                    </Panel>

                    {!readOnly && (
                        <div className="flex flex-wrap items-center gap-2">
                            <Button type="submit" loading={processing}>
                                {role ? 'Save role' : 'Add role'}
                            </Button>
                            <LinkButton variant="secondary" href={companyUrl('/roles')}>
                                {role ? 'Back to roles' : 'Cancel'}
                            </LinkButton>
                        </div>
                    )}
                </form>

                {role && <Members {...props} role={role} />}
            </div>

            {role && (
                <DeleteRole
                    open={deleting}
                    onClose={() => setDeleting(false)}
                    role={role}
                    members={props.memberCount ?? 0}
                    alternatives={props.alternatives ?? []}
                />
            )}
            {role && isSuperAdmin && (
                <CompanyDialog
                    open={copying}
                    onClose={() => setCopying(false)}
                    title={`Copy ${role.name} to a company`}
                    description="The copy gets the same access, but no members. Pages the company can't use are left out."
                    label="Copy to"
                    confirmLabel="Copy role"
                    except={company.id}
                    url={companyUrl(`/roles/${role.id}/copies`)}
                />
            )}
        </>
    );
}

function reason(role: Role | null, canEdit: boolean) {
    if (role?.kind === 'super_admin')
        return 'This role is built in. Its members can do everything in the whole system.';
    if (role?.isBuiltIn)
        return 'This role is built in. Its members have full access to every page enabled for the company.';
    if (canEdit) return 'This role has access beyond your own, so you can view it but not change it.';

    return undefined;
}

function elementIndex(pages: PageRow[], id: number) {
    return pages.flatMap((page) => page.elements).findIndex((element) => element.id === id);
}

function Restricted({ elements }: { elements: ElementAccess[] }) {
    const count = elements.filter((element) => element.rule).length;

    return count > 0 ? <Badge tone="warning">{count} restricted</Badge> : null;
}

function Members({
    role,
    memberCount = 0,
    members,
    candidates = [],
    canChangeMembers,
}: RoleFormProps & { role: Role }) {
    const access = useAccess();
    const companyUrl = useCompanyUrl();
    const [chosen, setChosen] = useState('');
    const change = canChangeMembers && access.canEdit && !access.locks('members');
    const path = `/roles/${role.id}/members`;

    return (
        <Panel title={`Members (${memberCount})`}>
            {!members && <p className="text-[13px] text-muted">You can't see who has this role.</p>}
            {members?.length === 0 && <p className="text-[13px] text-muted">Nobody has this role yet.</p>}
            {members && members.length > 0 && (
                <ul className="-mx-1 max-h-96 overflow-y-auto">
                    {members.map((member) => (
                        <li key={member.id} className="flex items-center justify-between gap-2 px-1 py-1 text-[13px]">
                            <span className="min-w-0">
                                <span className="block truncate font-medium">{member.name}</span>
                                <span className="block truncate text-[12px] text-muted">{member.username}</span>
                            </span>
                            <span className="flex items-center gap-1">
                                {member.status !== 'active' && <StatusBadge status={member.status} />}
                                {change && (
                                    <IconButton
                                        label={`Remove ${member.name} from this role`}
                                        onClick={() =>
                                            router.delete(companyUrl(`${path}/${member.id}`), { preserveScroll: true })
                                        }
                                    >
                                        <X className="size-4" />
                                    </IconButton>
                                )}
                            </span>
                        </li>
                    ))}
                </ul>
            )}
            {change && candidates.length > 0 && (
                <form
                    className="mt-3 flex items-end gap-2 border-t border-line pt-3"
                    onSubmit={(event) => {
                        event.preventDefault();
                        router.post(
                            companyUrl(path),
                            { user_id: Number(chosen) },
                            { preserveScroll: true, onSuccess: () => setChosen('') },
                        );
                    }}
                >
                    <SelectField
                        label="Add a member"
                        className="flex-1"
                        value={chosen}
                        onChange={(event) => setChosen(event.target.value)}
                    >
                        <option value="">Choose a user</option>
                        {candidates.map((user) => (
                            <option key={user.id} value={user.id}>
                                {user.name} ({user.username})
                            </option>
                        ))}
                    </SelectField>
                    <Button type="submit" variant="secondary" disabled={!chosen}>
                        Add
                    </Button>
                </form>
            )}
        </Panel>
    );
}

interface DeleteRoleProps {
    open: boolean;
    onClose: () => void;
    role: Role;
    members: number;
    alternatives: Option[];
}

function DeleteRole({ open, onClose, role, members, alternatives }: DeleteRoleProps) {
    const companyUrl = useCompanyUrl();
    const [choice, setChoice] = useState<'move' | 'remove'>(alternatives.length > 0 ? 'move' : 'remove');
    const [target, setTarget] = useState('');
    const [processing, setProcessing] = useState(false);
    const people = members === 1 ? '1 user has' : `${members} users have`;

    return (
        <ConfirmDialog
            open={open}
            onClose={onClose}
            title={`Delete ${role.name}?`}
            description={
                members > 0
                    ? `${people} this role. Choose what happens to them.`
                    : "Nobody has this role. This can't be undone."
            }
            confirmLabel="Delete role"
            danger
            processing={processing}
            disabled={members > 0 && choice === 'move' && !target}
            onConfirm={() =>
                router.delete(companyUrl(`/roles/${role.id}`), {
                    data: members > 0 ? { members: choice, move_to: choice === 'move' ? Number(target) : null } : {},
                    onStart: () => setProcessing(true),
                    onFinish: () => {
                        setProcessing(false);
                        onClose();
                    },
                })
            }
        >
            {members > 0 && (
                <div className="flex flex-col gap-3">
                    <label className="flex items-start gap-2 text-[13px]">
                        <input
                            type="radio"
                            name="members"
                            className="mt-0.5 size-4 accent-accent"
                            checked={choice === 'move'}
                            disabled={alternatives.length === 0}
                            onChange={() => setChoice('move')}
                        />
                        Move them to another role
                    </label>
                    {choice === 'move' && (
                        <SelectField
                            label="New role"
                            className="pl-6"
                            required
                            value={target}
                            onChange={(event) => setTarget(event.target.value)}
                        >
                            <option value="">Choose a role</option>
                            {alternatives.map((other) => (
                                <option key={other.id} value={other.id}>
                                    {other.name}
                                </option>
                            ))}
                        </SelectField>
                    )}
                    <label className="flex items-start gap-2 text-[13px]">
                        <input
                            type="radio"
                            name="members"
                            className="mt-0.5 size-4 accent-accent"
                            checked={choice === 'remove'}
                            onChange={() => setChoice('remove')}
                        />
                        Take the role away. They keep their other roles, if any.
                    </label>
                </div>
            )}
        </ConfirmDialog>
    );
}
