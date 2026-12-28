import { useForm } from '@inertiajs/react';
import { type FormEvent, useId, useMemo, useState } from 'react';
import AssetPreview, { assetOptionLabel } from '@/components/assets/AssetPreview';
import FormField, { errorId, hintId } from '@/components/FormField';
import Alert from '@/components/ui/Alert';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import { cx, focusRing } from '@/components/ui/classes';
import Icon from '@/components/ui/Icon';
import Input from '@/components/ui/Input';
import LinkButton from '@/components/ui/LinkButton';
import Select from '@/components/ui/Select';
import Textarea from '@/components/ui/Textarea';
import { frequencyLabels, label, priorityLabels } from '@/lib/labels';
import { flattenLocationTree } from '@/lib/locations';
import type { AssetOption, Frequency, Priority, ScheduleFormProps } from '@/types';

const maxTitle = 140;
const maxChecklist = 2000;
const maxSuggestions = 8;

// 44 px touch target on small screens, matching the md button size.
const touch = 'min-h-11 sm:min-h-10';

const hints = {
    title: 'Contoh: Servis bulanan genset gedung A.',
    asset_search: 'Opsional. Ketik kode atau nama aset untuk mencari.',
    location_free: 'Wajib bila tidak memilih aset.',
    location_locked: 'Lokasi mengikuti aset yang dipilih.',
    interval_days: 'Antara 1 dan 365 hari.',
    start_date: 'Jatuh tempo pertama dihitung otomatis dari tanggal ini.',
    assignee_id:
        'Opsional. Work order dari jadwal ini ditugaskan ke teknisi ini selama akunnya aktif; jika tidak, work order dibuat tanpa teknisi.',
    checklist: 'Satu butir per baris.',
};

