import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { Button } from '@/components/button';
import { InputField } from '@/components/field';
import { PageHeader, Panel } from '@/components/page';

type Settings = Record<
    'password_length' | 'lockout_attempts' | 'lockout_minutes' | 'trial_days' | 'warning_days',
    number | string
>;

const groups: {
    title: string;
    fields: { name: keyof Settings; label: string; hint: string; min: number; max: number }[];
}[] = [
    {
        title: 'Signing in',
        fields: [
            {
                name: 'password_length',
                label: 'Shortest password',
                hint: '8 to 64 characters. Applies to new passwords.',
                min: 8,
                max: 64,
            },
            {
                name: 'lockout_attempts',
                label: 'Failed sign-ins before a lock',
                hint: '3 to 20 in a row.',
                min: 3,
                max: 20,
            },
            { name: 'lockout_minutes', label: 'Lock for (minutes)', hint: '1 to 1440.', min: 1, max: 1440 },
        ],
    },
    {
        title: 'Subscriptions',
        fields: [
            {
                name: 'trial_days',
                label: 'Trial (days)',
                hint: 'Suggested for a new company. 0 to 365.',
                min: 0,
                max: 365,
            },
            {
                name: 'warning_days',
                label: 'Warn before the end (days)',
                hint: 'Shown to those who can renew. 0 to 60.',
                min: 0,
                max: 60,
            },
        ],
    },
];

export default function EditSettings({ values }: { values: Settings }) {
    const form = useForm<Settings>(values);

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.put('/settings', { preserveScroll: true });
    };

    return (
        <>
            <PageHeader title="Settings" description="These apply to every company." />
            <form onSubmit={submit} className="flex max-w-3xl flex-col gap-4" noValidate>
                {groups.map((group) => (
                    <Panel key={group.title} title={group.title}>
                        <div className="grid gap-4 sm:grid-cols-3">
                            {group.fields.map((field) => (
                                <InputField
                                    key={field.name}
                                    label={field.label}
                                    hint={field.hint}
                                    type="number"
                                    required
                                    min={field.min}
                                    max={field.max}
                                    value={form.data[field.name]}
                                    onChange={(event) => form.setData(field.name, event.target.value)}
                                    error={form.errors[field.name]}
                                />
                            ))}
                        </div>
                    </Panel>
                ))}
                <div>
                    <Button type="submit" loading={form.processing}>
                        Save settings
                    </Button>
                </div>
            </form>
        </>
    );
}
