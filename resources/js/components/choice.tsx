import { useId } from 'react';
import { cn } from '@/lib/utils';

interface ChoiceProps<T extends string> {
    label: string;
    options: { value: T; label: string; disabled?: boolean }[];
    value: T;
    onChange: (value: T) => void;
    disabled?: boolean;
}

/** One option of a few, all in view. These are radio buttons, so arrow keys move between them. */
export function Choice<T extends string>({ label, options, value, onChange, disabled }: ChoiceProps<T>) {
    const name = useId();

    return (
        <div
            role="radiogroup"
            aria-label={label}
            className={cn(
                'inline-flex shrink-0 rounded-md border border-line bg-raised p-0.5',
                disabled && 'opacity-60',
            )}
        >
            {options.map((option) => (
                <label
                    key={option.value}
                    title={option.disabled ? 'Beyond your own access' : undefined}
                    className={cn(
                        'relative flex h-6 min-w-12 cursor-pointer items-center justify-center rounded px-2 text-[12px] text-muted transition-colors has-focus-visible:outline-2 has-focus-visible:outline-accent max-sm:h-9 max-sm:min-w-14',
                        value === option.value
                            ? 'bg-surface font-semibold text-accent shadow-sm ring-1 ring-line'
                            : 'hover:text-ink',
                        (disabled || option.disabled) && 'cursor-not-allowed',
                        option.disabled && value !== option.value && 'line-through opacity-50',
                    )}
                >
                    <input
                        type="radio"
                        name={name}
                        value={option.value}
                        checked={value === option.value}
                        disabled={disabled || option.disabled}
                        onChange={() => onChange(option.value)}
                        className="absolute inset-0 cursor-[inherit] opacity-0"
                    />
                    {option.label}
                </label>
            ))}
        </div>
    );
}
