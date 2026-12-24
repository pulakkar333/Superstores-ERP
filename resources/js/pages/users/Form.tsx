import { router, usePage } from '@inertiajs/react';
import { Controller, useWatch } from 'react-hook-form';
import { useState } from 'react';
import { z } from 'zod';
import { Badge, StatusBadge } from '@/components/badge';
import { Button, LinkButton } from '@/components/button';
import { CheckboxList } from '@/components/checkbox-list';
import { ConfirmDialog } from '@/components/dialog';
import { InputField, SelectField } from '@/components/field';
import { PageHeader, Panel } from '@/components/page';
import { ReadOnlyNotice } from '@/components/states';
import { useAccess } from '@/hooks/use-access';
import { useCompanyUrl } from '@/hooks/use-company-url';
import { useServerForm } from '@/hooks/use-server-form';
import { formatDateTime } from '@/lib/format';
import type { Option } from '@/types';

const optionalDate = z.string().nullable().optional();

const schema = z
    .object({
        name: z.string().trim().min(1, 'Enter the full name.').max(255),
        username: z
            .string()
            .trim()
            .toLowerCase()
            .regex(
                /^[a-z0-9][a-z0-9._-]{2,59}$/,
                'Use 3 to 60 lowercase letters, numbers, dots, dashes or underscores.',
            ),
        email: z.email('Enter a valid email address.'),
        phone: z.string().max(40).nullable().optional(),
        account_type: z.string().optional(),
        access_from: optionalDate,
        access_until: optionalDate,
        demo_days: z.union([z.number(), z.string()]).nullable().optional(),
        data_from: optionalDate,
        data_until: optionalDate,
        branch_ids: z.array(z.number()).min(1, 'Choose at least one branch.').optional(),
        role_ids: z.array(z.number()).optional(),
    })
    .refine((user) => user.account_type !== 'temporary' || user.access_until, {
        path: ['access_until'],
        message: 'Choose the last day.',
    })
    .refine((user) => user.account_type !== 'demo' || Number(user.demo_days) > 0, {
        path: ['demo_days'],
        message: 'Enter how many days the demo lasts.',
    })
    .refine((user) => !user.data_from || !user.data_until || user.data_until >= user.data_from, {
        path: ['data_until'],
        message: 'The last date is before the first.',
    }) satisfies z.ZodType<Values, Values>;

interface Values {
    name: string;
    username: string;
    email: string;
    phone?: string | null;
    account_type?: string;
    access_from?: string | null;
    access_until?: string | null;
    demo_days?: number | string | null;
    data_from?: string | null;
    data_until?: string | null;
    branch_ids?: number[];
    role_ids?: number[];
}

interface Account {
    id: number;
    name: string;
    status: string;
    isLocked: boolean;
    lockedUntil: string | null;
    lastSignedIn: string | null;
    isSelf: boolean;
    canManage: boolean;
}

interface UserFormProps {
    company: Option;
    values: Values;
    account: Account | null;
    branches: Option[];
    roles: Option[];
}

