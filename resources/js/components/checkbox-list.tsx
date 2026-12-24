import { useId, useState, type ReactNode } from 'react';
import { Checkbox, control } from '@/components/field';
import { cn } from '@/lib/utils';
import type { Option } from '@/types';

interface CheckboxListProps {
    label: string;
    options: Option[];
    value: number[];
    onChange: (value: number[]) => void;
    error?: string;
    hint?: ReactNode;
    required?: boolean;
    disabled?: boolean;
    empty: string;
}

export function CheckboxList({
    label,
    options,
    value,
    onChange,
    error,
    hint,
    required,
    disabled,
    empty,
}: CheckboxListProps) {
    const id = useId();
    const [search, setSearch] = useState('');
    const found = options.filter((option) => option.name.toLowerCase().includes(search.trim().toLowerCase()));

    return (
        <fieldset className="min-w-0" aria-describedby={error ? `${id}-error` : undefined}>
            <legend className="mb-1 text-[12px] font-medium text-ink">
                {label}
                {required && (
                    <span className="ml-1 text-danger" aria-hidden>
                        *
                    </span>
                )}
            </legend>
            {options.length > 8 && (
                <input
                    type="search"
                    aria-label={`Find in ${label.toLowerCase()}`}
                    placeholder="Find"
                    value={search}
                    onChange={(event) => setSearch(event.target.value)}
                    className={cn(control, 'mb-1.5 h-8 max-sm:h-10')}
                />
            )}
            <div
                className={cn(
                    'max-h-56 space-y-1.5 overflow-y-auto rounded-md border border-line px-3 py-2',
                    error && 'border-danger',
                    disabled && 'bg-raised',
                )}
            >
                {options.length === 0 && <p className="text-[13px] text-muted">{empty}</p>}
                {options.length > 0 && found.length === 0 && <p className="text-[13px] text-muted">Nothing found.</p>}
                {found.map((option) => (
                    <Checkbox
                        key={option.id}
                        label={option.name}
                        disabled={disabled}
                        checked={value.includes(option.id)}
                        onChange={(event) =>
                            onChange(
                                event.target.checked
                                    ? [...value, option.id]
                                    : value.filter((chosen) => chosen !== option.id),
                            )
                        }
                    />
                ))}
            </div>
            {hint && <p className="mt-1 text-[12px] text-muted">{hint}</p>}
            {error && (
                <p id={`${id}-error`} className="mt-1 text-[12px] text-danger">
                    {error}
                </p>
            )}
        </fieldset>
    );
}
