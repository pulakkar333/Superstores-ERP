import { X } from 'lucide-react';
import { useEffect, useId, useRef, useState, type ReactNode } from 'react';
import { Button, IconButton } from '@/components/button';
import { InputField } from '@/components/field';
import { cn } from '@/lib/utils';

interface DialogProps {
    open: boolean;
    onClose: () => void;
    title: string;
    description?: ReactNode;
    children?: ReactNode;
    footer?: ReactNode;
    wide?: boolean;
}

/** The browser's own modal dialog keeps focus inside and gives it back on close. */
export function Dialog({ open, onClose, title, description, children, footer, wide }: DialogProps) {
    const ref = useRef<HTMLDialogElement>(null);
    const id = useId();

    useEffect(() => {
        const dialog = ref.current;
        if (open && !dialog?.open) dialog?.showModal();
        if (!open && dialog?.open) dialog.close();
    }, [open]);

    return (
        <dialog
            ref={ref}
            aria-labelledby={`${id}-title`}
            aria-describedby={description ? `${id}-description` : undefined}
            onClose={onClose}
            onMouseDown={(event) => event.target === ref.current && onClose()}
            className={cn(
                'm-auto w-full max-w-md rounded-lg border border-line bg-surface p-0 text-ink shadow-xl backdrop:bg-black/45 max-sm:mb-0 max-sm:max-w-none max-sm:rounded-b-none',
                wide && 'max-w-2xl',
            )}
        >
            {open && (
                <div className="flex max-h-[85dvh] flex-col">
                    <header className="flex items-start justify-between gap-4 border-b border-line px-4 py-3">
                        <div>
                            <h2 id={`${id}-title`} className="text-[15px] font-semibold">
                                {title}
                            </h2>
                            {description && (
                                <div id={`${id}-description`} className="mt-1 text-[13px] text-muted">
                                    {description}
                                </div>
                            )}
                        </div>
                        <IconButton label="Close" onClick={onClose} className="-mt-1 -mr-2">
                            <X className="size-4" />
                        </IconButton>
                    </header>
                    {children && <div className="overflow-y-auto px-4 py-4">{children}</div>}
                    {footer && (
                        <footer className="flex flex-wrap justify-end gap-2 border-t border-line px-4 py-3">
                            {footer}
                        </footer>
                    )}
                </div>
            )}
        </dialog>
    );
}

interface ConfirmDialogProps extends Omit<DialogProps, 'footer'> {
    confirmLabel: string;
    onConfirm: () => void;
    processing?: boolean;
    danger?: boolean;
    /** Asks the person to type this text before they can confirm. */
    typed?: string;
    disabled?: boolean;
}

export function ConfirmDialog({
    confirmLabel,
    onConfirm,
    processing,
    danger,
    typed,
    disabled,
    children,
    ...dialog
}: ConfirmDialogProps) {
    const [entered, setEntered] = useState('');
    const [wasOpen, setWasOpen] = useState(dialog.open);

    if (wasOpen !== dialog.open) {
        setWasOpen(dialog.open);
        setEntered('');
    }

    return (
        <Dialog
            {...dialog}
            footer={
                <>
                    <Button variant="secondary" onClick={dialog.onClose}>
                        Cancel
                    </Button>
                    <Button
                        variant={danger ? 'danger' : 'primary'}
                        onClick={onConfirm}
                        loading={processing}
                        disabled={disabled || (typed !== undefined && entered !== typed)}
                    >
                        {confirmLabel}
                    </Button>
                </>
            }
        >
            {(children || typed !== undefined) && (
                <div className="flex flex-col gap-4">
                    {children}
                    {typed !== undefined && (
                        <InputField
                            label={`Type "${typed}" to confirm`}
                            value={entered}
                            onChange={(event) => setEntered(event.target.value)}
                            autoComplete="off"
                        />
                    )}
                </div>
            )}
        </Dialog>
    );
}