export default function UserForm({ company, values, account, branches, roles }: UserFormProps) {
    const access = useAccess();
    const companyUrl = useCompanyUrl();
    const { register, control, formState, processing, submit } = useServerForm<Values>(schema, values);
    const { errors } = formState;
    const type = useWatch({ control, name: 'account_type' });
    const readOnly = !access.canEdit || account?.canManage === false;
    const isSelf = account?.isSelf ?? false;
    const locked = (name: string) => readOnly || access.locks(name);

    return (
        <>
            <PageHeader title={account ? account.name : 'New user'} description={company.name} />
            {readOnly && (
                <ReadOnlyNotice>
                    {access.canEdit
                        ? 'This user has access beyond your own, so you can view the account but not change it.'
                        : undefined}
                </ReadOnlyNotice>
            )}

            <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_300px]">
                <form
                    onSubmit={submit(account ? 'put' : 'post', companyUrl(account ? `/users/${account.id}` : '/users'))}
                    className="flex min-w-0 flex-col gap-4"
                    noValidate
                >
                    <Panel title="Details">
                        <div className="grid gap-4 sm:grid-cols-2">
                            <InputField
                                label="Full name"
                                required
                                locked={readOnly}
                                autoComplete="off"
                                error={errors.name?.message}
                                {...register('name')}
                            />
                            <InputField
                                label="Username"
                                required
                                locked={readOnly}
                                autoComplete="off"
                                autoCapitalize="none"
                                hint="They sign in with this or their email."
                                error={errors.username?.message}
                                {...register('username')}
                            />
                            <InputField
                                label="Email address"
                                type="email"
                                required
                                locked={readOnly}
                                autoComplete="off"
                                error={errors.email?.message}
                                {...register('email')}
                            />
                            {access.shows('phone') && (
                                <InputField
                                    label="Phone"
                                    type="tel"
                                    locked={locked('phone')}
                                    autoComplete="off"
                                    error={errors.phone?.message}
                                    {...register('phone')}
                                />
                            )}
                        </div>
                    </Panel>

                    {(access.shows('branches') || access.shows('roles')) && (
                        <Panel
                            title="Branches and roles"
                            description={isSelf ? "You can't change your own branches or roles." : undefined}
                        >
                            <div className="grid gap-4 sm:grid-cols-2">
                                {access.shows('branches') && (
                                    <Controller
                                        control={control}
                                        name="branch_ids"
                                        render={({ field }) => (
                                            <CheckboxList
                                                label="Branches"
                                                required
                                                options={branches}
                                                value={field.value ?? []}
                                                onChange={field.onChange}
                                                disabled={locked('branches') || isSelf}
                                                error={errors.branch_ids?.message}
                                                empty="There's no active branch to choose."
                                            />
                                        )}
                                    />
                                )}
                                {access.shows('roles') && (
                                    <Controller
                                        control={control}
                                        name="role_ids"
                                        render={({ field }) => (
                                            <CheckboxList
                                                label="Roles"
                                                options={roles}
                                                value={field.value ?? []}
                                                onChange={field.onChange}
                                                disabled={locked('roles') || isSelf}
                                                error={errors.role_ids?.message}
                                                hint="With several roles, the most generous one wins."
                                                empty="There's no role you can give yet."
                                            />
                                        )}
                                    />
                                )}
                            </div>
                        </Panel>
                    )}

                    {access.shows('account') && (
                        <Panel title="Account type">
                            <div className="grid gap-4 sm:grid-cols-3">
                                <SelectField
                                    label="Type"
                                    locked={locked('account') || isSelf}
                                    error={errors.account_type?.message}
                                    {...register('account_type')}
                                >
                                    <option value="standard">Standard, no end</option>
                                    <option value="temporary">Temporary, between dates</option>
                                    <option value="demo">Demo, from first sign-in</option>
                                </SelectField>
                                {type === 'temporary' && (
                                    <>
                                        <InputField
                                            label="First day"
                                            type="date"
                                            locked={locked('account') || isSelf}
                                            hint="Empty starts now."
                                            error={errors.access_from?.message}
                                            {...register('access_from')}
                                        />
                                        <InputField
                                            label="Last day"
                                            type="date"
                                            required
                                            locked={locked('account') || isSelf}
                                            error={errors.access_until?.message}
                                            {...register('access_until')}
                                        />
                                    </>
                                )}
                                {type === 'demo' && (
                                    <InputField
                                        label="Days"
                                        type="number"
                                        min={1}
                                        max={365}
                                        required
                                        locked={locked('account') || isSelf}
                                        hint="Counted from the next sign-in."
                                        error={errors.demo_days?.message}
                                        {...register('demo_days')}
                                    />
                                )}
                            </div>
                        </Panel>
                    )}

                    {access.shows('data_period') && (
                        <Panel
                            title="Data period"
                            description="Limits the dates of the records they can see. Empty means no limit."
                        >
                            <div className="grid gap-4 sm:grid-cols-3">
                                <InputField
                                    label="First date"
                                    type="date"
                                    locked={locked('data_period') || isSelf}
                                    error={errors.data_from?.message}
                                    {...register('data_from')}
                                />
                                <InputField
                                    label="Last date"
                                    type="date"
                                    locked={locked('data_period') || isSelf}
                                    error={errors.data_until?.message}
                                    {...register('data_until')}
                                />
                            </div>
                        </Panel>
                    )}

                    {!readOnly && (
                        <div className="flex flex-wrap items-center gap-2">
                            <Button type="submit" loading={processing}>
                                {account ? 'Save user' : 'Add user'}
                            </Button>
                            <LinkButton variant="secondary" href={companyUrl('/users')}>
                                {account ? 'Back to users' : 'Cancel'}
                            </LinkButton>
                        </div>
                    )}
                </form>

                {account ? (
                    <AccountPanel account={account} readOnly={readOnly} />
                ) : (
                    <Panel title="What happens next">
                        <p className="text-[13px] text-muted">
                            We email them a link to choose their own password. It works for 60 minutes. If it runs out,
                            you can send another from their account, or they can use “Forgot your password?”.
                        </p>
                    </Panel>
                )}
            </div>
        </>
    );
}

