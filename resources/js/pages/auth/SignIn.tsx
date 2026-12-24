import { Form, Link } from '@inertiajs/react';
import { Button } from '@/components/button';
import { InputField, PasswordField } from '@/components/field';

export default function SignIn() {
    return (
        <Form action="/login" method="post" resetOnError={['password']} className="flex flex-col gap-4">
            {({ errors, processing }) => (
                <>
                    <h1 className="text-[18px] font-semibold">Sign in</h1>
                    <InputField
                        label="Username or email"
                        name="login"
                        autoComplete="username"
                        autoCapitalize="none"
                        spellCheck={false}
                        autoFocus
                        required
                        error={errors.login}
                    />
                    <PasswordField
                        label="Password"
                        name="password"
                        autoComplete="current-password"
                        required
                        error={errors.password}
                    />
                    {errors.login && (
                        <p className="text-[12px] text-muted">
                            If your details are right, your account may be locked for a few minutes, inactive or past
                            its end date. Your administrator can check.
                        </p>
                    )}
                    <Button type="submit" loading={processing} className="h-9">
                        Sign in
                    </Button>
                    <Link href="/forgot-password" className="self-start text-[13px] text-accent hover:underline">
                        Forgot your password?
                    </Link>
                </>
            )}
        </Form>
    );
}
