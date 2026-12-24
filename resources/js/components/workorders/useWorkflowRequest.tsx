import { router } from '@inertiajs/react';
import { useCallback, useState } from 'react';
import Alert from '@/components/ui/Alert';

export const staleStatusMessage = 'Status work order sudah berubah. Halaman dimuat ulang.';
export const uploadTooLargeMessage = 'Ukuran unggahan terlalu besar.';

type Method = 'post' | 'put' | 'delete';

interface SendOptions {
    forceFormData?: boolean;
    onSuccess?: () => void;
    /** Called for any failed request (validation, status error, 413) so a dialog can close. */
    onFailure?: (errors: Record<string, string>) => void;
}

/**
 * Sends a work order request and tracks its state. An error on the `status` field means the work order
 * moved on (stale or terminal), so the notice is shown and `work_order` and `timeline` are reloaded.
 * A 413 response is reported as a notice instead of Inertia's error modal.
 */
export function useWorkflowRequest() {
    const [processing, setProcessing] = useState(false);
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [notice, setNotice] = useState<string | null>(null);

    const send = useCallback(
        (method: Method, url: string, data: Record<string, unknown>, options: SendOptions = {}) => {
            let statusChanged = false;
            router[method](url, data as never, {
                forceFormData: options.forceFormData,
                preserveScroll: true,
                preserveState: true,
                onStart: () => {
                    setProcessing(true);
                    setErrors({});
                    setNotice(null);
                },
                onSuccess: () => options.onSuccess?.(),
                onError: (bag) => {
                    setErrors(bag);
                    options.onFailure?.(bag);
                    if (bag.status !== undefined) {
                        statusChanged = true;
                        // The server says "Muat ulang halaman."; the page reloads itself, so show the final wording.
                        setNotice(/sudah berubah/i.test(bag.status) ? staleStatusMessage : bag.status);
                    }
                },
                onHttpException: (response) => {
                    if (response.status === 413) {
                        setNotice(uploadTooLargeMessage);
                        options.onFailure?.({ status: uploadTooLargeMessage });
                        return false;
                    }
                },
                onFinish: () => {
                    setProcessing(false);
                    if (statusChanged) {
                        router.reload({ only: ['work_order', 'timeline'] });
                    }
                },
            });
        },
        [],
    );

    return { processing, errors, notice, send };
}

/** Every notice means the request was not applied, so it uses `role="alert"` and is announced on insertion. */
export function Notice({ message }: { message: string | null }) {
    if (!message) {
        return null;
    }
    return <Alert tone="error">{message}</Alert>;
}
