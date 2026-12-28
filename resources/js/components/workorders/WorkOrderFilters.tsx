import { router } from '@inertiajs/react';
import { forwardRef, useEffect, useId, useImperativeHandle, useRef, useState } from 'react';
import FormField from '@/components/FormField';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import { cx, focusRing } from '@/components/ui/classes';
import Icon from '@/components/ui/Icon';
import Input from '@/components/ui/Input';
import Select from '@/components/ui/Select';
import { label, priorityLabels, workOrderStatusLabels, workOrderTypeLabels } from '@/lib/labels';
import type {
    Role,
    StatusCounts,
    UserRef,
    WorkOrderFilters as Filters,
    WorkOrderOptions,
    WorkOrderStatus,
    WorkOrderView,
} from '@/types';

const searchDelay = 300;

const viewLabels: Record<WorkOrderView, string> = {
    active: 'Aktif',
    overdue: 'Terlambat',
    completed_this_month: 'Selesai bulan ini',
    mttr_this_month: 'MTTR bulan ini',
    attention: 'Perlu perhatian',
    unassigned: 'Belum ditugaskan',
};

type Values = Omit<Filters, 'page' | 'sort' | 'direction'>;
type QueryValues = Omit<Filters, 'page'>;
type QuickFilter = 'all' | 'overdue' | 'urgent' | 'unassigned' | 'mine';

interface Props {
    filters: Filters;
    options: WorkOrderOptions;
    statusCounts?: StatusCounts;
    /** Only present when the user can manage work orders. */
    technicians?: UserRef[];
    canManage: boolean;
    role?: Role;
}

export interface WorkOrderFiltersHandle {
    sort: (sort: Filters['sort'], direction: Filters['direction']) => void;
}

/** Drops blank filters and always carries the active sort; page is omitted so changes start at page 1. */
export function queryParams(values: QueryValues | Filters): Record<string, string | number> {
    return {
        ...filterParams(values),
        sort: values.sort,
        direction: values.direction,
    };
}

function filterParams(values: Values): Record<string, string | number> {
    const params: Record<string, string | number> = {};
    const q = values.q.trim();
    if (q !== '') {
        params.q = q;
    }
    if (values.view !== '') {
        params.view = values.view;
    }
    if (values.status !== '') {
        params.status = values.status;
    }
    if (values.priority !== '') {
        params.priority = values.priority;
    }
    if (values.type !== '') {
        params.type = values.type;
    }
    if (values.assigned_to > 0) {
        params.assigned_to = values.assigned_to;
    }
    if (values.created_from) {
        params.created_from = values.created_from;
    }
    if (values.created_to) {
        params.created_to = values.created_to;
    }
    return params;
}

export function hasActiveFilters(filters: Values | Filters): boolean {
    return Object.keys(filterParams(filters)).length > 0;
}

/** Filters that fold away behind the "Filter" button on small screens. */
function advancedCount(values: Values): number {
    return [
        values.priority !== '',
        values.type !== '',
        values.assigned_to > 0,
        Boolean(values.created_from),
        Boolean(values.created_to),
    ].filter(Boolean).length;
}

interface ChipProps {
    selected: boolean;
    count?: number;
    onSelect: () => void;
    children: string;
}

