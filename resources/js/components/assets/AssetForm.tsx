import type { HttpExceptionResponse } from '@inertiajs/core';
import { router, useForm } from '@inertiajs/react';
import { type FormEvent, useEffect, useMemo, useRef, useState } from 'react';
import ConfirmDialog from '@/components/ConfirmDialog';
import FormField, { errorId, hintId } from '@/components/FormField';
import Alert from '@/components/ui/Alert';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import { buttonClass, cx } from '@/components/ui/classes';
import Icon from '@/components/ui/Icon';
import Input from '@/components/ui/Input';
import LinkButton from '@/components/ui/LinkButton';
import Select from '@/components/ui/Select';
import Textarea from '@/components/ui/Textarea';
import { formatFileSize } from '@/lib/format';
import { assetCategoryLabels, assetStatusLabels, criticalityLabels, label } from '@/lib/labels';
import { flattenLocationTree } from '@/lib/locations';
import { photoRequestTooLargeMessage, photoUploadError } from '@/lib/uploads';
import type { Asset, AssetCategory, AssetStatus, Criticality, Location, Options } from '@/types';

const acceptedPhotoTypes = 'image/jpeg,image/png,image/webp';

interface Props {
    /** Null on the create page. */
    asset: Asset | null;
    hasPhoto: boolean;
    locations: Location[];
    options: Options;
}

const optionalFields = ['brand', 'model', 'serial_number', 'purchase_date', 'warranty_until', 'notes'] as const;

const hints = {
    asset_code: 'Huruf, angka, tanda hubung, atau garis bawah; disimpan dalam huruf besar.',
    location_id: 'Pilih lokasi paling spesifik (area atau lantai) tempat aset berada.',
    status: 'Kondisi aset saat ini.',
    criticality: 'Seberapa besar dampaknya bila aset ini rusak.',
    serial_number: 'Sesuai label pabrikan, bila ada.',
    notes: 'Informasi lain yang membantu teknisi, maksimal 2.000 karakter.',
    photo: 'Format JPG, PNG, atau WebP, maksimal 2 MB.',
} as const;

// Sticks to the bottom of the viewport below `md` so Simpan stays reachable on long forms.
const formFooterClass =
    'sticky bottom-0 z-10 flex flex-col-reverse gap-2 rounded-lg border border-gray-200 bg-white p-3 shadow-sm sm:flex-row sm:justify-end md:static md:border-0 md:bg-transparent md:p-0 md:shadow-none';

const photoPreviewClass = 'aspect-4/3 w-full max-w-xs rounded-md border border-gray-200 bg-gray-50 object-contain';

// The visually hidden file input stays focusable; this mirrors its focus ring onto the visible label.
const fileButtonClass = cx(
    buttonClass('secondary'),
    'cursor-pointer peer-focus-visible:ring-2 peer-focus-visible:ring-brand-600 peer-focus-visible:ring-offset-2',
);

