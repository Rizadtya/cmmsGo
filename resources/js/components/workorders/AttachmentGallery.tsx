import { type ChangeEvent, useEffect, useId, useRef, useState } from 'react';
import ConfirmDialog from '@/components/ConfirmDialog';
import { errorId } from '@/components/FormField';
import Alert from '@/components/ui/Alert';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import { buttonClass, cx } from '@/components/ui/classes';
import Icon from '@/components/ui/Icon';
import { formatDateTime, formatFileSize } from '@/lib/format';
import { attachmentKindLabels } from '@/lib/labels';
import { photoUploadError } from '@/lib/uploads';
import type { AttachmentKind, AttachmentRow, WorkOrderDetail } from '@/types';
import { Notice, useWorkflowRequest } from './useWorkflowRequest';

const maxPerKind = 5;
const maxPhotosMessage = 'Maksimal 5 foto per jenis.';
const acceptedTypes = 'image/jpeg,image/png,image/webp';
const kinds: AttachmentKind[] = ['problem', 'completion'];

interface Props {
    workOrder: WorkOrderDetail;
}

/** Photos in two sections (problem and completion) with delete and upload controls driven by server flags. */
export default function AttachmentGallery({ workOrder }: Props) {
    const [deleting, setDeleting] = useState<AttachmentRow | null>(null);
    const { processing, notice, send } = useWorkflowRequest();

    function remove() {
        if (!deleting) {
            return;
        }
        send('delete', deleting.url, {}, { onSuccess: () => setDeleting(null), onFailure: () => setDeleting(null) });
    }

    return (
        <Card title="Lampiran" description="Foto kondisi saat dilaporkan dan bukti setelah pekerjaan selesai.">
            <div className="flex flex-col gap-6">
                <Notice message={notice} />
                {kinds.map((kind) => (
                    <KindSection
                        key={kind}
                        workOrder={workOrder}
                        kind={kind}
                        attachments={workOrder.attachments.filter((attachment) => attachment.kind === kind)}
                        canUpload={
                            kind === 'problem' ? workOrder.can.add_problem_photo : workOrder.can.add_completion_photo
                        }
                        onDelete={setDeleting}
                    />
                ))}
            </div>
            <ConfirmDialog
                open={deleting !== null}
                title="Hapus foto?"
                message={
                    <>
                        Foto <strong className="break-all">{deleting?.original_name}</strong> akan dihapus permanen.
                    </>
                }
                confirmLabel="Hapus foto"
                processing={processing}
                onConfirm={remove}
                onCancel={() => setDeleting(null)}
            />
        </Card>
    );
}

interface KindSectionProps {
    workOrder: WorkOrderDetail;
    kind: AttachmentKind;
    attachments: AttachmentRow[];
    canUpload: boolean;
    onDelete: (attachment: AttachmentRow) => void;
}

function KindSection({ workOrder, kind, attachments, canUpload, onDelete }: KindSectionProps) {
    const id = useId();
    const [missing, setMissing] = useState<Set<number>>(() => new Set());
    const heading = attachmentKindLabels[kind];

    return (
        <div aria-labelledby={`${id}-heading`} role="group" className="flex flex-col gap-3">
            <h3 id={`${id}-heading`} className="flex items-center gap-2 text-sm font-semibold text-gray-900">
                {heading}
                <span className="rounded-full bg-gray-100 px-2 text-xs font-medium text-gray-700 tabular-nums">
                    {attachments.length}/{maxPerKind}
                </span>
            </h3>
            {attachments.length === 0 ? (
                // With an upload control below, its hint already says there is nothing yet.
                !canUpload && <p className="text-sm text-gray-600">Belum ada foto.</p>
            ) : (
                <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-4">
                    {attachments.map((attachment) => (
                        <li
                            key={attachment.id}
                            className="flex min-w-0 flex-col overflow-hidden rounded-md border border-gray-200 bg-white"
                        >
                            {missing.has(attachment.id) ? (
                                <div className="flex aspect-[4/3] items-center justify-center gap-2 bg-gray-100 px-3 text-center text-xs text-gray-600">
                                    <Icon name="camera" size="sm" />
                                    Foto tidak tersedia
                                </div>
                            ) : (
                                <a
                                    href={attachment.url}
                                    target="_blank"
                                    rel="noreferrer"
                                    // An outline, inset, because the card clips an outer ring and the image covers an inset one.
                                    className={cx(
                                        'block bg-gray-100 transition-opacity duration-150 hover:opacity-80 motion-reduce:transition-none',
                                        'focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-brand-600',
                                    )}
                                >
                                    <img
                                        src={attachment.url}
                                        alt={attachment.original_name}
                                        loading="lazy"
                                        onError={() => setMissing((current) => new Set(current).add(attachment.id))}
                                        className="aspect-[4/3] w-full object-cover"
                                    />
                                    <span className="sr-only"> (buka di tab baru)</span>
                                </a>
                            )}
                            <div className="flex min-w-0 flex-1 flex-col gap-0.5 p-2">
                                <p
                                    className="truncate text-xs font-medium text-gray-900"
                                    title={attachment.original_name}
                                >
                                    {attachment.original_name}
                                </p>
                                <p className="text-xs text-gray-600">
                                    {formatFileSize(attachment.size_bytes)}
                                    {attachment.uploader && <> · {attachment.uploader.name}</>}
                                </p>
                                <p className="text-xs text-gray-600">
                                    <time dateTime={attachment.created_at}>
                                        {formatDateTime(attachment.created_at)}
                                    </time>
                                </p>
                                {attachment.can_delete && (
                                    <Button
                                        variant="secondary"
                                        onClick={() => onDelete(attachment)}
                                        aria-label={`Hapus foto ${attachment.original_name}`}
                                        leadingIcon={<Icon name="trash" size="sm" />}
                                        className="mt-1.5 self-start"
                                    >
                                        Hapus
                                    </Button>
                                )}
                            </div>
                        </li>
                    ))}
                </ul>
            )}
            {canUpload && <UploadControl workOrder={workOrder} kind={kind} existing={attachments.length} />}
        </div>
    );
}