type Confirming = 'suspended' | 'inactive' | 'delete' | null;

const questions = {
    suspended: {
        title: 'Suspend this user?',
        text: "They're signed out by their next click and can't sign in until you activate them.",
        label: 'Suspend user',
    },
    inactive: {
        title: 'Deactivate this user?',
        text: "They're signed out by their next click and can't sign in. Their records stay.",
        label: 'Deactivate user',
    },
    delete: {
        title: 'Delete this user?',
        text: "This can't be undone. The audit history keeps what they did. To keep the account, deactivate it instead.",
        label: 'Delete user',
    },
};

function AccountPanel({ account, readOnly }: { account: Account; readOnly: boolean }) {
    const access = useAccess();
    const companyUrl = useCompanyUrl();
    const timeZone = usePage().props.auth?.company.timezone ?? 'UTC';
    const [confirming, setConfirming] = useState<Confirming>(null);
    const [processing, setProcessing] = useState(false);
    const path = `/users/${account.id}`;
    const options = {
        preserveScroll: true,
        onStart: () => setProcessing(true),
        onFinish: () => {
            setProcessing(false);
            setConfirming(null);
        },
    };
    const setStatus = (status: string) => router.put(companyUrl(`${path}/status`), { status }, options);
    const question = confirming ? questions[confirming] : null;

    return (
        <Panel title="Account">
            <dl className="grid grid-cols-[auto_1fr] items-center gap-x-4 gap-y-2 text-[13px]">
                <dt className="text-muted">Status</dt>
                <dd className="flex flex-wrap gap-1">
                    <StatusBadge status={account.status} />
                    {account.isLocked && <Badge tone="danger">Locked</Badge>}
                </dd>
                {account.isLocked && (
                    <>
                        <dt className="text-muted">Locked until</dt>
                        <dd>{formatDateTime(account.lockedUntil, timeZone)}</dd>
                    </>
                )}
                <dt className="text-muted">Last sign-in</dt>
                <dd>{account.lastSignedIn ? formatDateTime(account.lastSignedIn, timeZone) : 'Never'}</dd>
            </dl>

            {!readOnly && (
                <div className="mt-4 flex flex-col gap-2 border-t border-line pt-4">
                    {account.isLocked && (
                        <Button
                            {...access.button('unlock')}
                            onClick={() => router.delete(companyUrl(`${path}/lock`), options)}
                        >
                            Unlock
                        </Button>
                    )}
                    <Button
                        variant="secondary"
                        {...access.button('reset_link')}
                        onClick={() => router.post(companyUrl(`${path}/reset-link`), {}, options)}
                    >
                        Send reset link
                    </Button>
                    <Button
                        variant="secondary"
                        {...access.button('sign_out')}
                        onClick={() => router.delete(companyUrl(`${path}/sessions`), options)}
                    >
                        Sign out everywhere
                    </Button>
                    {!account.isSelf && account.status !== 'active' && (
                        <Button {...access.button('status')} onClick={() => setStatus('active')}>
                            Activate
                        </Button>
                    )}
                    {!account.isSelf && account.status === 'active' && (
                        <>
                            <Button
                                variant="secondary"
                                {...access.button('status')}
                                onClick={() => setConfirming('suspended')}
                            >
                                Suspend
                            </Button>
                            <Button
                                variant="secondary"
                                {...access.button('status')}
                                onClick={() => setConfirming('inactive')}
                            >
                                Deactivate
                            </Button>
                        </>
                    )}
                    {!account.isSelf && access.canDelete && (
                        <Button variant="ghost" className="text-danger" onClick={() => setConfirming('delete')}>
                            Delete user
                        </Button>
                    )}
                </div>
            )}

            <ConfirmDialog
                open={question !== null}
                onClose={() => setConfirming(null)}
                title={question?.title ?? ''}
                description={question?.text}
                confirmLabel={question?.label ?? ''}
                danger={confirming === 'delete'}
                processing={processing}
                onConfirm={() => {
                    if (confirming === 'delete') router.delete(companyUrl(path), options);
                    else if (confirming) setStatus(confirming);
                }}
            />
        </Panel>
    );
}
