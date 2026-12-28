import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import { cx, focusRing } from '@/components/ui/classes';
import Icon from '@/components/ui/Icon';
import Input from '@/components/ui/Input';
import Select from '@/components/ui/Select';
import { frequencyLabels, label, scheduleStatusLabels } from '@/lib/labels';
import type { ScheduleDue, ScheduleFilters as Filters, ScheduleOptions, UserRef } from '@/types';

const searchDelay = 300;
const dueNext7Days: ScheduleDue = 'next_7_days';

type Values = Omit<Filters, 'page'>;

interface Props {
    filters: Filters;
    options: ScheduleOptions;
    /** Only present when the user can manage schedules. */
    technicians?: UserRef[];
    canManage: boolean;
}

/** Drops blank values so the URL only carries active filters; page is left out so every change starts at page 1. */
export function queryParams(values: Values): Record<string, string | number> {
    const params: Record<string, string | number> = {};
    const q = values.q.trim();
    if (q !== '') {
        params.q = q;
    }
    if (values.due !== '') {
        params.due = values.due;
    }
    if (values.status !== '') {
        params.status = values.status;
    }
    if (values.frequency !== '') {
        params.frequency = values.frequency;
    }
    if (values.assigned_to > 0) {
        params.assigned_to = values.assigned_to;
    }
    return params;
}

export function hasActiveFilters(filters: Values): boolean {
    return Object.keys(queryParams(filters)).length > 0;
}

/** Clears every filter. A full (non state-preserving) visit so the filter form re-reads the empty values. */
export function resetScheduleFilters() {
    router.get('/maintenance-schedules', {}, { replace: true });
}

interface ActiveFilterChipProps {
    text: string;
    onRemove: () => void;
}

function ActiveFilterChip({ text, onRemove }: ActiveFilterChipProps) {
    return (
        <button
            type="button"
            onClick={onRemove}
            aria-label={`Hapus filter ${text}`}
            className={cx(
                'inline-flex min-h-9 min-w-0 max-w-full items-center gap-1.5 rounded-full border border-brand-200 bg-brand-50 px-2.5 text-sm font-medium text-brand-800 hover:bg-brand-100 dark:border-brand-800 dark:bg-selected dark:text-selected-ink dark:hover:bg-brand-900/70',
                focusRing,
            )}
        >
            <span className="truncate">{text}</span>
            <Icon name="x" size="sm" className="shrink-0" />
        </button>
    );
}

interface ActiveFilter {
    key: string;
    text: string;
    remove: () => void;
}

const labelClass = 'text-sm font-medium text-gray-700';

