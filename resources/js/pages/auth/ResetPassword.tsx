import { Form } from '@inertiajs/react';
import { Button, LinkButton } from '@/components/button';
import { InputField, PasswordField } from '@/components/field';

interface Props {
    token: string;
    email: string;
    valid: boolean;
    passwordLength: number;
}

export default function ResetPassword({ token, email, valid, passwordLength }: Props) {
    if (!valid) {
        return (
            <div className="flex flex-col gap-4">
                <h1 className="text-[18px] font-semibold">This link no longer works</h1>
                <p className="text-[13px] text-muted">
                    Links work once and expire after 60 minutes. Ask for a new one to set your password.
                </p>
                <LinkButton href="/forgot-password" className="h-9">
                    Get a new link
                </LinkButton>
            </div>
        );
    }

    return (
        <Form
            action="/reset-password"
            method="post"
            transform={(data) => ({ ...data, token })}
            resetOnError={['password', 'password_confirmation']}
            className="flex flex-col gap-4"
        >
            {({ errors, processing }) => (
                <>
                    <h1 className="text-[18px] font-semibold">Choose your password</h1>
                    <InputField
                        label="Email address"
                        name="email"
                        type="email"
                        autoComplete="username"
                        defaultValue={email}
                        readOnly
                        error={errors.email}
                    />
                    <PasswordField
                        label="New password"
                        name="password"
                        autoComplete="new-password"
                        hint={`At least ${passwordLength} characters.`}
                        autoFocus
                        required
                        error={errors.password}
                    />
                    <PasswordField
                        label="Repeat new password"
                        name="password_confirmation"
                        autoComplete="new-password"
                        required
                    />
                    <Button type="submit" loading={processing} className="h-9">
                        Save password
                    </Button>
                </>
            )}
        </Form>
    );
}
