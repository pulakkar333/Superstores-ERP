import { useEffect, useId, useRef, useState, type ReactNode } from 'react';
import { cn } from '@/lib/utils';

interface DropdownProps {
    label: string;
    trigger: ReactNode;
    children: (close: () => void) => ReactNode;
    className?: string;
    triggerClassName?: string;
    onOpen?: () => void;
}

export function Dropdown({ label, trigger, children, className, triggerClassName, onOpen }: DropdownProps) {
    const [open, setOpen] = useState(false);
    const root = useRef<HTMLDivElement>(null);
    const button = useRef<HTMLButtonElement>(null);
    const id = useId();

    useEffect(() => {
        if (!open) return;

        const onPointerDown = (event: PointerEvent) => {
            if (!root.current?.contains(event.target as Node)) setOpen(false);
        };
        const onKeyDown = (event: KeyboardEvent) => {
            if (event.key !== 'Escape') return;
            setOpen(false);
            button.current?.focus();
        };

        document.addEventListener('pointerdown', onPointerDown);
        document.addEventListener('keydown', onKeyDown);

        return () => {
            document.removeEventListener('pointerdown', onPointerDown);
            document.removeEventListener('keydown', onKeyDown);
        };
    }, [open]);

    return (
        <div ref={root} className="relative min-w-0">
            <button
                ref={button}
                type="button"
                aria-label={label}
                aria-expanded={open}
                aria-controls={id}
                onClick={() => {
                    if (!open) onOpen?.();
                    setOpen(!open);
                }}
                className={cn(
                    'flex h-8 items-center gap-2 rounded-md px-2 text-[13px] text-ink transition-colors hover:bg-raised max-sm:h-10',
                    triggerClassName,
                )}
            >
                {trigger}
            </button>
            {open && (
                <div
                    id={id}
                    className={cn(
                        'absolute right-0 z-40 mt-1 min-w-48 rounded-md border border-line bg-surface p-1 shadow-lg',
                        className,
                    )}
                >
                    {children(() => setOpen(false))}
                </div>
            )}
        </div>
    );
}

export const dropdownItem =
    'flex w-full items-center gap-2 rounded px-2 py-1.5 text-left text-[13px] text-ink hover:bg-raised aria-[current=true]:font-semibold aria-[current=true]:text-accent max-sm:py-2.5';