function FilterChoiceChip({ selected, count, onSelect, children }: ChipProps) {
    return (
        <button
            type="button"
            aria-pressed={selected}
            onClick={onSelect}
            className={cx(
                'inline-flex min-h-11 items-center gap-2 rounded-md px-3 text-sm font-medium whitespace-nowrap transition-colors sm:min-h-9',
                focusRing,
                selected ? 'bg-brand-700 text-white shadow-xs' : 'text-gray-700 hover:bg-gray-100 hover:text-gray-900',
            )}
        >
            {children}
            {count !== undefined && (
                <span
                    className={cx(
                        'rounded-full px-1.5 text-xs font-semibold tabular-nums',
                        selected ? 'bg-white/20 text-white' : 'bg-gray-100 text-gray-700',
                    )}
                >
                    {count}
                </span>
            )}
        </button>
    );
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

const WorkOrderFilters = forwardRef<WorkOrderFiltersHandle, Props>(function WorkOrderFilters(
    { filters, options, statusCounts, technicians, canManage, role },
    ref,
) {
    const [values, setValues] = useState<Values>({
        q: filters.q,
        view: filters.view,
        status: filters.status,
        priority: filters.priority,
        type: filters.type,
        assigned_to: filters.assigned_to,
        created_from: filters.created_from,
        created_to: filters.created_to,
    });
    const [showAdvanced, setShowAdvanced] = useState(() => advancedCount(values) > 0);
    const timer = useRef<ReturnType<typeof setTimeout> | null>(null);
    const id = useId();
    const panelId = `${id}-advanced`;
    const searchHintId = `${id}-search-hint`;

    function cancelPending() {
        if (timer.current !== null) {
            clearTimeout(timer.current);
            timer.current = null;
        }
    }

    useEffect(() => cancelPending, []);

    useEffect(() => {
        if (timer.current !== null) {
            clearTimeout(timer.current);
            timer.current = null;
        }
    }, [filters.sort, filters.direction]);

    useImperativeHandle(ref, () => ({
        sort: (sort, direction) => {
            cancelPending();
            router.get('/work-orders', queryParams({ ...values, sort, direction }), {
                preserveState: true,
                preserveScroll: true,
                replace: true,
            });
        },
    }));

    function visit(next: Values) {
        cancelPending();
        router.get('/work-orders', queryParams({ ...next, sort: filters.sort, direction: filters.direction }), {
            preserveState: true,
            replace: true,
        });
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

    function selectStatus(status: Values['status']) {
        update({ ...values, view: '', status });
    }

    function selectQuick(filter: QuickFilter) {
        const next: Values = { ...values, view: '', status: '', priority: '' };
        switch (filter) {
            case 'overdue':
                next.view = 'overdue';
                break;
            case 'urgent':
                next.priority = 'urgent';
                break;
            case 'unassigned':
                next.view = 'unassigned';
                next.assigned_to = 0;
                break;
            case 'mine':
                next.view = 'active';
                break;
        }
        update(next);
    }

    function quickSelected(filter: QuickFilter): boolean {
        if (values.status !== '') {
            return false;
        }
        switch (filter) {
            case 'all':
                return values.view === '' && values.priority === '';
            case 'overdue':
                return values.view === 'overdue' && values.priority === '';
            case 'urgent':
                return values.view === '' && values.priority === 'urgent';
            case 'unassigned':
                return values.view === 'unassigned' && values.priority === '';
            case 'mine':
                return values.view === 'active' && values.priority === '';
        }
    }

    function reset() {
        update({
            q: '',
            view: '',
            status: '',
            priority: '',
            type: '',
            assigned_to: 0,
            created_from: null,
            created_to: null,
        });
    }

    const active = hasActiveFilters(values);
    const hiddenCount = advancedCount(values);
    const activeFilters: ActiveFilter[] = [];
    const searchTerm = values.q.trim();
    if (searchTerm !== '') {
        activeFilters.push({ key: 'q', text: `Pencarian: ${searchTerm}`, remove: () => change('q', '') });
    }
    if (values.view !== '') {
        activeFilters.push({
            key: 'view',
            text: viewLabels[values.view],
            remove: () => change('view', ''),
        });
    }
    if (values.status !== '') {
        activeFilters.push({
            key: 'status',
            text: `Status: ${label(workOrderStatusLabels, values.status)}`,
            remove: () => change('status', ''),
        });
    }
    if (values.priority !== '') {
        activeFilters.push({
            key: 'priority',
            text: `Prioritas: ${label(priorityLabels, values.priority)}`,
            remove: () => change('priority', ''),
        });
    }
    if (values.type !== '') {
        activeFilters.push({
            key: 'type',
            text: `Tipe: ${label(workOrderTypeLabels, values.type)}`,
            remove: () => change('type', ''),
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
    if (values.created_from) {
        activeFilters.push({
            key: 'created_from',
            text: `Dibuat dari: ${values.created_from}`,
            remove: () => change('created_from', null),
        });
    }
    if (values.created_to) {
        activeFilters.push({
            key: 'created_to',
            text: `Dibuat sampai: ${values.created_to}`,
            remove: () => change('created_to', null),
        });
    }

    return (
        <>
            <div className="mb-4">
                <p className="mb-2 text-sm font-medium text-gray-700">Filter cepat</p>
                <div className="flex flex-wrap gap-1" role="group" aria-label="Filter cepat work order">
                    <FilterChoiceChip selected={quickSelected('all')} onSelect={() => selectQuick('all')}>
                        Semua
                    </FilterChoiceChip>
                    <FilterChoiceChip selected={quickSelected('overdue')} onSelect={() => selectQuick('overdue')}>
                        Terlambat
                    </FilterChoiceChip>
                    <FilterChoiceChip selected={quickSelected('urgent')} onSelect={() => selectQuick('urgent')}>
                        Darurat
                    </FilterChoiceChip>
                    {role !== 'technician' && (
                        <FilterChoiceChip
                            selected={quickSelected('unassigned')}
                            onSelect={() => selectQuick('unassigned')}
                        >
                            Belum ditugaskan
                        </FilterChoiceChip>
                    )}
                    {role === 'technician' && (
                        <FilterChoiceChip selected={quickSelected('mine')} onSelect={() => selectQuick('mine')}>
                            Pekerjaan saya
                        </FilterChoiceChip>
                    )}
                </div>
            </div>

            <div className="mb-4 max-w-full overflow-x-auto" role="group" aria-label="Filter status work order">
                <ul className="inline-flex min-w-max gap-1 rounded-lg border border-gray-200 bg-white p-1">
                    <li>
                        <FilterChoiceChip selected={values.status === ''} onSelect={() => selectStatus('')}>
                            Semua status
                        </FilterChoiceChip>
                    </li>
                    {options.statuses.map((status: WorkOrderStatus) => (
                        <li key={status}>
                            <FilterChoiceChip
                                selected={values.status === status}
                                count={statusCounts?.[status]}
                                onSelect={() => selectStatus(status)}
                            >
                                {label(workOrderStatusLabels, status)}
                            </FilterChoiceChip>
                        </li>
                    ))}
                </ul>
            </div>

            <Card padding="sm" className="mb-4">
                {activeFilters.length > 0 && (
                    <div
                        className="mb-3 flex min-w-0 flex-wrap items-center gap-2"
                        role="group"
                        aria-label="Filter aktif"
                    >
                        <span className="text-sm font-medium text-gray-700">Filter aktif:</span>
                        {activeFilters.map((filter) => (
                            <ActiveFilterChip key={filter.key} text={filter.text} onRemove={filter.remove} />
                        ))}
                    </div>
                )}

                <form
                    role="search"
                    aria-label="Filter work order"
                    onSubmit={(event) => {
                        event.preventDefault();
                        visit(values);
                    }}
                    className="flex flex-col gap-3"
                >
                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-[minmax(0,2fr)_repeat(2,minmax(0,1fr))]">
                        <div className="sm:col-span-2 lg:col-span-1">
                            <FormField id="filter-q" label="Cari">
                                <div className="relative">
                                    <Icon
                                        name="search"
                                        size="sm"
                                        className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-gray-500"
                                    />
                                    <Input
                                        id="filter-q"
                                        type="search"
                                        maxLength={100}
                                        placeholder="Nomor tiket, kode atau nama aset"
                                        value={values.q}
                                        onChange={(event) => search(event.target.value)}
                                        aria-describedby={searchHintId}
                                        className="min-h-11 pl-9 sm:min-h-10"
                                    />
                                </div>
                                <p id={searchHintId} className="sr-only">
                                    Cari berdasarkan nomor tiket, kode aset, atau nama aset. Hasil diperbarui saat
                                    mengetik.
                                </p>
                            </FormField>
                        </div>

                        <Button
                            variant="secondary"
                            aria-expanded={showAdvanced}
                            aria-controls={panelId}
                            onClick={() => setShowAdvanced((open) => !open)}
                            leadingIcon={
                                <Icon
                                    name="chevron-down"
                                    size="sm"
                                    className={cx('transition-transform', showAdvanced && 'rotate-180')}
                                />
                            }
                            className="justify-self-start sm:col-span-2 md:hidden"
                        >
                            Filter
                            {hiddenCount > 0 && (
                                <span className="rounded-full bg-brand-700 px-1.5 text-xs font-semibold text-white tabular-nums">
                                    {hiddenCount}
                                    <span className="sr-only"> aktif</span>
                                </span>
                            )}
                        </Button>

                        <div id={panelId} className={cx(showAdvanced ? 'contents' : 'hidden', 'md:contents')}>
                            <FormField id="filter-priority" label="Prioritas">
                                <Select
                                    id="filter-priority"
                                    value={values.priority}
                                    onChange={(event) => change('priority', event.target.value as Values['priority'])}
                                    className="min-h-11 sm:min-h-10"
                                >
                                    <option value="">Semua prioritas</option>
                                    {options.priorities.map((priority) => (
                                        <option key={priority} value={priority}>
                                            {label(priorityLabels, priority)}
                                        </option>
                                    ))}
                                </Select>
                            </FormField>
                            <FormField id="filter-type" label="Tipe">
                                <Select
                                    id="filter-type"
                                    value={values.type}
                                    onChange={(event) => change('type', event.target.value as Values['type'])}
                                    className="min-h-11 sm:min-h-10"
                                >
                                    <option value="">Semua tipe</option>
                                    {options.types.map((type) => (
                                        <option key={type} value={type}>
                                            {label(workOrderTypeLabels, type)}
                                        </option>
                                    ))}
                                </Select>
                            </FormField>
                            {canManage && (
                                <FormField id="filter-assigned-to" label="Teknisi">
                                    <Select
                                        id="filter-assigned-to"
                                        value={values.assigned_to > 0 ? String(values.assigned_to) : ''}
                                        onChange={(event) =>
                                            change(
                                                'assigned_to',
                                                event.target.value === '' ? 0 : Number(event.target.value),
                                            )
                                        }
                                        className="min-h-11 sm:min-h-10"
                                    >
                                        <option value="">Semua teknisi</option>
                                        {(technicians ?? []).map((technician) => (
                                            <option key={technician.id} value={technician.id}>
                                                {technician.name}
                                            </option>
                                        ))}
                                    </Select>
                                </FormField>
                            )}
                            <FormField id="filter-created-from" label="Dibuat dari">
                                <Input
                                    id="filter-created-from"
                                    type="date"
                                    value={values.created_from ?? ''}
                                    onChange={(event) =>
                                        change('created_from', event.target.value === '' ? null : event.target.value)
                                    }
                                    className="min-h-11 sm:min-h-10"
                                />
                            </FormField>
                            <FormField id="filter-created-to" label="Dibuat sampai">
                                <Input
                                    id="filter-created-to"
                                    type="date"
                                    value={values.created_to ?? ''}
                                    onChange={(event) =>
                                        change('created_to', event.target.value === '' ? null : event.target.value)
                                    }
                                    className="min-h-11 sm:min-h-10"
                                />
                            </FormField>
                        </div>
                    </div>

                    <div className="flex justify-end">
                        <Button
                            variant="ghost"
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
        </>
    );
});

export default WorkOrderFilters;
