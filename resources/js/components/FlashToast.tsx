import { usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { cx, focusRing } from '@/components/ui/classes';
import Icon from '@/components/ui/Icon';
import type { Toast } from '@/types';

const DISMISS_AFTER_MS = 5000;
const LEAVE_MS = 200;

interface ToastItem extends Toast {
    id: number;
}

/** Flash data crosses a trust boundary, so its shape is checked before anything is rendered. */
export function parseToast(value: unknown): Toast | null {
    if (typeof value !== 'object' || value === null || Array.isArray(value)) {
        return null;
    }
    const { type, message } = value as Record<string, unknown>;
    if ((type !== 'success' && type !== 'error') || typeof message !== 'string' || message === '') {
        return null;
    }
    return { type, message };
}

function prefersReducedMotion(): boolean {
    return window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

export default function FlashToast() {
    const { flash } = usePage();
    const toast: unknown = (flash as Record<string, unknown> | undefined)?.toast;
    const [items, setItems] = useState<ToastItem[]>([]);
    const nextId = useRef(0);
    // Remembers the flash object already shown so re-renders (and StrictMode's double effects) don't duplicate it.
    const shown = useRef<unknown>(undefined);

    useEffect(() => {
        if (toast === shown.current) {
            return;
        }
        shown.current = toast;
        const parsed = parseToast(toast);
        if (!parsed) {
            return;
        }
        nextId.current += 1;
        const id = nextId.current;
        setItems((current) => [...current, { id, ...parsed }]);
    }, [toast]);

    const dismiss = (id: number) => setItems((current) => current.filter((item) => item.id !== id));
    const render = (type: Toast['type']) =>
        items
            .filter((item) => item.type === type)
            .map((item) => <ToastMessage key={item.id} toast={item} onDismiss={() => dismiss(item.id)} />);

    // Both live regions stay mounted so screen readers are already watching them when a toast arrives.
    return (
        <div className="pointer-events-none fixed inset-x-3 top-3 z-50 flex flex-col sm:inset-x-auto sm:top-4 sm:right-4 sm:w-96">
            <div aria-live="assertive" className="flex flex-col gap-2 [&:not(:empty)]:mb-2">
                {render('error')}
            </div>
            <div aria-live="polite" className="flex flex-col gap-2">
                {render('success')}
            </div>
        </div>
    );
}

function ToastMessage({ toast, onDismiss }: { toast: Toast; onDismiss: () => void }) {
    const [paused, setPaused] = useState(false);
    const [leaving, setLeaving] = useState(false);
    const remaining = useRef(DISMISS_AFTER_MS);
    const dismissRef = useRef(onDismiss);
    dismissRef.current = onDismiss;

    const close = () => setLeaving(true);

    useEffect(() => {
        if (paused || leaving) {
            return;
        }
        const startedAt = Date.now();
        const timer = window.setTimeout(() => setLeaving(true), remaining.current);
        return () => {
            window.clearTimeout(timer);
            remaining.current = Math.max(0, remaining.current - (Date.now() - startedAt));
        };
    }, [paused, leaving]);

    useEffect(() => {
        if (!leaving) {
            return;
        }
        const timer = window.setTimeout(() => dismissRef.current(), prefersReducedMotion() ? 0 : LEAVE_MS);
        return () => window.clearTimeout(timer);
    }, [leaving]);

    const isError = toast.type === 'error';

    return (
        <div
            onMouseEnter={() => setPaused(true)}
            onMouseLeave={() => setPaused(false)}
            onFocus={() => setPaused(true)}
            onBlur={(event) => {
                if (!event.currentTarget.contains(event.relatedTarget)) {
                    setPaused(false);
                }
            }}
            className={cx(
                'pointer-events-auto flex w-full items-start gap-3 rounded-lg border border-l-4 border-gray-200 bg-white py-3 pr-2 pl-4 text-sm text-gray-900 shadow-lg transition duration-200 ease-out starting:-translate-y-2 starting:opacity-0 motion-reduce:transition-none',
                isError ? 'border-l-red-600' : 'border-l-green-600',
                leaving && '-translate-y-2 opacity-0',
            )}
        >
            <Icon
                name={isError ? 'alert' : 'check'}
                className={cx('mt-0.5', isError ? 'text-red-600' : 'text-green-600')}
            />
            <p className="min-w-0 flex-1 py-0.5 break-words">
                <span className="sr-only">{isError ? 'Gagal: ' : 'Berhasil: '}</span>
                {toast.message}
            </p>
            <button
                type="button"
                onClick={close}
                aria-label="Tutup notifikasi"
                className={cx(
                    '-my-1 inline-flex size-9 shrink-0 items-center justify-center rounded-md text-gray-600 hover:bg-gray-100 hover:text-gray-900 max-sm:size-11',
                    focusRing,
                )}
            >
                <Icon name="x" size="sm" />
            </button>
        </div>
    );
}