export default function ScheduleForm({ schedule, assets, locations, technicians, options }: ScheduleFormProps) {
    const editing = schedule !== null;
    const { data, setData, transform, post, put, processing, errors } = useForm({
        title: schedule?.title ?? '',
        checklist: schedule?.checklist ?? '',
        asset_id: (schedule?.asset_id ?? '') as number | '',
        location_id: (schedule?.location_id ?? '') as number | '',
        assignee_id: (schedule?.assignee_id ?? '') as number | '',
        priority: (schedule?.priority ??
            (options.priorities.includes('medium') ? 'medium' : (options.priorities[0] ?? ''))) as Priority | '',
        frequency: (schedule?.frequency ?? options.frequencies[0] ?? '') as Frequency | '',
        interval_days: schedule?.interval_days != null ? String(schedule.interval_days) : '',
        start_date: schedule?.start_date ?? '',
    });
    const fieldErrors = errors as Record<string, string | undefined>;
    const nodes = useMemo(() => flattenLocationTree(locations), [locations]);
    const listId = useId();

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
    const [query, setQuery] = useState(() => (selectedAsset ? assetOptionLabel(selectedAsset) : ''));

    const suggestions = useMemo(() => {
        const needle = query.trim().toLowerCase();
        if (selectedAsset || needle === '') {
            return [];
        }
        return assets
            .filter((asset) => assetOptionLabel(asset).toLowerCase().includes(needle))
            .slice(0, maxSuggestions);
    }, [assets, query, selectedAsset]);

    const isCustom = data.frequency === 'custom';

    // Blank optional values are left out so the server sees them as absent, not as empty strings.
    transform((form) => {
        const payload: Record<string, unknown> = {
            title: form.title,
            checklist: form.checklist,
            location_id: form.location_id,
            priority: form.priority,
            frequency: form.frequency,
            start_date: form.start_date,
        };
        if (form.asset_id !== '') {
            payload.asset_id = form.asset_id;
        }
        if (form.assignee_id !== '') {
            payload.assignee_id = form.assignee_id;
        }
        if (form.frequency === 'custom' && form.interval_days.trim() !== '') {
            payload.interval_days = Number(form.interval_days);
        }
        return payload as unknown as typeof form;
    });

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (schedule) {
            put(`/maintenance-schedules/${schedule.id}`);
        } else {
            post('/maintenance-schedules');
        }
    }

    function onQueryChange(value: string) {
        setQuery(value);
        if (data.asset_id !== '') {
            setData((current) => ({ ...current, asset_id: '', location_id: '' }));
        }
    }

    function chooseAsset(asset: AssetOption) {
        setQuery(assetOptionLabel(asset));
        setData((current) => ({ ...current, asset_id: asset.id, location_id: asset.location_id }));
    }

    function clearAsset() {
        setQuery('');
        setData((current) => ({ ...current, asset_id: '', location_id: '' }));
    }

    /** Points at the message FormField renders under the control: the error, else the hint. */
    const describedBy = (id: string, error: string | undefined, hasHint: boolean, ...extra: string[]) =>
        [error ? errorId(id) : hasHint ? hintId(id) : undefined, ...extra].filter(Boolean).join(' ') || undefined;
    const invalid = (field: string) => (fieldErrors[field] ? true : undefined);
    const locationLocked = selectedAsset !== null;
    const locationHint = locationLocked ? hints.location_locked : hints.location_free;
    const cancelHref = schedule ? `/maintenance-schedules/${schedule.id}` : '/maintenance-schedules';

    return (
        <form onSubmit={submit} noValidate className="flex max-w-3xl flex-col gap-6">
            {editing && (
                <Alert tone="info">
                    Mengubah frekuensi, interval, atau tanggal mulai menghitung ulang jatuh tempo berikutnya.
                </Alert>
            )}

            <Card title="Informasi jadwal" description="Nama jadwal dan prioritas work order yang dibuatnya.">
                <div className="grid grid-cols-1 gap-5 sm:grid-cols-3">
                    <div className="sm:col-span-2">
                        <FormField id="title" label="Judul" error={fieldErrors.title} hint={hints.title} required>
                            <Input
                                id="title"
                                name="title"
                                maxLength={maxTitle}
                                value={data.title}
                                onChange={(event) => setData('title', event.target.value)}
                                aria-required="true"
                                aria-invalid={invalid('title')}
                                aria-describedby={describedBy('title', fieldErrors.title, true)}
                                className={touch}
                            />
                        </FormField>
                    </div>
                    <FormField id="priority" label="Prioritas" error={fieldErrors.priority} required>
                        <Select
                            id="priority"
                            name="priority"
                            value={data.priority}
                            onChange={(event) => setData('priority', event.target.value as Priority | '')}
                            aria-required="true"
                            aria-invalid={invalid('priority')}
                            aria-describedby={describedBy('priority', fieldErrors.priority, false)}
                            className={touch}
                        >
                            {options.priorities.map((priority) => (
                                <option key={priority} value={priority}>
                                    {label(priorityLabels, priority)}
                                </option>
                            ))}
                        </Select>
                    </FormField>
                </div>
            </Card>

            <Card title="Aset dan lokasi" description="Pilih aset, atau lokasi saja untuk perawatan area.">
                <div className="flex flex-col gap-5">
                    <FormField id="asset_search" label="Aset" error={fieldErrors.asset_id} hint={hints.asset_search}>
                        <div className="flex flex-col gap-2">
                            <div className="relative">
                                <Icon
                                    name="search"
                                    size="sm"
                                    className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-gray-400"
                                />
                                <Input
                                    id="asset_search"
                                    type="search"
                                    role="combobox"
                                    aria-expanded={suggestions.length > 0}
                                    aria-controls={listId}
                                    aria-autocomplete="list"
                                    autoComplete="off"
                                    placeholder="Kode atau nama aset"
                                    value={query}
                                    onChange={(event) => onQueryChange(event.target.value)}
                                    aria-invalid={invalid('asset_id')}
                                    aria-describedby={describedBy('asset_search', fieldErrors.asset_id, true)}
                                    className={cx(touch, 'pl-9')}
                                />
                            </div>
                            {suggestions.length > 0 && (
                                <ul
                                    id={listId}
                                    role="listbox"
                                    aria-label="Hasil pencarian aset"
                                    className="max-h-60 overflow-y-auto rounded-md border border-gray-200 bg-white shadow-sm"
                                >
                                    {suggestions.map((asset) => (
                                        <li key={asset.id} role="option" aria-selected={false}>
                                            <button
                                                type="button"
                                                onClick={() => chooseAsset(asset)}
                                                className={cx(
                                                    'block min-h-11 w-full px-3 py-2 text-left text-sm break-words text-gray-900 hover:bg-gray-50',
                                                    focusRing,
                                                    'focus-visible:ring-inset focus-visible:ring-offset-0',
                                                )}
                                            >
                                                {assetOptionLabel(asset)}
                                            </button>
                                        </li>
                                    ))}
                                </ul>
                            )}
                            {query.trim() !== '' && !selectedAsset && suggestions.length === 0 && (
                                <p className="text-sm text-gray-600" aria-live="polite">
                                    Aset tidak ditemukan.
                                </p>
                            )}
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
                        hint={locationHint}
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
                            aria-required={!locationLocked || undefined}
                            aria-invalid={invalid('location_id')}
                            aria-describedby={describedBy('location_id', fieldErrors.location_id, true)}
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

            <Card title="Frekuensi" description="Seberapa sering work order perawatan dibuat.">
                <div className="grid grid-cols-1 gap-5 sm:grid-cols-2">
                    <FormField id="frequency" label="Frekuensi" error={fieldErrors.frequency} required>
                        <Select
                            id="frequency"
                            name="frequency"
                            value={data.frequency}
                            onChange={(event) => {
                                const frequency = event.target.value as Frequency | '';
                                setData((current) => ({
                                    ...current,
                                    frequency,
                                    interval_days: frequency === 'custom' ? current.interval_days : '',
                                }));
                            }}
                            aria-required="true"
                            aria-invalid={invalid('frequency')}
                            aria-describedby={describedBy('frequency', fieldErrors.frequency, false)}
                            className={touch}
                        >
                            {options.frequencies.map((frequency) => (
                                <option key={frequency} value={frequency}>
                                    {label(frequencyLabels, frequency)}
                                </option>
                            ))}
                        </Select>
                    </FormField>

                    {isCustom && (
                        <FormField
                            id="interval_days"
                            label="Interval (hari)"
                            error={fieldErrors.interval_days}
                            hint={hints.interval_days}
                            required
                        >
                            <Input
                                id="interval_days"
                                name="interval_days"
                                type="number"
                                inputMode="numeric"
                                min={1}
                                max={365}
                                step={1}
                                value={data.interval_days}
                                onChange={(event) => setData('interval_days', event.target.value)}
                                aria-required="true"
                                aria-invalid={invalid('interval_days')}
                                aria-describedby={describedBy('interval_days', fieldErrors.interval_days, true)}
                                className={touch}
                            />
                        </FormField>
                    )}

                    <div className={cx(isCustom && 'sm:col-span-2')}>
                        <FormField
                            id="start_date"
                            label="Tanggal mulai"
                            error={fieldErrors.start_date}
                            hint={hints.start_date}
                            required
                        >
                            <Input
                                id="start_date"
                                name="start_date"
                                type="date"
                                value={data.start_date}
                                onChange={(event) => setData('start_date', event.target.value)}
                                aria-required="true"
                                aria-invalid={invalid('start_date')}
                                aria-describedby={describedBy('start_date', fieldErrors.start_date, true)}
                                className={cx(touch, 'sm:max-w-xs')}
                            />
                        </FormField>
                    </div>
                </div>
            </Card>

            <Card title="Penugasan">
                <FormField id="assignee_id" label="Teknisi" error={fieldErrors.assignee_id} hint={hints.assignee_id}>
                    <Select
                        id="assignee_id"
                        name="assignee_id"
                        value={data.assignee_id === '' ? '' : String(data.assignee_id)}
                        onChange={(event) =>
                            setData('assignee_id', event.target.value === '' ? '' : Number(event.target.value))
                        }
                        aria-invalid={invalid('assignee_id')}
                        aria-describedby={describedBy('assignee_id', fieldErrors.assignee_id, true)}
                        className={cx(touch, 'sm:max-w-sm')}
                    >
                        <option value="">Tanpa teknisi</option>
                        {technicians.map((technician) => (
                            <option key={technician.id} value={technician.id}>
                                {technician.name}
                            </option>
                        ))}
                    </Select>
                </FormField>
            </Card>

            <Card title="Checklist" description="Langkah yang harus dikerjakan teknisi pada setiap work order.">
                <FormField id="checklist" label="Butir checklist" error={fieldErrors.checklist} hint={hints.checklist}>
                    <Textarea
                        id="checklist"
                        name="checklist"
                        rows={6}
                        maxLength={maxChecklist}
                        value={data.checklist}
                        onChange={(event) => setData('checklist', event.target.value)}
                        aria-invalid={invalid('checklist')}
                        aria-describedby={describedBy('checklist', fieldErrors.checklist, true, 'checklist-count')}
                    />
                    <p id="checklist-count" className="text-right text-xs text-gray-600 tabular-nums">
                        {data.checklist.length}/{maxChecklist} karakter
                    </p>
                </FormField>
            </Card>

            <div className="sticky bottom-0 z-10 -mx-4 flex flex-col-reverse gap-2 border-t border-gray-200 bg-white p-4 sm:-mx-6 sm:flex-row sm:justify-end sm:px-6 md:static md:mx-0 md:border-0 md:bg-transparent md:p-0">
                <LinkButton href={cancelHref} variant="secondary">
                    Batal
                </LinkButton>
                <Button type="submit" loading={processing}>
                    Simpan jadwal
                </Button>
            </div>
        </form>
    );
}
