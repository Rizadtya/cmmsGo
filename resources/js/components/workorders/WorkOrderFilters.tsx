import { Deferred, router } from '@inertiajs/react';
import { useEffect, useId, useRef, useState } from 'react';
import FormField from '@/components/FormField';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import { cx, focusRing } from '@/components/ui/classes';
import Icon from '@/components/ui/Icon';
import Input from '@/components/ui/Input';
import Select from '@/components/ui/Select';
import { Skeleton } from '@/components/ui/Skeleton';
import { label, priorityLabels, workOrderStatusLabels, workOrderTypeLabels } from '@/lib/labels';
import type { StatusCounts, UserRef, WorkOrderFilters as Filters, WorkOrderOptions, WorkOrderStatus } from '@/types';

const searchDelay = 300;

type Values = Omit<Filters, 'page'>;

interface Props {
    filters: Filters;
    options: WorkOrderOptions;
    statusCounts?: StatusCounts;
    /** Only present when the user can manage work orders. */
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

export function hasActiveFilters(filters: Values): boolean {
    return Object.keys(queryParams(filters)).length > 0;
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

function StatusChipsSkeleton() {
    return (
        <div aria-hidden="true" data-testid="status-counts-skeleton" className="flex gap-1 overflow-hidden">
            {Array.from({ length: 7 }, (_, index) => (
                <Skeleton key={index} className="h-10 w-28 shrink-0" />
            ))}
        </div>
    );
}

interface ChipProps {
    selected: boolean;
    count?: number;
    onSelect: () => void;
    children: string;
}

function StatusChip({ selected, count, onSelect, children }: ChipProps) {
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

export default function WorkOrderFilters({ filters, options, statusCounts, technicians, canManage }: Props) {
    const [values, setValues] = useState<Values>({
        q: filters.q,
        status: filters.status,
        priority: filters.priority,
        type: filters.type,
        assigned_to: filters.assigned_to,
        created_from: filters.created_from,
        created_to: filters.created_to,
    });
    // Start unfolded when an advanced filter is already applied, so it is never hidden from view.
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

    function visit(next: Values) {
        cancelPending();
        router.get('/work-orders', queryParams(next), { preserveState: true, replace: true });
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
        const next = { ...values, [key]: value };
        setValues(next);
        visit(next);
    }

    function reset() {
        const next: Values = {
            q: '',
            status: '',
            priority: '',
            type: '',
            assigned_to: 0,
            created_from: null,
            created_to: null,
        };
        setValues(next);
        visit(next);
    }

    const active = hasActiveFilters(values);
    const hiddenCount = advancedCount(values);

    return (
        <>
            <div className="mb-4 max-w-full overflow-x-auto" role="group" aria-label="Jumlah work order per status">
                <Deferred
                    data="status_counts"
                    fallback={<StatusChipsSkeleton />}
                    rescue={<p className="text-sm text-gray-600">Jumlah per status tidak dapat dimuat.</p>}
                >
                    {statusCounts && (
                        <ul className="inline-flex min-w-max gap-1 rounded-lg border border-gray-200 bg-white p-1">
                            <li>
                                <StatusChip selected={values.status === ''} onSelect={() => change('status', '')}>
                                    Semua
                                </StatusChip>
                            </li>
                            {options.statuses.map((status: WorkOrderStatus) => (
                                <li key={status}>
                                    <StatusChip
                                        selected={values.status === status}
                                        count={statusCounts[status] ?? 0}
                                        onSelect={() => change('status', status)}
                                    >
                                        {label(workOrderStatusLabels, status)}
                                    </StatusChip>
                                </li>
                            ))}
                        </ul>
                    )}
                </Deferred>
            </div>

            <Card padding="sm" className="mb-4">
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
                        {/* Status is chosen with the chips above; priority and type fold away on small screens. */}
                        <div className={cx(showAdvanced ? 'contents' : 'hidden', 'md:contents')}>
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
                        </div>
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
                        className="self-start md:hidden"
                    >
                        Filter
                        {hiddenCount > 0 && (
                            <span className="rounded-full bg-brand-700 px-1.5 text-xs font-semibold text-white tabular-nums">
                                {hiddenCount}
                                <span className="sr-only"> aktif</span>
                            </span>
                        )}
                    </Button>

                    <div
                        id={panelId}
                        className={cx(
                            showAdvanced ? 'grid' : 'hidden',
                            'grid-cols-1 gap-3 sm:grid-cols-2 md:grid',
                            canManage ? 'lg:grid-cols-3' : 'lg:grid-cols-2',
                        )}
                    >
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

                    <div className="flex justify-end">
                        <Button
                            variant="ghost"
                            onClick={reset}
                            disabled={!active}
                            leadingIcon={<Icon name="x" size="sm" />}
                        >
                            Reset filter
                        </Button>
                    </div>
                </form>
            </Card>
        </>
    );
}
