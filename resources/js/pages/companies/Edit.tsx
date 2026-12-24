import { Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { z } from 'zod';
import { Badge, StatusBadge } from '@/components/badge';
import { Button, LinkButton } from '@/components/button';
import { ConfirmDialog } from '@/components/dialog';
import { InputField, TextareaField } from '@/components/field';
import { PageHeader, Panel } from '@/components/page';
import { Skeleton } from '@/components/states';
import { TimezoneField } from '@/components/timezone-field';
import { useServerForm } from '@/hooks/use-server-form';
import { formatDateTime } from '@/lib/format';

interface Values {
    name: string;
    timezone: string;
    email: string | null;
    phone: string | null;
    address: string | null;
}

const schema = z.object({
    name: z.string().trim().min(1, "Enter the company's name.").max(255),
    timezone: z.string().min(1, 'Choose a timezone.'),
    email: z.union([z.literal(''), z.null(), z.email('Enter a valid email address.')]),
    phone: z.string().max(40).nullable(),
    address: z.string().max(500).nullable(),
}) satisfies z.ZodType<Values, Values>;

interface Company {
    id: number;
    name: string;
    isSystem: boolean;
    status: string;
    created_at: string;
    branches: number;
    users: number;
    roles: number;
}

interface EditCompanyProps {
    company: Company;
    values: Values;
    impact?: { label: string; count: number }[];
}

export default function EditCompany({ company, values, impact }: EditCompanyProps) {
    const { register, formState, processing, submit } = useServerForm<Values>(schema, values);
    const { errors } = formState;

    return (
        <>
            <PageHeader title={company.name} />
            <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_300px]">
                <form
                    onSubmit={submit('put', `/companies/${company.id}`)}
                    className="flex min-w-0 flex-col gap-4"
                    noValidate
                >
                    <Panel title="Details">
                        <div className="grid gap-4 sm:grid-cols-2">
                            <InputField label="Name" required error={errors.name?.message} {...register('name')} />
                            <TimezoneField
                                current={values.timezone}
                                error={errors.timezone?.message}
                                {...register('timezone')}
                            />
                            <InputField
                                label="Email address"
                                type="email"
                                error={errors.email?.message}
                                {...register('email')}
                            />
                            <InputField label="Phone" type="tel" error={errors.phone?.message} {...register('phone')} />
                            <TextareaField
                                label="Address"
                                className="sm:col-span-2"
                                error={errors.address?.message}
                                {...register('address')}
                            />
                        </div>
                    </Panel>
                    <div className="flex flex-wrap items-center gap-2">
                        <Button type="submit" loading={processing}>
                            Save company
                        </Button>
                        <LinkButton variant="secondary" href="/companies">
                            Back to companies
                        </LinkButton>
                    </div>
                </form>

                <Overview company={company} impact={impact} />
            </div>
        </>
    );
}

function Overview({ company, impact }: { company: Company; impact?: EditCompanyProps['impact'] }) {
    const { errors, auth } = usePage().props;
    const [confirming, setConfirming] = useState<'deactivate' | 'delete' | null>(null);
    const [processing, setProcessing] = useState(false);
    const path = `/companies/${company.id}`;
    const isActive = company.status === 'active';
    const options = {
        preserveScroll: true,
        onStart: () => setProcessing(true),
        onFinish: () => setProcessing(false),
        onSuccess: () => setConfirming(null),
    };
    const links = [
        { href: '/users', label: 'Users', count: company.users },
        { href: '/branches', label: 'Branches', count: company.branches },
        { href: '/roles', label: 'Roles', count: company.roles },
        { href: `/company-pages/${company.id}/edit`, label: 'Pages it may use' },
        { href: `/navigation/${company.id}/edit`, label: 'Navigation' },
        { href: '/audit-history', label: 'Audit history' },
    ];

    return (
        <Panel title="Overview">
            <dl className="grid grid-cols-[auto_1fr] items-center gap-x-4 gap-y-2 text-[13px]">
                <dt className="text-muted">Status</dt>
                <dd className="flex flex-wrap gap-1">
                    <StatusBadge status={company.status} />
                    {company.isSystem && <Badge tone="info">System</Badge>}
                </dd>
                <dt className="text-muted">Added</dt>
                <dd>{formatDateTime(company.created_at, auth?.company.timezone ?? 'UTC')}</dd>
            </dl>
            <ul className="mt-4 border-t border-line pt-3 text-[13px]">
                {links.map((link) => (
                    <li key={link.label}>
                        <Link
                            href={`${link.href}?company=${company.id}`}
                            className="flex items-center justify-between rounded py-1 text-accent hover:underline max-sm:py-2"
                        >
                            {link.label}
                            {link.count !== undefined && <span className="text-muted">{link.count}</span>}
                        </Link>
                    </li>
                ))}
            </ul>

            {company.isSystem ? (
                <p className="mt-3 border-t border-line pt-3 text-[12px] text-muted">
                    This company runs the system, so it can't be deactivated or deleted.
                </p>
            ) : (
                <div className="mt-3 flex flex-col gap-2 border-t border-line pt-4">
                    {isActive ? (
                        <Button variant="secondary" onClick={() => setConfirming('deactivate')}>
                            Deactivate company
                        </Button>
                    ) : (
                        <Button onClick={() => router.put(`${path}/status`, { status: 'active' }, options)}>
                            Activate company
                        </Button>
                    )}
                    <Button
                        variant="ghost"
                        className="text-danger"
                        onClick={() => {
                            setConfirming('delete');
                            router.reload({ only: ['impact'] });
                        }}
                    >
                        Delete company
                    </Button>
                </div>
            )}

            <ConfirmDialog
                open={confirming === 'deactivate'}
                onClose={() => setConfirming(null)}
                title={`Deactivate ${company.name}?`}
                description="Everyone in it is signed out by their next click and can't sign in until you activate it. Its records stay."
                confirmLabel="Deactivate company"
                processing={processing}
                onConfirm={() => router.put(`${path}/status`, { status: 'inactive' }, options)}
            />
            <ConfirmDialog
                open={confirming === 'delete'}
                onClose={() => setConfirming(null)}
                title={`Delete ${company.name}?`}
                description="This can't be undone. Only its audit history stays. To keep its records, deactivate it instead."
                confirmLabel="Delete company"
                danger
                typed={company.name}
                disabled={!impact}
                processing={processing}
                onConfirm={() => router.delete(path, { ...options, data: { confirmation: company.name } })}
            >
                {impact ? (
                    <div className="rounded-md border border-danger/25 bg-danger-soft px-3 py-2 text-[13px]">
                        <p className="font-medium text-danger">These records go with it:</p>
                        <dl className="mt-1 grid grid-cols-[auto_1fr] gap-x-4 gap-y-0.5">
                            {impact.map((row) => (
                                <div key={row.label} className="contents">
                                    <dt>{row.label}</dt>
                                    <dd className="font-medium">{row.count}</dd>
                                </div>
                            ))}
                        </dl>
                    </div>
                ) : (
                    <Skeleton rows={3} />
                )}
                {errors.confirmation && <p className="text-[12px] text-danger">{errors.confirmation}</p>}
            </ConfirmDialog>
        </Panel>
    );
}