export default function ScheduleFilters({ filters, options, technicians, canManage }: Props) {
    const [values, setValues] = useState<Values>({
        q: filters.q,
        due: filters.due,
        status: filters.status,
        frequency: filters.frequency,
        assigned_to: filters.assigned_to,
    });
    const timer = useRef<ReturnType<typeof setTimeout> | null>(null);

    function cancelPending() {
        if (timer.current !== null) {
            clearTimeout(timer.current);
            timer.current = null;
        }
    }

    useEffect(() => cancelPending, []);

    function visit(next: Values) {
        cancelPending();
        router.get('/maintenance-schedules', queryParams(next), { preserveState: true, replace: true });
    }

    function update(next: Values) {
        setValues(next);
        visit(next);
    }

    function search(q: string) {
        const next = { ...values, q };
        setValues(next);
        cancelPending();
        timer.current = setTimeout(() => {
            timer.current = null;
            visit(next);
        }, searchDelay);
    }

    function change<K extends keyof Values>(key: K, value: Values[K]) {
        update({ ...values, [key]: value });
    }

    function reset() {
        update({ q: '', due: '', status: '', frequency: '', assigned_to: 0 });
    }

    const active = hasActiveFilters(values);
    const activeFilters: ActiveFilter[] = [];
    const searchTerm = values.q.trim();
    if (searchTerm !== '') {
        activeFilters.push({ key: 'q', text: `Pencarian: ${searchTerm}`, remove: () => change('q', '') });
    }
    if (values.due === dueNext7Days) {
        activeFilters.push({
            key: 'due',
            text: 'Jatuh tempo ≤ 7 hari',
            remove: () => change('due', ''),
        });
    }
    if (values.status !== '') {
        activeFilters.push({
            key: 'status',
            text: `Status: ${label(scheduleStatusLabels, values.status)}`,
            remove: () => change('status', ''),
        });
    }
    if (values.frequency !== '') {
        activeFilters.push({
            key: 'frequency',
            text: `Frekuensi: ${label(frequencyLabels, values.frequency)}`,
            remove: () => change('frequency', ''),
        });
    }
    if (values.assigned_to > 0) {
        const technician = technicians?.find((candidate) => candidate.id === values.assigned_to);
        activeFilters.push({
            key: 'assigned_to',
            text: `Teknisi: ${technician?.name ?? values.assigned_to}`,
            remove: () => change('assigned_to', 0),
        });
    }

    return (
        <Card padding="sm" className="mb-4">
            <div className="mb-3 flex flex-wrap gap-2" role="group" aria-label="Filter cepat jadwal PM">
                <button
                    type="button"
                    aria-pressed={values.due === dueNext7Days}
                    onClick={() => change('due', values.due === dueNext7Days ? '' : dueNext7Days)}
                    className={cx(
                        'inline-flex min-h-11 max-w-full items-center gap-1.5 rounded-md px-3 text-sm font-medium transition-colors sm:min-h-9',
                        focusRing,
                        values.due === dueNext7Days
                            ? 'bg-brand-700 text-white shadow-xs'
                            : 'border border-gray-200 bg-white text-gray-700 hover:bg-gray-50',
                    )}
                >
                    <span className="truncate">Jatuh tempo ≤ 7 hari</span>
                    {values.due === dueNext7Days && <Icon name="x" size="sm" className="shrink-0" />}
                </button>
            </div>

            {activeFilters.length > 0 && (
                <div className="mb-3 flex min-w-0 flex-wrap items-center gap-2" role="group" aria-label="Filter aktif">
                    <span className="text-sm font-medium text-gray-700">Filter aktif:</span>
                    {activeFilters.map((filter) => (
                        <ActiveFilterChip key={filter.key} text={filter.text} onRemove={filter.remove} />
                    ))}
                </div>
            )}

            <form
                role="search"
                aria-label="Filter jadwal preventive maintenance"
                onSubmit={(event) => {
                    event.preventDefault();
                    visit(values);
                }}
                className={`grid grid-cols-1 gap-3 sm:grid-cols-2 ${canManage ? 'lg:grid-cols-5' : 'lg:grid-cols-4'}`}
            >
                <div className="flex flex-col gap-1 sm:col-span-2">
                    <label htmlFor="filter-q" className={labelClass}>
                        Cari
                    </label>
                    <div className="relative">
                        <Icon
                            name="search"
                            size="sm"
                            className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-gray-400"
                        />
                        <Input
                            id="filter-q"
                            type="search"
                            maxLength={100}
                            placeholder="Judul jadwal"
                            value={values.q}
                            onChange={(event) => search(event.target.value)}
                            className="pl-9"
                        />
                    </div>
                </div>
                <div className="flex flex-col gap-1">
                    <label htmlFor="filter-status" className={labelClass}>
                        Status
                    </label>
                    <Select
                        id="filter-status"
                        value={values.status}
                        onChange={(event) => change('status', event.target.value as Values['status'])}
                    >
                        <option value="">Semua status</option>
                        {options.statuses.map((status) => (
                            <option key={status} value={status}>
                                {label(scheduleStatusLabels, status)}
                            </option>
                        ))}
                    </Select>
                </div>
                <div className="flex flex-col gap-1">
                    <label htmlFor="filter-frequency" className={labelClass}>
                        Frekuensi
                    </label>
                    <Select
                        id="filter-frequency"
                        value={values.frequency}
                        onChange={(event) => change('frequency', event.target.value as Values['frequency'])}
                    >
                        <option value="">Semua frekuensi</option>
                        {options.frequencies.map((frequency) => (
                            <option key={frequency} value={frequency}>
                                {label(frequencyLabels, frequency)}
                            </option>
                        ))}
                    </Select>
                </div>
                {canManage && (
                    <div className="flex flex-col gap-1 sm:col-span-2 lg:col-span-1">
                        <label htmlFor="filter-assigned-to" className={labelClass}>
                            Teknisi
                        </label>
                        <Select
                            id="filter-assigned-to"
                            value={values.assigned_to > 0 ? String(values.assigned_to) : ''}
                            onChange={(event) =>
                                change('assigned_to', event.target.value === '' ? 0 : Number(event.target.value))
                            }
                        >
                            <option value="">Semua teknisi</option>
                            {(technicians ?? []).map((technician) => (
                                <option key={technician.id} value={technician.id}>
                                    {technician.name}
                                </option>
                            ))}
                        </Select>
                    </div>
                )}
                <div className={`flex sm:col-span-2 sm:justify-end ${canManage ? 'lg:col-span-5' : 'lg:col-span-4'}`}>
                    <Button
                        variant="secondary"
                        onClick={reset}
                        disabled={!active}
                        leadingIcon={<Icon name="x" size="sm" />}
                        className="w-full sm:w-auto"
                    >
                        Reset filter
                    </Button>
                </div>
            </form>
        </Card>
    );
}
