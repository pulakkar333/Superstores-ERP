import { Form } from '@inertiajs/react';
import { Button } from '@/components/button';
import { InputField, PasswordField } from '@/components/field';
import { PageHeader, Panel } from '@/components/page';

interface Props {
    profile: { name: string; username: string; email: string; phone: string | null };
    passwordLength: number;
}

export default function Profile({ profile, passwordLength }: Props) {
    return (
        <>
            <PageHeader title="Profile" />
            <div className="grid items-start gap-4 lg:grid-cols-2">
                <Panel title="Your details">
                    <Form
                        action="/profile"
                        method="put"
                        options={{ preserveScroll: true }}
                        className="flex flex-col gap-4"
                    >
                        {({ errors, processing }) => (
                            <>
                                <InputField
                                    label="Full name"
                                    name="name"
                                    defaultValue={profile.name}
                                    autoComplete="name"
                                    required
                                    error={errors.name}
                                />
                                <InputField
                                    label="Phone"
                                    name="phone"
                                    type="tel"
                                    defaultValue={profile.phone ?? ''}
                                    autoComplete="tel"
                                    error={errors.phone}
                                />
                                <InputField label="Username" value={profile.username} locked />
                                <InputField
                                    label="Email address"
                                    value={profile.email}
                                    hint="Ask your administrator to change your username or email."
                                    locked
                                />
                                <Button type="submit" loading={processing} className="self-start">
                                    Save details
                                </Button>
                            </>
                        )}
                    </Form>
                </Panel>
                <Panel title="Password" description="Changing it signs you out on your other devices.">
                    <Form
                        action="/profile/password"
                        method="put"
                        options={{ preserveScroll: true }}
                        resetOnSuccess
                        resetOnError
                        className="flex flex-col gap-4"
                    >
                        {({ errors, processing }) => (
                            <>
                                <PasswordField
                                    label="Current password"
                                    name="current_password"
                                    autoComplete="current-password"
                                    required
                                    error={errors.current_password}
                                />
                                <PasswordField
                                    label="New password"
                                    name="password"
                                    autoComplete="new-password"
                                    hint={`At least ${passwordLength} characters.`}
                                    required
                                    error={errors.password}
                                />
                                <PasswordField
                                    label="Repeat new password"
                                    name="password_confirmation"
                                    autoComplete="new-password"
                                    required
                                />
                                <Button type="submit" loading={processing} className="self-start">
                                    Change password
                                </Button>
                            </>
                        )}
                    </Form>
                </Panel>
            </div>
        </>
    );
}
