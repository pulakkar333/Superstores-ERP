import { LinkButton } from '@/components/button';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

const help: Record<number, string> = {
    403: "Your access doesn't cover this page. If you need it, ask your administrator.",
    404: "This page doesn't exist, or it belongs to another company.",
    429: 'Too many requests. Wait a minute, then try again.',
    500: 'Something went wrong on our side. Try again in a moment.',
};

export default function Error({ error }: Props) {
    return (
        <main className="flex min-h-dvh flex-col items-center justify-center gap-4 bg-canvas px-6 text-center text-ink">
            <p className="text-[13px] text-muted">Error {error.status}</p>
            <h1 className="text-[20px] font-semibold">{error.message}</h1>
            {help[error.status] && <p className="max-w-sm text-[13px] text-muted">{help[error.status]}</p>}
            <LinkButton href="/dashboard" variant="secondary">
                Go to dashboard
            </LinkButton>
        </main>
    );
}
