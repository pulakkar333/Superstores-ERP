import { Link, type InertiaLinkProps } from '@inertiajs/react';
import { LoaderCircle } from 'lucide-react';
import type { ButtonHTMLAttributes } from 'react';
import { cn } from '@/lib/utils';

const base =
    'inline-flex h-8 items-center justify-center [&[hidden]]:hidden gap-1.5 rounded-md px-3 text-[13px] font-medium whitespace-nowrap transition-colors disabled:cursor-not-allowed disabled:opacity-55 max-sm:h-10';

const variants = {
    primary: 'bg-accent text-accent-ink hover:bg-accent/90',
    secondary: 'border border-line bg-surface text-ink hover:bg-raised',
    ghost: 'text-muted hover:bg-raised hover:text-ink',
    danger: 'bg-danger text-white hover:bg-danger/90 dark:text-[#2a0906]',
};

type Variant = keyof typeof variants;

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: Variant;
    loading?: boolean;
}

export function Button({ variant = 'primary', loading = false, className, children, disabled, ...props }: ButtonProps) {
    return (
        <button
            type="button"
            className={cn(base, variants[variant], className)}
            disabled={disabled || loading}
            aria-busy={loading || undefined}
            {...props}
        >
            {loading && <LoaderCircle className="size-3.5 animate-spin" aria-hidden />}
            {children}
        </button>
    );
}

export function LinkButton({ variant = 'primary', className, ...props }: InertiaLinkProps & { variant?: Variant }) {
    return <Link className={cn(base, variants[variant], className)} {...props} />;
}

interface IconButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    label: string;
}

export function IconButton({ label, className, children, ...props }: IconButtonProps) {
    return (
        <button
            type="button"
            aria-label={label}
            title={label}
            className={cn(
                'inline-flex size-8 items-center justify-center rounded-md text-muted [&[hidden]]:hidden transition-colors hover:bg-raised hover:text-ink disabled:cursor-not-allowed disabled:opacity-50 max-sm:size-10',
                className,
            )}
            {...props}
        >
            {children}
        </button>
    );
}
