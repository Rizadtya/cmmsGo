import { router } from '@inertiajs/react';
import { useEffect, useMemo, useRef, useState } from 'react';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Icon from '@/components/ui/Icon';
import Input from '@/components/ui/Input';
import Select from '@/components/ui/Select';
import { label, workOrderTypeLabels } from '@/lib/labels';
import { flattenLocationTree } from '@/lib/locations';
import type { ReportFilters as Filters, ReportOptions } from '@/types';

const debounceDelay = 300;

type Values = Omit<Filters, 'page'>;

interface Props {
    filters: Filters;
    options: ReportOptions;
}

/** Drops blank values so the URL only carries active filters; page is left out so every change starts at page 1. */
export function queryParams(values: Values): Record<string, string | number> {
    const params: Record<string, string | number> = {};
    if (values.from) {
        params.from = values.from;
    }
    if (values.to) {
        params.to = values.to;
    }
    if (values.location_id > 0) {
        params.location_id = values.location_id;
    }
    if (values.type !== '') {
        params.type = values.type;
    }
    return params;
}

export function queryString(values: Values): string {
    const params = queryParams(values);
    return new URLSearchParams(Object.entries(params).map(([key, value]) => [key, String(value)])).toString();
}

const labelClass = 'text-sm font-medium text-gray-700';

export default function ReportFilters({ filters, options }: Props) {
    const [values, setValues] = useState<Values>({
        from: filters.from,
        to: filters.to,
        location_id: filters.location_id,
        type: filters.type,
    });
    const timer = useRef<ReturnType<typeof setTimeout> | null>(null);
    const nodes = useMemo(() => flattenLocationTree(options.locations), [options.locations]);

    function cancelPending() {
        if (timer.current !== null) {
            clearTimeout(timer.current);
            timer.current = null;
        }
    }

    useEffect(() => cancelPending, []);

    function visit(next: Values) {
        cancelPending();
        router.get('/reports', queryParams(next), { preserveState: true, replace: true });
    }

    function changeDate(key: 'from' | 'to', value: string) {
        const next = { ...values, [key]: value === '' ? null : value };
        setValues(next);
        cancelPending();
        timer.current = setTimeout(() => {
            timer.current = null;
            visit(next);
        }, debounceDelay);
    }

    function change<K extends 'location_id' | 'type'>(key: K, value: Values[K]) {
        const next = { ...values, [key]: value };
        setValues(next);
        visit(next);
    }

    function reset() {
        const next: Values = { from: null, to: null, location_id: 0, type: '' };
        setValues(next);
        visit(next);
    }

    const active = Object.keys(queryParams(values)).length > 0;

    return (
        <Card padding="sm" className="mb-6">
            <form
                role="search"
                aria-label="Filter laporan"
                onSubmit={(event) => {
                    event.preventDefault();
                    visit(values);
                }}
                className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4"
            >
                <div className="flex flex-col gap-1">
                    <label htmlFor="report-from" className={labelClass}>
                        Dari tanggal
                    </label>
                    <Input
                        id="report-from"
                        type="date"
                        value={values.from ?? ''}
                        max={values.to ?? undefined}
                        onChange={(event) => changeDate('from', event.target.value)}
                    />
                </div>
                <div className="flex flex-col gap-1">
                    <label htmlFor="report-to" className={labelClass}>
                        Sampai tanggal
                    </label>
                    <Input
                        id="report-to"
                        type="date"
                        value={values.to ?? ''}
                        min={values.from ?? undefined}
                        onChange={(event) => changeDate('to', event.target.value)}
                    />
                </div>
                <div className="flex flex-col gap-1">
                    <label htmlFor="report-location" className={labelClass}>
                        Lokasi
                    </label>
                    <Select
                        id="report-location"
                        value={values.location_id > 0 ? String(values.location_id) : ''}
                        onChange={(event) =>
                            change('location_id', event.target.value === '' ? 0 : Number(event.target.value))
                        }
                    >
                        <option value="">Semua lokasi</option>
                        {nodes.map(({ location, depth }) => (
                            <option key={location.id} value={location.id}>
                                {'\u00A0\u00A0'.repeat(depth)}
                                {location.code} — {location.name}
                            </option>
                        ))}
                    </Select>
                </div>
                <div className="flex flex-col gap-1">
                    <label htmlFor="report-type" className={labelClass}>
                        Jenis WO
                    </label>
                    <Select
                        id="report-type"
                        value={values.type}
                        onChange={(event) => change('type', event.target.value as Values['type'])}
                    >
                        <option value="">Semua jenis</option>
                        {options.types.map((type) => (
                            <option key={type} value={type}>
                                {label(workOrderTypeLabels, type)}
                            </option>
                        ))}
                    </Select>
                </div>
                <div className="flex flex-col gap-2 sm:col-span-2 sm:flex-row sm:items-center sm:justify-between lg:col-span-4">
                    <p id="report-filter-hint" className="text-sm text-gray-600">
                        Tanpa tanggal, laporan memakai awal bulan ini sampai hari ini (WIB).
                    </p>
                    <Button
                        variant="secondary"
                        onClick={reset}
                        disabled={!active}
                        aria-describedby="report-filter-hint"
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
