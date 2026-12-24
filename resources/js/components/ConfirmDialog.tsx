import { type KeyboardEvent, type ReactNode, useEffect, useId, useRef } from 'react';
import Button from '@/components/ui/Button';

interface Props {
    open: boolean;
    title: string;
    message: ReactNode;
    confirmLabel: string;
    cancelLabel?: string;
    destructive?: boolean;
    processing?: boolean;
    /** The only path that should send a request. */
    onConfirm: () => void;
    /** Called for Batal, the backdrop, and Escape; must not send a request. */
    onCancel: () => void;
}

export default function ConfirmDialog({
    open,
    title,
    message,
    confirmLabel,
    cancelLabel = 'Batal',
    destructive = true,
    processing = false,
    onConfirm,
    onCancel,
}: Props) {
    const titleId = useId();
    const messageId = useId();
    const dialogRef = useRef<HTMLDivElement>(null);
    const cancelRef = useRef<HTMLButtonElement>(null);

    useEffect(() => {
        if (!open) {
            return;
        }
        const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;
        cancelRef.current?.focus();
        return () => previous?.focus();
    }, [open]);

    // Stops the page behind the backdrop from scrolling while the dialog is open.
    useEffect(() => {
        if (!open) {
            return;
        }
        const { overflow } = document.body.style;
        document.body.style.overflow = 'hidden';
        return () => {
            document.body.style.overflow = overflow;
        };
    }, [open]);

    if (!open) {
        return null;
    }

    const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
        if (event.key === 'Escape') {
            event.stopPropagation();
            onCancel();
            return;
        }
        if (event.key !== 'Tab' || !dialogRef.current) {
            return;
        }
        const focusable = dialogRef.current.querySelectorAll<HTMLElement>('button:not([disabled])');
        if (focusable.length === 0) {
            return;
        }
        const first = focusable[0];
        const last = focusable[focusable.length - 1];
        if (event.shiftKey && document.activeElement === first) {
            event.preventDefault();
            last.focus();
        } else if (!event.shiftKey && document.activeElement === last) {
            event.preventDefault();
            first.focus();
        }
    };

    return (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4" onKeyDown={onKeyDown}>
            <div aria-hidden="true" onClick={onCancel} className="absolute inset-0 bg-gray-900/50" />
            <div
                ref={dialogRef}
                role="dialog"
                aria-modal="true"
                aria-labelledby={titleId}
                aria-describedby={messageId}
                className="relative w-full max-w-md rounded-lg bg-white p-6 shadow-xl"
            >
                <h2 id={titleId} className="text-lg font-semibold text-gray-900">
                    {title}
                </h2>
                <div id={messageId} className="mt-2 text-sm text-gray-600">
                    {message}
                </div>
                <div className="mt-6 flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
                    <Button ref={cancelRef} variant="secondary" onClick={onCancel}>
                        {cancelLabel}
                    </Button>
                    <Button variant={destructive ? 'danger' : 'primary'} onClick={onConfirm} loading={processing}>
                        {confirmLabel}
                    </Button>
                </div>
            </div>
        </div>
    );
}