export default function AssetForm({ asset, hasPhoto, locations, options }: Props) {
    const editing = asset !== null;
    const { data, setData, transform, post, put, processing, errors, progress } = useForm({
        asset_code: asset?.asset_code ?? '',
        name: asset?.name ?? '',
        category: (asset?.category ?? '') as AssetCategory | '',
        location_id: (asset?.location_id ?? '') as number | '',
        status: (asset?.status ?? 'operational') as AssetStatus | '',
        criticality: (asset?.criticality ?? 'medium') as Criticality | '',
        brand: asset?.brand ?? '',
        model: asset?.model ?? '',
        serial_number: asset?.serial_number ?? '',
        purchase_date: asset?.purchase_date ?? '',
        warranty_until: asset?.warranty_until ?? '',
        notes: asset?.notes ?? '',
        photo: null as File | null,
    });
    const nodes = useMemo(() => flattenLocationTree(locations), [locations]);
    const fileInput = useRef<HTMLInputElement>(null);
    const [preview, setPreview] = useState<string | null>(null);
    const [photoError, setPhotoError] = useState<string | null>(null);
    const [storedPhotoMissing, setStoredPhotoMissing] = useState(false);
    const [confirmingPhoto, setConfirmingPhoto] = useState(false);
    const [removingPhoto, setRemovingPhoto] = useState(false);

    useEffect(() => {
        if (!data.photo) {
            setPreview(null);
            return;
        }
        const url = URL.createObjectURL(data.photo);
        setPreview(url);
        return () => URL.revokeObjectURL(url);
    }, [data.photo]);

    // Blank optional fields go out as null, and an unchosen photo is left out so the server keeps the stored one.
    transform((form) => {
        const { photo, ...fields } = form;
        const payload: Record<string, unknown> = { ...fields };
        for (const field of optionalFields) {
            payload[field] = form[field].trim() === '' ? null : form[field];
        }
        if (photo) {
            payload.photo = photo;
        }
        return payload as typeof form;
    });

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (photoError) {
            return;
        }
        const request = {
            forceFormData: true,
            onHttpException: (response: HttpExceptionResponse) => {
                if (response.status === 413) {
                    setPhotoError(photoRequestTooLargeMessage);
                    return false;
                }
            },
        };
        // Inertia sends a real PUT with a multipart body; the server reads it without `_method` spoofing.
        if (editing) {
            put(`/assets/${asset.id}`, request);
        } else {
            post('/assets', request);
        }
    }

    function clearChosenPhoto() {
        setData('photo', null);
        setPhotoError(null);
        if (fileInput.current) {
            fileInput.current.value = '';
        }
    }

    function removeStoredPhoto() {
        if (!asset) {
            return;
        }
        router.delete(`/assets/${asset.id}/photo`, {
            preserveScroll: true,
            preserveState: true,
            onStart: () => setRemovingPhoto(true),
            onFinish: () => {
                setRemovingPhoto(false);
                setConfirmingPhoto(false);
            },
        });
    }

    type Field = keyof typeof errors;
    const describedBy = (field: Field) => (errors[field] ? errorId(field) : field in hints ? hintId(field) : undefined);
    const invalid = (field: Field) => (errors[field] ? true : undefined);
    const hint = (field: Field): string | undefined => (hints as Partial<Record<Field, string>>)[field];
    const hasErrors = Object.keys(errors).length > 0;

    function textInput(field: 'brand' | 'model' | 'serial_number', text: string, maxLength: number) {
        return (
            <FormField id={field} label={text} error={errors[field]} hint={hint(field)}>
                <Input
                    id={field}
                    name={field}
                    maxLength={maxLength}
                    value={data[field]}
                    onChange={(event) => setData(field, event.target.value)}
                    aria-invalid={invalid(field)}
                    aria-describedby={describedBy(field)}
                    className={field === 'serial_number' ? 'font-mono' : undefined}
                />
            </FormField>
        );
    }

    function dateInput(field: 'purchase_date' | 'warranty_until', text: string) {
        return (
            <FormField id={field} label={text} error={errors[field]}>
                <Input
                    id={field}
                    name={field}
                    type="date"
                    value={data[field]}
                    onChange={(event) => setData(field, event.target.value)}
                    aria-invalid={invalid(field)}
                    aria-describedby={describedBy(field)}
                />
            </FormField>
        );
    }

    return (
        <form onSubmit={submit} noValidate encType="multipart/form-data" className="flex max-w-3xl flex-col gap-6">
            {hasErrors && (
                <Alert tone="error" title="Data aset belum dapat disimpan.">
                    Periksa kembali kolom yang ditandai di bawah.
                </Alert>
            )}

            <Card title="Informasi utama" description="Identitas aset dan kondisinya saat ini.">
                <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                    <FormField
                        id="asset_code"
                        label="Kode aset"
                        error={errors.asset_code}
                        hint={hints.asset_code}
                        required
                    >
                        <Input
                            id="asset_code"
                            name="asset_code"
                            autoComplete="off"
                            maxLength={50}
                            required
                            value={data.asset_code}
                            onChange={(event) => setData('asset_code', event.target.value)}
                            aria-invalid={invalid('asset_code')}
                            aria-describedby={describedBy('asset_code')}
                            className="font-mono"
                        />
                    </FormField>
                    <FormField id="name" label="Nama" error={errors.name} required>
                        <Input
                            id="name"
                            name="name"
                            maxLength={150}
                            required
                            value={data.name}
                            onChange={(event) => setData('name', event.target.value)}
                            aria-invalid={invalid('name')}
                            aria-describedby={describedBy('name')}
                        />
                    </FormField>
                    <FormField id="category" label="Kategori" error={errors.category} required>
                        <Select
                            id="category"
                            name="category"
                            required
                            value={data.category}
                            onChange={(event) => setData('category', event.target.value as AssetCategory | '')}
                            aria-invalid={invalid('category')}
                            aria-describedby={describedBy('category')}
                        >
                            <option value="" disabled>
                                Pilih kategori
                            </option>
                            {options.categories.map((category) => (
                                <option key={category} value={category}>
                                    {label(assetCategoryLabels, category)}
                                </option>
                            ))}
                        </Select>
                    </FormField>
                    <FormField id="status" label="Status" error={errors.status} hint={hints.status} required>
                        <Select
                            id="status"
                            name="status"
                            required
                            value={data.status}
                            onChange={(event) => setData('status', event.target.value as AssetStatus | '')}
                            aria-invalid={invalid('status')}
                            aria-describedby={describedBy('status')}
                        >
                            {options.statuses.map((status) => (
                                <option key={status} value={status}>
                                    {label(assetStatusLabels, status)}
                                </option>
                            ))}
                        </Select>
                    </FormField>
                    <FormField
                        id="criticality"
                        label="Kritikalitas"
                        error={errors.criticality}
                        hint={hints.criticality}
                        required
                    >
                        <Select
                            id="criticality"
                            name="criticality"
                            required
                            value={data.criticality}
                            onChange={(event) => setData('criticality', event.target.value as Criticality | '')}
                            aria-invalid={invalid('criticality')}
                            aria-describedby={describedBy('criticality')}
                        >
                            {options.criticalities.map((criticality) => (
                                <option key={criticality} value={criticality}>
                                    {label(criticalityLabels, criticality)}
                                </option>
                            ))}
                        </Select>
                    </FormField>
                </div>
            </Card>

            <Card title="Lokasi">
                <FormField id="location_id" label="Lokasi" error={errors.location_id} hint={hints.location_id} required>
                    <Select
                        id="location_id"
                        name="location_id"
                        required
                        value={data.location_id === '' ? '' : String(data.location_id)}
                        onChange={(event) =>
                            setData('location_id', event.target.value === '' ? '' : Number(event.target.value))
                        }
                        aria-invalid={invalid('location_id')}
                        aria-describedby={describedBy('location_id')}
                    >
                        <option value="" disabled>
                            Pilih lokasi
                        </option>
                        {nodes.map(({ location, depth }) => (
                            <option key={location.id} value={location.id}>
                                {'\u00A0\u00A0'.repeat(depth)}
                                {location.code} — {location.name}
                            </option>
                        ))}
                    </Select>
                </FormField>
            </Card>

            <Card title="Detail tambahan" description="Opsional. Membantu identifikasi dan pelacakan garansi.">
                <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                    {textInput('brand', 'Merek', 100)}
                    {textInput('model', 'Model', 100)}
                    <div className="md:col-span-2">{textInput('serial_number', 'Nomor seri', 100)}</div>
                    {dateInput('purchase_date', 'Tanggal pembelian')}
                    {dateInput('warranty_until', 'Garansi sampai')}
                    <div className="md:col-span-2">
                        <FormField id="notes" label="Catatan" error={errors.notes} hint={hints.notes}>
                            <Textarea
                                id="notes"
                                name="notes"
                                rows={4}
                                maxLength={2000}
                                value={data.notes}
                                onChange={(event) => setData('notes', event.target.value)}
                                aria-invalid={invalid('notes')}
                                aria-describedby={describedBy('notes')}
                            />
                        </FormField>
                    </div>
                </div>
            </Card>

            <Card title="Foto" description="Foto membantu teknisi mengenali aset di lapangan.">
                <div className="flex flex-col gap-4">
                    {editing && hasPhoto && (
                        <div className="flex flex-col gap-3 sm:flex-row sm:items-start">
                            {storedPhotoMissing ? (
                                <div
                                    className={`${photoPreviewClass} flex items-center justify-center px-4 text-center text-sm text-gray-600`}
                                >
                                    Foto tersimpan tidak tersedia. Unggah foto baru untuk menggantinya.
                                </div>
                            ) : (
                                <img
                                    src={`/assets/${asset.id}/photo`}
                                    alt={`Foto aset ${asset.name} saat ini`}
                                    onError={() => setStoredPhotoMissing(true)}
                                    className={photoPreviewClass}
                                />
                            )}
                            <div className="flex flex-col gap-2 text-sm text-gray-600">
                                <p>Foto saat ini. Pilih berkas baru untuk menggantinya.</p>
                                <Button
                                    variant="danger"
                                    size="sm"
                                    disabled={removingPhoto}
                                    onClick={() => setConfirmingPhoto(true)}
                                    leadingIcon={<Icon name="trash" size="sm" />}
                                    className="self-start"
                                >
                                    Hapus foto
                                </Button>
                            </div>
                        </div>
                    )}
                    <FormField
                        id="photo"
                        label={editing && hasPhoto ? 'Ganti foto' : 'Unggah foto'}
                        error={photoError ?? errors.photo}
                        hint={hints.photo}
                    >
                        <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:gap-3">
                            <input
                                ref={fileInput}
                                id="photo"
                                name="photo"
                                type="file"
                                accept={acceptedPhotoTypes}
                                onChange={(event) => {
                                    const photo = event.target.files?.[0] ?? null;
                                    const sizeError = photo ? photoUploadError([photo]) : null;
                                    setPhotoError(sizeError);
                                    setData('photo', sizeError ? null : photo);
                                    if (sizeError) {
                                        event.target.value = '';
                                    }
                                }}
                                aria-invalid={photoError || errors.photo ? true : undefined}
                                aria-describedby={photoError || errors.photo ? errorId('photo') : hintId('photo')}
                                className="peer sr-only"
                            />
                            <label htmlFor="photo" className={cx(fileButtonClass, 'self-start')}>
                                <Icon name="camera" size="sm" />
                                Pilih berkas
                            </label>
                            <span className="min-w-0 truncate text-sm text-gray-600" aria-live="polite">
                                {data.photo
                                    ? `${data.photo.name} (${formatFileSize(data.photo.size)})`
                                    : 'Belum ada berkas dipilih'}
                            </span>
                        </div>
                    </FormField>
                    {preview && (
                        <div className="flex flex-col gap-2 sm:flex-row sm:items-start">
                            <img src={preview} alt="Pratinjau foto baru" className={photoPreviewClass} />
                            <Button
                                variant="secondary"
                                size="sm"
                                onClick={clearChosenPhoto}
                                leadingIcon={<Icon name="x" size="sm" />}
                                className="self-start"
                            >
                                Batalkan pilihan
                            </Button>
                        </div>
                    )}
                    {progress && (
                        <progress
                            value={progress.percentage}
                            max={100}
                            aria-label="Progres unggahan foto"
                            className="w-full accent-brand-700"
                        >
                            {progress.percentage}%
                        </progress>
                    )}
                </div>
            </Card>

            <div className={formFooterClass}>
                <LinkButton href={editing ? `/assets/${asset.id}` : '/assets'} variant="secondary">
                    Batal
                </LinkButton>
                <Button type="submit" loading={processing} leadingIcon={<Icon name="check" size="sm" />}>
                    Simpan
                </Button>
            </div>

            {editing && (
                <ConfirmDialog
                    open={confirmingPhoto}
                    title="Hapus foto aset?"
                    message={
                        <>
                            Foto aset <strong>{asset.name}</strong> akan dihapus permanen dan tidak dapat dikembalikan.
                        </>
                    }
                    confirmLabel="Hapus foto"
                    processing={removingPhoto}
                    onConfirm={removeStoredPhoto}
                    onCancel={() => setConfirmingPhoto(false)}
                />
            )}
        </form>
    );
}
