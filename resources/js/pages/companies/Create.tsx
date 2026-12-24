import { z } from 'zod';
import { Button, LinkButton } from '@/components/button';
import { InputField, TextareaField } from '@/components/field';
import { PageHeader, Panel } from '@/components/page';
import { TimezoneField } from '@/components/timezone-field';
import { useServerForm } from '@/hooks/use-server-form';

const schema = z.object({
    name: z.string().trim().min(1, "Enter the company's name.").max(255),
    timezone: z.string().min(1, 'Choose a timezone.'),
    email: z.union([z.literal(''), z.email('Enter a valid email address.')]),
    phone: z.string().max(40),
    address: z.string().max(500),
    trial_days: z
        .union([z.number(), z.string()])
        .refine((days) => Number(days) >= 0 && Number(days) <= 365, 'Enter 0 to 365 days.'),
    branch_name: z.string().trim().min(1, "Enter the main branch's name.").max(255),
    branch_code: z
        .string()
        .trim()
        .regex(/^[A-Za-z0-9_-]{1,20}$/, 'Use up to 20 letters, numbers or dashes.'),
    admin_name: z.string().trim().min(1, "Enter the admin's name.").max(255),
    admin_username: z
        .string()
        .trim()
        .toLowerCase()
        .regex(/^[a-z0-9][a-z0-9._-]{2,59}$/, 'Use 3 to 60 lowercase letters, numbers, dots, dashes or underscores.'),
    admin_email: z.email('Enter a valid email address.'),
}) satisfies z.ZodType<Values, Values>;

interface Values {
    name: string;
    timezone: string;
    email: string;
    phone: string;
    address: string;
    trial_days: number | string;
    branch_name: string;
    branch_code: string;
    admin_name: string;
    admin_username: string;
    admin_email: string;
}

const empty = {
    name: '',
    email: '',
    phone: '',
    address: '',
    branch_name: '',
    branch_code: '',
    admin_name: '',
    admin_username: '',
    admin_email: '',
};

export default function CreateCompany({ trialDays, timezone }: { trialDays: number; timezone: string }) {
    const { register, formState, processing, submit } = useServerForm<Values>(schema, {
        ...empty,
        timezone,
        trial_days: trialDays,
    });
    const { errors } = formState;

    return (
        <>
            <PageHeader title="New company" />
            <form onSubmit={submit('post', '/companies')} className="flex max-w-3xl flex-col gap-4" noValidate>
                <Panel title="Company">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <InputField label="Name" required error={errors.name?.message} {...register('name')} />
                        <TimezoneField current={timezone} error={errors.timezone?.message} {...register('timezone')} />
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
                        <InputField
                            label="Trial days"
                            type="number"
                            min={0}
                            max={365}
                            hint="0 means no trial."
                            error={errors.trial_days?.message}
                            {...register('trial_days')}
                        />
                    </div>
                </Panel>

                <Panel title="Main branch" description="Every company has one main branch. You can add others later.">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <InputField
                            label="Name"
                            required
                            error={errors.branch_name?.message}
                            {...register('branch_name')}
                        />
                        <InputField
                            label="Code"
                            required
                            hint="Short, such as DHN."
                            error={errors.branch_code?.message}
                            {...register('branch_code')}
                        />
                    </div>
                </Panel>

                <Panel
                    title="First admin"
                    description="They run the company. We email them a link to choose their own password."
                >
                    <div className="grid gap-4 sm:grid-cols-2">
                        <InputField
                            label="Full name"
                            required
                            autoComplete="off"
                            error={errors.admin_name?.message}
                            {...register('admin_name')}
                        />
                        <InputField
                            label="Username"
                            required
                            autoComplete="off"
                            autoCapitalize="none"
                            error={errors.admin_username?.message}
                            {...register('admin_username')}
                        />
                        <InputField
                            label="Email address"
                            type="email"
                            required
                            autoComplete="off"
                            error={errors.admin_email?.message}
                            {...register('admin_email')}
                        />
                    </div>
                </Panel>

                <div className="flex flex-wrap items-center gap-2">
                    <Button type="submit" loading={processing}>
                        Add company
                    </Button>
                    <LinkButton variant="secondary" href="/companies">
                        Cancel
                    </LinkButton>
                </div>
            </form>
        </>
    );
}