function UploadControl({
    workOrder,
    kind,
    existing,
}: {
    workOrder: WorkOrderDetail;
    kind: AttachmentKind;
    existing: number;
}) {
    const id = useId();
    const input = useRef<HTMLInputElement>(null);
    const [files, setFiles] = useState<File[]>([]);
    const [previews, setPreviews] = useState<string[]>([]);
    const [localError, setLocalError] = useState<string | null>(null);
    const { processing, errors, notice, send } = useWorkflowRequest();

    useEffect(() => {
        const urls = files.map((file) => URL.createObjectURL(file));
        setPreviews(urls);
        return () => urls.forEach((url) => URL.revokeObjectURL(url));
    }, [files]);

    const remaining = Math.max(0, maxPerKind - existing);

    function choose(event: ChangeEvent<HTMLInputElement>) {
        const chosen = Array.from(event.target.files ?? []);
        const sizeError = photoUploadError(chosen);
        setFiles(sizeError ? [] : chosen);
        setLocalError(chosen.length > remaining ? maxPhotosMessage : sizeError);
        if (sizeError && input.current) {
            input.current.value = '';
        }
    }

    function reset() {
        setFiles([]);
        setLocalError(null);
        if (input.current) {
            input.current.value = '';
        }
    }

    function upload() {
        if (files.length === 0 || files.length > remaining) {
            setLocalError(files.length === 0 ? 'Pilih foto terlebih dahulu.' : maxPhotosMessage);
            return;
        }
        send(
            'post',
            `/work-orders/${workOrder.id}/attachments`,
            { kind, photos: files },
            { forceFormData: true, onSuccess: reset },
        );
    }

    const serverErrors = Object.entries(errors)
        .filter(([field]) => field === 'photos' || field.startsWith('photos.') || field === 'kind')
        .map(([, message]) => message);
    const messages = localError ? [localError] : serverErrors;
    const inputId = `${id}-photos`;
    const hint = `${inputId}-hint`;
    const disabled = remaining === 0 || processing;

    return (
        <div className="flex flex-col gap-3">
            <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:gap-3">
                <label
                    className={cx(
                        buttonClass('secondary'),
                        'cursor-pointer self-start has-disabled:cursor-not-allowed has-disabled:scale-100! has-disabled:opacity-60',
                        'has-focus-visible:ring-2 has-focus-visible:ring-brand-600 has-focus-visible:ring-offset-2',
                    )}
                >
                    <Icon name="camera" size="sm" />
                    Pilih {attachmentKindLabels[kind].toLowerCase()}
                    <input
                        ref={input}
                        id={inputId}
                        type="file"
                        accept={acceptedTypes}
                        multiple
                        disabled={disabled}
                        onChange={choose}
                        aria-invalid={messages.length > 0 ? true : undefined}
                        aria-describedby={messages.length > 0 ? `${hint} ${errorId(inputId)}` : hint}
                        className="sr-only"
                    />
                </label>
                <p id={hint} className="text-xs text-gray-600">
                    {remaining === 0
                        ? maxPhotosMessage
                        : existing === 0
                          ? `Belum ada foto. JPG, PNG, atau WebP, maksimal ${maxPerKind} foto, 2 MB per foto dan total 4 MB.`
                          : `JPG, PNG, atau WebP, maksimal 2 MB per foto dan total 4 MB. Sisa kuota: ${remaining} foto.`}
                </p>
            </div>
            {previews.length > 0 && (
                <ul className="grid grid-cols-3 gap-2 sm:grid-cols-5" aria-label="Foto yang akan diunggah">
                    {previews.map((url, index) => (
                        <li key={url} className="min-w-0">
                            <img
                                src={url}
                                alt={`Pratinjau ${files[index]?.name ?? 'foto'}`}
                                className="aspect-square w-full rounded border border-gray-200 object-cover"
                            />
                        </li>
                    ))}
                </ul>
            )}
            {messages.length > 0 && (
                <div id={errorId(inputId)}>
                    <Alert tone="error">
                        {messages.map((message, index) => (
                            <p key={index}>{message}</p>
                        ))}
                    </Alert>
                </div>
            )}
            <Notice message={notice} />
            {/* Only offered once there is something to send, so there is never a greyed-out upload button. */}
            {files.length > 0 && (
                <Button variant="secondary" onClick={upload} loading={processing} className="self-start">
                    {`Unggah ${files.length} foto`}
                </Button>
            )}
        </div>
    );
}
