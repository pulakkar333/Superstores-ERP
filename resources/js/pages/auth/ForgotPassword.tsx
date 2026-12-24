import { Form, Link } from '@inertiajs/react';
import { Button } from '@/components/button';
import { InputField } from '@/components/field';

export default function ForgotPassword() {
    return (
        <Form action="/forgot-password" method="post" resetOnSuccess className="flex flex-col gap-4">
            {({ errors, processing }) => (
                <>
                    <div>
                        <h1 className="text-[18px] font-semibold">Reset your password</h1>
                        <p className="mt-1 text-[13px] text-muted">
                            Enter the email address on your account and we'll send you a link.
                        </p>
                    </div>
                    <InputField
                        label="Email address"
                        name="email"
                        type="email"
                        autoComplete="email"
                        autoFocus
                        required
                        error={errors.email}
                    />
                    <Button type="submit" loading={processing} className="h-9">
                        Send link
                    </Button>
                    <Link href="/login" className="self-start text-[13px] text-accent hover:underline">
                        Back to sign in
                    </Link>
                </>
            )}
        </Form>
    );
}
