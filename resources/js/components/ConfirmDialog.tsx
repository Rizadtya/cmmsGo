import { type KeyboardEvent, type ReactNode, useEffect, useId, useRef, useState } from 'react';
import Button from '@/components/ui/Button';
import { cx, overlayMotion } from '@/components/ui/classes';
import { usePresence } from '@/components/ui/motion';

const CLOSE_MS = 150;
const focusableSelector = [
    'a[href]',
    'button:not([disabled])',
    'input:not([disabled]):not([type="hidden"])',
    'textarea:not([disabled])',
    'select:not([disabled])',
    '[contenteditable="true"]',
    '[tabindex]:not([tabindex="-1"])',
].join(', ');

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

export default function ConfirmDialog(props: Props) {
    const present = usePresence(props.open, CLOSE_MS);
    // Callers usually clear their state the moment they close, so the fading dialog keeps the last content.
    const [kept, setKept] = useState(props);
    if (props.open && kept !== props) {
        setKept(props);
    }

    if (!present) {
        return null;
    }
    return <DialogView {...(props.open ? props : kept)} closing={!props.open} />;
}

function DialogView({
    title,
    message,
    confirmLabel,
    cancelLabel = 'Batal',
    destructive = true,
    processing = false,
    onConfirm,
    onCancel,
    closing,
}: Props & { closing: boolean }) {
    const titleId = useId();
    const messageId = useId();
    const dialogRef = useRef<HTMLDivElement>(null);
    const cancelRef = useRef<HTMLButtonElement>(null);

    useEffect(() => {
        if (closing) {
            return;
        }
        const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;
        cancelRef.current?.focus();
        return () => previous?.focus();
    }, [closing]);

    // Stops the page behind the backdrop from scrolling. Padding replaces a classic Windows scrollbar.
    useEffect(() => {
        if (closing) {
            return;
        }
        const { overflow, paddingRight } = document.body.style;
        const scrollbar = window.innerWidth - document.documentElement.clientWidth;
        document.body.style.overflow = 'hidden';
        if (scrollbar > 0) {
            document.body.style.paddingRight = `${scrollbar}px`;
        }
        return () => {
            document.body.style.overflow = overflow;
            document.body.style.paddingRight = paddingRight;
        };
    }, [closing]);

    const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
        if (event.key === 'Escape') {
            event.stopPropagation();
            onCancel();
            return;
        }
        if (event.key !== 'Tab' || !dialogRef.current) {
            return;
        }

        const focusable = Array.from(dialogRef.current.querySelectorAll<HTMLElement>(focusableSelector)).filter(
            (element) => element.getClientRects().length > 0 && element.getAttribute('aria-hidden') !== 'true',
        );
        if (focusable.length === 0) {
            return;
        }
        const first = focusable[0];
        const last = focusable[focusable.length - 1];
        const activeInside = document.activeElement !== null && dialogRef.current.contains(document.activeElement);
        if (event.shiftKey && (document.activeElement === first || !activeInside)) {
            event.preventDefault();
            last.focus();
        } else if (!event.shiftKey && (document.activeElement === last || !activeInside)) {
            event.preventDefault();
            first.focus();
        }
    };

    return (
        <div
            inert={closing}
            className={cx('fixed inset-0 z-50 flex items-center justify-center p-4', closing && 'pointer-events-none')}
            onKeyDown={onKeyDown}
        >
            <div
                aria-hidden="true"
                onClick={onCancel}
                className={cx('absolute inset-0 bg-slate-950/65', overlayMotion, closing && 'opacity-0')}
            />
            <div
                ref={dialogRef}
                role="dialog"
                aria-modal="true"
                aria-labelledby={titleId}
                aria-describedby={messageId}
                className={cx(
                    'relative w-full max-w-md rounded-xl border border-border bg-surface p-6 text-ink shadow-xl motion-safe:starting:scale-95',
                    overlayMotion,
                    closing && 'opacity-0 motion-safe:scale-95',
                )}
            >
                <h2 id={titleId} className="text-lg font-semibold text-ink">
                    {title}
                </h2>
                <div id={messageId} className="mt-2 text-sm text-muted">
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
