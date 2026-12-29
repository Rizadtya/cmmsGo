import { useForm } from '@inertiajs/react';
import { type ChangeEvent, type FormEvent, type KeyboardEvent, useEffect, useId, useMemo, useState } from 'react';
import AssetPreview, { assetOptionLabel } from '@/components/assets/AssetPreview';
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
import { flattenLocationTree } from '@/lib/locations';
import { label, priorityLabels, workOrderTypeLabels } from '@/lib/labels';
import { photoRequestTooLargeMessage, photoUploadError } from '@/lib/uploads';
import type { AssetOption, Location, Priority, WorkOrderOptions, WorkOrderType } from '@/types';

const acceptedPhotoTypes = 'image/jpeg,image/png,image/webp';
const maxPhotos = 5;
const maxDescription = 5000;
const maxSuggestions = 8;

// 44 px touch target on phones (Requirement 21.1), the regular 40 px from `sm` up.
const touch = 'min-h-11 sm:min-h-10';

const priorityHints: Record<Priority, string> = {
    low: 'Tidak mengganggu pekerjaan, bisa ditangani kapan saja.',
    medium: 'Mengganggu sebagian pekerjaan.',
    high: 'Pekerjaan terhambat dan perlu segera ditangani.',
    urgent: 'Membahayakan orang atau menghentikan operasional.',
};

interface Props {
    assets: AssetOption[];
    locations: Location[];
    options: WorkOrderOptions;
    canChooseType: boolean;
    selectedAssetId: number | null;
}

/** Joins ids for `aria-describedby`, or leaves the attribute out when there are none. */
function ids(...parts: Array<string | false | undefined>): string | undefined {
    return parts.filter(Boolean).join(' ') || undefined;
}

