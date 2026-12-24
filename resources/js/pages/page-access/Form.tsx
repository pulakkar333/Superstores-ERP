import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { Badge } from '@/components/badge';
import { Button, LinkButton } from '@/components/button';
import { Choice } from '@/components/choice';
import { PageHeader, Panel } from '@/components/page';
import { ReadOnlyNotice } from '@/components/states';
import { useAccess } from '@/hooks/use-access';
import { useCompanyUrl } from '@/hooks/use-company-url';
import { allows, elementLevelName, elementLevels, pageLevels, type ElementKind } from '@/lib/levels';
import type { Level, Option } from '@/types';

interface RoleRow extends Option {
    level: Level;
    canManage: boolean;
}

interface ElementRow {
    id: number;
    label: string;
    kind: ElementKind;
    in: string;
    rule: Level | '';
    roles: Record<string, Level>;
    held: Level;
}

interface PageAccessFormProps {
    company: Option;
    page: { id: number; title: string; level: Level; held: Level };
    roles: RoleRow[];
    elements: ElementRow[];
}

export default function PageAccessForm({ company, page, roles, elements }: PageAccessFormProps) {
    const access = useAccess();
    const companyUrl = useCompanyUrl();
    const readOnly = !access.canEdit;
    const form = useForm({
        level: page.level,
        roles: roles.map(({ id, level }) => ({ id, level })),
        elements: elements.map((element) => ({
            id: element.id,
            rule: element.rule,
            roles: roles.map((role) => ({ id: role.id, level: (element.roles[role.id] ?? '') as Level | '' })),
        })),
    });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.put(companyUrl(`/page-access/${page.id}`), { preserveScroll: true });
    };
    const levels = pageLevels.map((option) => ({ ...option, disabled: !allows(page.held, option.value) }));
    const setElement = (index: number, change: Partial<(typeof form.data.elements)[number]>) =>
        form.setData(
            'elements',
            form.data.elements.map((element, at) => (at === index ? { ...element, ...change } : element)),
        );

    return (
        <>
            <PageHeader title={`Access to ${page.title}`} description={company.name} />
            {readOnly && <ReadOnlyNotice />}
            <form onSubmit={submit} className="flex flex-col gap-4" noValidate>
                <Panel
                    title="Who can open this page"
                    description="A person gets the most generous of the company-wide level and their roles. Company Admins always have Full."
                    flush
                >
                    <ul className="text-[13px]">
                        <li className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b border-line bg-raised px-4 py-2">
                            <span className="font-medium">Everyone in the company</span>
                            <Choice
                                label="Everyone in the company"
                                options={levels}
                                value={form.data.level}
                                onChange={(level) => form.setData('level', level)}
                                disabled={readOnly}
                            />
                        </li>
                        {roles.map((role, index) => (
                            <li
                                key={role.id}
                                className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b border-line px-4 py-2 last:border-0"
                            >
                                <span className="flex items-center gap-2">
                                    {role.name}
                                    {!role.canManage && !readOnly && <Badge>Beyond your access</Badge>}
                                </span>
                                <Choice
                                    label={role.name}
                                    options={levels}
                                    value={form.data.roles[index].level}
                                    onChange={(level) =>
                                        form.setData(
                                            'roles',
                                            form.data.roles.map((given, at) =>
                                                at === index ? { ...given, level } : given,
                                            ),
                                        )
                                    }
                                    disabled={readOnly || !role.canManage}
                                />
                            </li>
                        ))}
                        {roles.length === 0 && <li className="px-4 py-3 text-muted">This company has no roles yet.</li>}
                    </ul>
                </Panel>

                {elements.length > 0 && (
                    <Panel
                        title="Fields, sections and buttons"
                        description="Everyone who can change the page can use all of these until you restrict one. A section also limits what's inside it."
                        flush
                    >
                        <ul className="text-[13px]">
                            {elements.map((element, index) => {
                                const value = form.data.elements[index];

                                return (
                                    <li key={element.id} className="border-b border-line px-4 py-2 last:border-0">
                                        <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
                                            <span className={element.in ? 'pl-4' : 'font-medium'}>
                                                {element.label}
                                                <span className="ml-1.5 text-[11px] font-normal text-muted">
                                                    {element.kind}
                                                </span>
                                            </span>
                                            <Choice
                                                label={`Default for ${element.label}`}
                                                options={[
                                                    { value: '' as const, label: 'No rule' },
                                                    ...elementLevels(element.kind).map((option) => ({
                                                        ...option,
                                                        disabled: !allows(element.held, option.value),
                                                    })),
                                                ]}
                                                value={value.rule}
                                                onChange={(rule) => setElement(index, { rule })}
                                                disabled={readOnly || !allows(element.held, 'edit')}
                                            />
                                        </div>
                                        {value.rule !== '' && roles.length > 0 && (
                                            <ul
                                                aria-label={`Roles with their own level for ${element.label}`}
                                                className="mt-2 space-y-1 border-l-2 border-line pl-4"
                                            >
                                                {roles.map((role, at) => (
                                                    <li
                                                        key={role.id}
                                                        className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1"
                                                    >
                                                        <span className="text-muted">{role.name}</span>
                                                        <Choice
                                                            label={`${element.label} for ${role.name}`}
                                                            options={[
                                                                {
                                                                    value: '' as const,
                                                                    label: `Default: ${elementLevelName(element.kind, value.rule || 'edit')}`,
                                                                },
                                                                ...elementLevels(element.kind).map((option) => ({
                                                                    ...option,
                                                                    disabled: !allows(element.held, option.value),
                                                                })),
                                                            ]}
                                                            value={value.roles[at].level}
                                                            onChange={(level) =>
                                                                setElement(index, {
                                                                    roles: value.roles.map((given, other) =>
                                                                        other === at ? { ...given, level } : given,
                                                                    ),
                                                                })
                                                            }
                                                            disabled={readOnly || !role.canManage}
                                                        />
                                                    </li>
                                                ))}
                                            </ul>
                                        )}
                                    </li>
                                );
                            })}
                        </ul>
                    </Panel>
                )}

                <div className="flex flex-wrap items-center gap-2">
                    {!readOnly && (
                        <Button type="submit" loading={form.processing}>
                            Save access
                        </Button>
                    )}
                    <LinkButton variant="secondary" href={companyUrl('/page-access')}>
                        Back to pages
                    </LinkButton>
                </div>
            </form>
        </>
    );
}
