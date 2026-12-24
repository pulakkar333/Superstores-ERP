import { Eye, EyeOff, Lock } from 'lucide-react';
import {
    useId,
    useState,
    type InputHTMLAttributes,
    type ReactNode,
    type SelectHTMLAttributes,
    type TextareaHTMLAttributes,
} from 'react';
import { cn } from '@/lib/utils';

export const control =
    'w-full rounded-md border border-line bg-surface px-2.5 text-[13px] text-ink placeholder:text-muted/80 [&:not(select):read-only]:bg-raised [&:not(select):read-only]:text-muted disabled:cursor-not-allowed disabled:bg-raised disabled:text-muted aria-invalid:border-danger max-sm:text-base';

interface FieldShellProps {
    label: string;
    error?: string;
    hint?: ReactNode;
    required?: boolean;
    locked?: boolean;
    className?: string;
}

interface Described {
    id: string;
    'aria-invalid'?: true;
    'aria-describedby'?: string;
}

function FieldShell({
    label,
    error,
    hint,
    required,
    locked,
    className,
    children,
}: FieldShellProps & { children: (described: Described) => ReactNode }) {
    const id = useId();
    const describedBy = [hint && `${id}-hint`, error && `${id}-error`].filter(Boolean).join(' ');

    return (
        <div className={cn('flex min-w-0 flex-col gap-1', className)}>
            <label htmlFor={id} className="flex items-center gap-1 text-[12px] font-medium text-ink">
                {label}
                {required && (
                    <span className="text-danger" aria-hidden>
                        *
                    </span>
                )}
                {locked && <Lock className="size-3 text-muted" aria-label="Read only" />}
            </label>
            {children({ id, 'aria-invalid': error ? true : undefined, 'aria-describedby': describedBy || undefined })}
            {hint && (
                <p id={`${id}-hint`} className="text-[12px] text-muted">
                    {hint}
                </p>
            )}
            {error && (
                <p id={`${id}-error`} className="text-[12px] text-danger">
                    {error}
                </p>
            )}
        </div>
    );
}

type InputFieldProps = FieldShellProps & InputHTMLAttributes<HTMLInputElement>;

export function InputField({ label, error, hint, required, locked, className, ...props }: InputFieldProps) {
    return (
        <FieldShell {...{ label, error, hint, required, locked, className }}>
            {(described) => (
                <input
                    {...described}
                    {...props}
                    aria-required={required || undefined}
                    readOnly={locked || props.readOnly}
                    className={cn(control, 'h-8 max-sm:h-10')}
                />
            )}
        </FieldShell>
    );
}

export function PasswordField({ label, error, hint, required, className, ...props }: InputFieldProps) {
    const [visible, setVisible] = useState(false);

    return (
        <FieldShell {...{ label, error, hint, required, className }}>
            {(described) => (
                <div className="relative">
                    <input
                        {...described}
                        {...props}
                        aria-required={required || undefined}
                        type={visible ? 'text' : 'password'}
                        className={cn(control, 'h-8 pr-9 max-sm:h-10')}
                    />
                    <button
                        type="button"
                        aria-label={visible ? 'Hide password' : 'Show password'}
                        onClick={() => setVisible(!visible)}
                        className="absolute inset-y-0 right-0 flex w-9 items-center justify-center rounded-md text-muted hover:text-ink"
                    >
                        {visible ? <EyeOff className="size-4" /> : <Eye className="size-4" />}
                    </button>
                </div>
            )}
        </FieldShell>
    );
}

export function TextareaField({
    label,
    error,
    hint,
    required,
    locked,
    className,
    ...props
}: FieldShellProps & TextareaHTMLAttributes<HTMLTextAreaElement>) {
    return (
        <FieldShell {...{ label, error, hint, required, locked, className }}>
            {(described) => (
                <textarea
                    rows={3}
                    {...described}
                    {...props}
                    aria-required={required || undefined}
                    readOnly={locked || props.readOnly}
                    className={cn(control, 'py-1.5')}
                />
            )}
        </FieldShell>
    );
}

export function SelectField({
    label,
    error,
    hint,
    required,
    locked,
    className,
    children,
    ...props
}: FieldShellProps & SelectHTMLAttributes<HTMLSelectElement>) {
    return (
        <FieldShell {...{ label, error, hint, required, locked, className }}>
            {(described) => (
                <select
                    {...described}
                    {...props}
                    aria-required={required || undefined}
                    disabled={locked || props.disabled}
                    className={cn(control, 'h-8 max-sm:h-10')}
                >
                    {children}
                </select>
            )}
        </FieldShell>
    );
}

interface CheckboxProps extends InputHTMLAttributes<HTMLInputElement> {
    label: ReactNode;
    hint?: ReactNode;
}

export function Checkbox({ label, hint, className, ...props }: CheckboxProps) {
    const id = useId();

    return (
        <div className={cn('flex items-start gap-2 max-sm:py-1.5', className)}>
            <input
                id={id}
                type="checkbox"
                aria-describedby={hint ? `${id}-hint` : undefined}
                className="mt-1 size-4 shrink-0 accent-accent disabled:cursor-not-allowed"
                {...props}
            />
            <div className="min-w-0">
                <label htmlFor={id} className="text-[13px] text-ink">
                    {label}
                </label>
                {hint && (
                    <p id={`${id}-hint`} className="text-[12px] text-muted">
                        {hint}
                    </p>
                )}
            </div>
        </div>
    );
}