export default function WorkOrderForm({ assets, locations, options, canChooseType, selectedAssetId }: Props) {
    const initialAsset =
        selectedAssetId === null ? null : (assets.find((asset) => asset.id === selectedAssetId) ?? null);
    const { data, setData, transform, post, processing, errors, progress } = useForm({
        asset_id: (initialAsset?.id ?? '') as number | '',
        location_id: (initialAsset?.location_id ?? '') as number | '',
        title: '',
        description: '',
        priority: (options.priorities.includes('medium') ? 'medium' : (options.priorities[0] ?? '')) as Priority | '',
        type: (options.types.includes('corrective') ? 'corrective' : (options.types[0] ?? '')) as WorkOrderType | '',
        due_date: '',
        photos: [] as File[],
    });
    const fieldErrors = errors as Record<string, string | undefined>;
    const nodes = useMemo(() => flattenLocationTree(locations), [locations]);
    const listId = useId();
    const [query, setQuery] = useState(() => (initialAsset ? assetOptionLabel(initialAsset) : ''));
    const [listOpen, setListOpen] = useState(false);
    const [activeIndex, setActiveIndex] = useState(-1);
    const [uploadError, setUploadError] = useState<string | null>(null);
    const [photoNotice, setPhotoNotice] = useState<string | null>(null);

    const selectedAsset = useMemo(
        () => (data.asset_id === '' ? null : (assets.find((asset) => asset.id === data.asset_id) ?? null)),
        [assets, data.asset_id],
    );
    const selectedLocation = useMemo(
        () =>
            selectedAsset === null
                ? null
                : (nodes.find(({ location }) => location.id === selectedAsset.location_id)?.location ?? null),
        [nodes, selectedAsset],
    );

    const suggestions = useMemo(() => {
        const needle = query.trim().toLowerCase();
        if (selectedAsset || needle === '') {
            return [];
        }
        return assets
            .filter((asset) => assetOptionLabel(asset).toLowerCase().includes(needle))
            .slice(0, maxSuggestions);
    }, [assets, query, selectedAsset]);

    const showList = listOpen && suggestions.length > 0;
    const optionId = (index: number) => `${listId}-option-${index}`;

    const previews = useMemo(() => data.photos.map((file) => URL.createObjectURL(file)), [data.photos]);
    useEffect(() => () => previews.forEach((url) => URL.revokeObjectURL(url)), [previews]);

    // Blank optional values are left out so the server sees them as absent, not as empty strings.
    transform((form) => {
        const payload: Record<string, unknown> = {
            title: form.title,
            description: form.description,
            priority: form.priority,
            location_id: form.location_id,
        };
        if (form.asset_id !== '') {
            payload.asset_id = form.asset_id;
        }
        if (canChooseType) {
            payload.type = form.type;
            if (form.due_date !== '') {
                payload.due_date = form.due_date;
            }
        }
        if (form.photos.length > 0) {
            payload.photos = form.photos;
        }
        return payload as unknown as typeof form;
    });

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const sizeError = photoUploadError(data.photos);
        if (sizeError) {
            setUploadError(sizeError);
            return;
        }
        post('/work-orders', {
            forceFormData: true,
            onBefore: () => setUploadError(null),
            // A body over the platform limit comes back as a plain 413, not a validation error.
            onHttpException: (response) => {
                if (response.status === 413) {
                    setUploadError(photoRequestTooLargeMessage);
                    return false;
                }
            },
        });
    }

    function onQueryChange(value: string) {
        setQuery(value);
        setListOpen(true);
        setActiveIndex(-1);
        if (data.asset_id !== '') {
            setData((current) => ({ ...current, asset_id: '', location_id: '' }));
        }
    }

    function chooseAsset(asset: AssetOption) {
        setQuery(assetOptionLabel(asset));
        setListOpen(false);
        setActiveIndex(-1);
        setData((current) => ({ ...current, asset_id: asset.id, location_id: asset.location_id }));
    }

    function clearAsset() {
        setQuery('');
        setListOpen(false);
        setActiveIndex(-1);
        setData((current) => ({ ...current, asset_id: '', location_id: '' }));
    }

    function onQueryKeyDown(event: KeyboardEvent<HTMLInputElement>) {
        if (event.key === 'ArrowDown' && suggestions.length > 0) {
            event.preventDefault();
            setListOpen(true);
            setActiveIndex((index) => (index + 1) % suggestions.length);
        } else if (event.key === 'ArrowUp' && suggestions.length > 0) {
            event.preventDefault();
            setListOpen(true);
            setActiveIndex((index) => (index <= 0 ? suggestions.length - 1 : index - 1));
        } else if (event.key === 'Enter' && showList && activeIndex >= 0) {
            event.preventDefault();
            chooseAsset(suggestions[activeIndex]);
        } else if (event.key === 'Escape' && showList) {
            // Stop the native search input from also clearing the text.
            event.preventDefault();
            setListOpen(false);
            setActiveIndex(-1);
        }
    }

    function addPhotos(event: ChangeEvent<HTMLInputElement>) {
        const chosen = Array.from(event.target.files ?? []);
        event.target.value = '';
        if (chosen.length === 0) {
            return;
        }
        const room = maxPhotos - data.photos.length;
        const next = [...data.photos, ...chosen.slice(0, room)];
        const sizeError = photoUploadError(next);
        setPhotoNotice(chosen.length > room ? `Maksimal ${maxPhotos} foto. Foto selebihnya diabaikan.` : null);
        setUploadError(sizeError);
        if (room > 0 && !sizeError) {
            setData('photos', next);
        }
    }

    function removePhoto(index: number) {
        setPhotoNotice(null);
        setUploadError(null);
        setData(
            'photos',
            data.photos.filter((_, position) => position !== index),
        );
    }

    const photoErrors = [fieldErrors.photos, ...data.photos.map((_, index) => fieldErrors[`photos.${index}`])].filter(
        (message): message is string => Boolean(message),
    );

    const describedBy = (field: string) => (fieldErrors[field] ? errorId(field) : undefined);
    const invalid = (field: string) => (fieldErrors[field] ? true : undefined);
    const locationLocked = selectedAsset !== null;
    const photosFull = data.photos.length >= maxPhotos;
    const assetHint = 'Opsional. Ketik kode atau nama aset, lalu pilih dari daftar.';

    return (
        <form onSubmit={submit} noValidate encType="multipart/form-data" className="flex max-w-3xl flex-col gap-6">
            <Card title="Masalah" description="Jelaskan apa yang rusak dan bagaimana kondisinya sekarang.">
                <div className="flex flex-col gap-5">
                    <FormField id="title" label="Judul" error={fieldErrors.title} required>
                        <Input
                            id="title"
                            name="title"
                            maxLength={150}
                            placeholder="Contoh: AC ruang rapat tidak dingin"
                            value={data.title}
                            onChange={(event) => setData('title', event.target.value)}
                            aria-invalid={invalid('title')}
                            aria-describedby={describedBy('title')}
                            aria-required="true"
                            className={touch}
                        />
                    </FormField>

                    <FormField id="description" label="Deskripsi" error={fieldErrors.description} required>
                        <Textarea
                            id="description"
                            name="description"
                            rows={5}
                            maxLength={maxDescription}
                            value={data.description}
                            onChange={(event) => setData('description', event.target.value)}
                            aria-invalid={invalid('description')}
                            aria-describedby={ids(describedBy('description'), 'description-count')}
                            aria-required="true"
                        />
                        <p id="description-count" className="text-right text-xs text-gray-600 tabular-nums">
                            {data.description.length}/{maxDescription} karakter
                        </p>
                    </FormField>
                </div>
            </Card>

            <Card title="Aset dan lokasi" description="Pilih aset bila ada; lokasi akan mengikuti aset tersebut.">
                <div className="flex flex-col gap-5">
                    <FormField id="asset_search" label="Aset" error={fieldErrors.asset_id} hint={assetHint}>
                        <div className="relative flex flex-col gap-2">
                            <div className="relative">
                                <Icon
                                    name="search"
                                    size="sm"
                                    className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-gray-500"
                                />
                                <Input
                                    id="asset_search"
                                    type="search"
                                    role="combobox"
                                    aria-expanded={showList}
                                    aria-controls={listId}
                                    aria-autocomplete="list"
                                    aria-activedescendant={
                                        showList && activeIndex >= 0 ? optionId(activeIndex) : undefined
                                    }
                                    autoComplete="off"
                                    value={query}
                                    onChange={(event) => onQueryChange(event.target.value)}
                                    onKeyDown={onQueryKeyDown}
                                    onBlur={() => setListOpen(false)}
                                    onFocus={() => setListOpen(true)}
                                    aria-invalid={invalid('asset_id')}
                                    aria-describedby={
                                        fieldErrors.asset_id ? errorId('asset_search') : hintId('asset_search')
                                    }
                                    className={cx(touch, 'pl-9')}
                                />
                            </div>
                            <ul
                                id={listId}
                                role="listbox"
                                aria-label="Hasil pencarian aset"
                                hidden={!showList}
                                className="max-h-64 overflow-y-auto rounded-md border border-gray-200 bg-white py-1 shadow-sm"
                            >
                                {suggestions.map((asset, index) => (
                                    <li
                                        key={asset.id}
                                        id={optionId(index)}
                                        role="option"
                                        aria-selected={index === activeIndex}
                                        // Keeps focus in the input so the blur handler does not close the list first.
                                        onMouseDown={(event) => event.preventDefault()}
                                        onMouseEnter={() => setActiveIndex(index)}
                                        onClick={() => chooseAsset(asset)}
                                        className={cx(
                                            'flex min-h-11 cursor-pointer items-center px-3 py-2 text-sm break-words text-gray-900',
                                            index === activeIndex && 'bg-gray-100',
                                        )}
                                    >
                                        <span className="min-w-0">
                                            <span className="font-mono text-xs text-gray-600">{asset.asset_code}</span>{' '}
                                            {asset.name}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                            <p role="status" className="text-sm text-gray-600 empty:hidden">
                                {query.trim() !== '' && !selectedAsset && suggestions.length === 0
                                    ? 'Aset tidak ditemukan.'
                                    : ''}
                            </p>
                            {selectedAsset && (
                                <div className="flex flex-col gap-2">
                                    <AssetPreview asset={selectedAsset} location={selectedLocation} />
                                    <Button
                                        variant="secondary"
                                        onClick={clearAsset}
                                        leadingIcon={<Icon name="x" size="sm" />}
                                        className="self-start"
                                    >
                                        Hapus pilihan
                                    </Button>
                                </div>
                            )}
                        </div>
                    </FormField>

                    <FormField
                        id="location_id"
                        label="Lokasi"
                        error={fieldErrors.location_id}
                        hint={locationLocked ? 'Lokasi mengikuti aset yang dipilih.' : undefined}
                        required={!locationLocked}
                    >
                        <Select
                            id="location_id"
                            name="location_id"
                            value={data.location_id === '' ? '' : String(data.location_id)}
                            disabled={locationLocked}
                            onChange={(event) =>
                                setData('location_id', event.target.value === '' ? '' : Number(event.target.value))
                            }
                            aria-invalid={invalid('location_id')}
                            aria-describedby={
                                fieldErrors.location_id
                                    ? errorId('location_id')
                                    : locationLocked
                                      ? hintId('location_id')
                                      : undefined
                            }
                            aria-required={locationLocked ? undefined : 'true'}
                            className={touch}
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
                </div>
            </Card>

            <Card title="Prioritas" description="Seberapa besar dampak masalah ini terhadap pekerjaan?">
                <fieldset aria-describedby={describedBy('priority')}>
                    <legend className="sr-only">Prioritas (wajib)</legend>
                    <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                        {options.priorities.map((priority) => {
                            const descriptionId = `priority-${priority}-description`;
                            return (
                                <label
                                    key={priority}
                                    className={cx(
                                        'flex min-h-11 cursor-pointer items-start gap-3 rounded-lg border bg-surface p-3 text-ink transition-colors hover:bg-subtle',
                                        'has-checked:border-brand-700 has-checked:bg-selected has-checked:ring-1 has-checked:ring-brand-700',
                                        'has-focus-visible:ring-2 has-focus-visible:ring-focus has-focus-visible:ring-offset-2 has-focus-visible:ring-offset-surface',
                                        fieldErrors.priority ? 'border-status-danger' : 'border-border',
                                    )}
                                >
                                    <input
                                        type="radio"
                                        name="priority"
                                        value={priority}
                                        checked={data.priority === priority}
                                        onChange={() => setData('priority', priority)}
                                        aria-describedby={descriptionId}
                                        className="mt-0.5 size-4 shrink-0 accent-brand-700 focus-visible:outline-none"
                                    />
                                    <span className="min-w-0">
                                        <span className="block text-sm font-medium text-ink">
                                            {label(priorityLabels, priority)}
                                        </span>
                                        <span id={descriptionId} className="mt-0.5 block text-sm text-muted">
                                            {priorityHints[priority]}
                                        </span>
                                    </span>
                                </label>
                            );
                        })}
                    </div>
                    {fieldErrors.priority && (
                        <p id={errorId('priority')} className="mt-2 text-sm text-red-600">
                            {fieldErrors.priority}
                        </p>
                    )}
                </fieldset>
            </Card>

            {canChooseType && (
                <Card title="Perencanaan" description="Tentukan jenis pekerjaan dan tenggat bila sudah diketahui.">
                    <div className="grid grid-cols-1 gap-5 sm:grid-cols-2">
                        <FormField id="type" label="Tipe" error={fieldErrors.type} required>
                            <Select
                                id="type"
                                name="type"
                                value={data.type}
                                onChange={(event) => setData('type', event.target.value as WorkOrderType | '')}
                                aria-invalid={invalid('type')}
                                aria-describedby={describedBy('type')}
                                aria-required="true"
                                className={touch}
                            >
                                {options.types.map((type) => (
                                    <option key={type} value={type}>
                                        {label(workOrderTypeLabels, type)}
                                    </option>
                                ))}
                            </Select>
                        </FormField>
                        <FormField
                            id="due_date"
                            label="Tenggat"
                            error={fieldErrors.due_date}
                            hint="Opsional. Kosongkan bila belum ada tenggat."
                        >
                            <Input
                                id="due_date"
                                name="due_date"
                                type="date"
                                value={data.due_date}
                                onChange={(event) => setData('due_date', event.target.value)}
                                aria-invalid={invalid('due_date')}
                                aria-describedby={fieldErrors.due_date ? errorId('due_date') : hintId('due_date')}
                                className={touch}
                            />
                        </FormField>
                    </div>
                </Card>
            )}

            <Card title="Foto" description="Opsional. Foto membantu teknisi memahami masalah sebelum datang.">
                <div className="flex flex-col gap-4">
                    <div className="flex flex-col items-center gap-3 rounded-lg border border-dashed border-gray-300 bg-gray-50 px-4 py-6 text-center">
                        <label
                            className={cx(
                                buttonClass('secondary'),
                                'cursor-pointer has-disabled:cursor-not-allowed has-disabled:scale-100! has-disabled:opacity-60',
                                'has-focus-visible:ring-2 has-focus-visible:ring-brand-600 has-focus-visible:ring-offset-2',
                            )}
                        >
                            <Icon name="camera" size="sm" />
                            {data.photos.length === 0 ? 'Pilih foto masalah' : 'Tambah foto masalah'}
                            <input
                                id="photos"
                                type="file"
                                accept={acceptedPhotoTypes}
                                multiple
                                disabled={photosFull}
                                onChange={addPhotos}
                                aria-invalid={photoErrors.length > 0 ? true : undefined}
                                aria-describedby={ids('photos-hint', photoErrors.length > 0 && 'photos-errors')}
                                className="sr-only"
                            />
                        </label>
                        <p id="photos-hint" className="text-sm text-gray-600">
                            JPG, PNG, atau WebP, maksimal {maxPhotos} foto, masing-masing 2 MB dan total 4 MB.{' '}
                            <span className="font-medium text-gray-900 tabular-nums">
                                {data.photos.length}/{maxPhotos} dipilih
                            </span>
                        </p>
                    </div>

                    {photoNotice && <Alert tone="warning">{photoNotice}</Alert>}
                    {photoErrors.length > 0 && (
                        <div id="photos-errors">
                            <Alert tone="error">
                                <ul className="flex flex-col gap-0.5">
                                    {photoErrors.map((message, index) => (
                                        <li key={index}>{message}</li>
                                    ))}
                                </ul>
                            </Alert>
                        </div>
                    )}

                    {data.photos.length > 0 && (
                        <ul
                            className="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-5"
                            aria-label="Foto yang dipilih"
                        >
                            {data.photos.map((file, index) => (
                                <li
                                    key={`${file.name}-${file.lastModified}-${index}`}
                                    className="flex min-w-0 flex-col gap-1"
                                >
                                    <div className="relative">
                                        <img
                                            src={previews[index]}
                                            alt={`Pratinjau foto ${index + 1}: ${file.name}`}
                                            className={cx(
                                                'aspect-square w-full rounded-md border object-cover',
                                                fieldErrors[`photos.${index}`] ? 'border-red-600' : 'border-gray-200',
                                            )}
                                        />
                                        <button
                                            type="button"
                                            onClick={() => removePhoto(index)}
                                            aria-label={`Hapus foto ${index + 1}: ${file.name}`}
                                            className="absolute top-1 right-1 flex size-11 items-center justify-center rounded-full bg-gray-900/80 text-white hover:bg-gray-900 focus-visible:ring-2 focus-visible:ring-white focus-visible:ring-offset-2 focus-visible:ring-offset-gray-900 focus-visible:outline-none sm:size-8"
                                        >
                                            <Icon name="x" size="sm" />
                                        </button>
                                    </div>
                                    <p className="truncate text-xs text-gray-600" title={file.name}>
                                        {file.name}
                                    </p>
                                    <p className="text-xs text-gray-600">{formatFileSize(file.size)}</p>
                                </li>
                            ))}
                        </ul>
                    )}
                </div>
            </Card>

            {uploadError && <Alert tone="error">{uploadError}</Alert>}

            {progress && (
                <progress
                    value={progress.percentage}
                    max={100}
                    aria-label="Progres unggahan"
                    className="h-2 w-full accent-brand-700"
                >
                    {progress.percentage}%
                </progress>
            )}

            <div className="sticky bottom-0 z-10 flex flex-col-reverse gap-2 rounded-lg border border-gray-200 bg-white p-3 shadow-sm md:static md:flex-row md:justify-end md:border-0 md:bg-transparent md:p-0 md:shadow-none">
                <LinkButton href="/work-orders" variant="secondary">
                    Batal
                </LinkButton>
                <Button type="submit" loading={processing}>
                    Kirim laporan
                </Button>
            </div>
        </form>
    );
}
