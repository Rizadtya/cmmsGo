import { router } from '@inertiajs/react';
import { useEffect, useMemo, useRef, useState } from 'react';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import Icon from '@/components/ui/Icon';
import Input from '@/components/ui/Input';
import Select from '@/components/ui/Select';
import { assetCategoryLabels, assetStatusLabels, criticalityLabels, label } from '@/lib/labels';
import { flattenLocationTree } from '@/lib/locations';
import type { AssetFilters as Filters, Location, Options } from '@/types';

const searchDelay = 300;

type Values = Omit<Filters, 'page'>;

interface Props {
    filters: Filters;
    locations: Location[];
    options: Options;
}

/** Drops blank values so the URL only carries active filters; page is left out so every change starts at page 1. */
function queryParams(values: Values): Record<string, string | number> {
    const params: Record<string, string | number> = {};
    const q = values.q.trim();
    if (q !== '') {
        params.q = q;
    }
    if (values.status !== '') {
        params.status = values.status;
    }
    if (values.category !== '') {
        params.category = values.category;
    }
    if (values.location_id > 0) {
        params.location_id = values.location_id;
    }
    if (values.criticality !== '') {
        params.criticality = values.criticality;
    }
    return params;
}

export function hasActiveFilters(filters: Values): boolean {
    return Object.keys(queryParams(filters)).length > 0;
}

/** Clears every filter. A full (non state-preserving) visit so the filter form re-reads the empty values. */
export function resetAssetFilters() {
    router.get('/assets', {}, { replace: true });
}

const labelClass = 'text-sm font-medium text-gray-700';

export default function AssetFilters({ filters, locations, options }: Props) {
    const [values, setValues] = useState<Values>({
        q: filters.q,
        status: filters.status,
        category: filters.category,
        location_id: filters.location_id,
        criticality: filters.criticality,
    });
    const timer = useRef<ReturnType<typeof setTimeout> | null>(null);
    const nodes = useMemo(() => flattenLocationTree(locations), [locations]);

    function cancelPending() {
        if (timer.current !== null) {
            clearTimeout(timer.current);
            timer.current = null;
        }
    }

    useEffect(() => cancelPending, []);

    function visit(next: Values) {
        cancelPending();
        router.get('/assets', queryParams(next), { preserveState: true, replace: true });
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
        const next: Values = { q: '', status: '', category: '', location_id: 0, criticality: '' };
        setValues(next);
        visit(next);
    }

    const active = hasActiveFilters(values);

    return (
        <Card padding="sm" className="mb-4">
            <form
                role="search"
                aria-label="Filter aset"
                onSubmit={(event) => {
                    event.preventDefault();
                    visit(values);
                }}
                className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-6"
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
                            placeholder="Kode, nama, nomor seri, merek, model"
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
                                {label(assetStatusLabels, status)}
                            </option>
                        ))}
                    </Select>
                </div>
                <div className="flex flex-col gap-1">
                    <label htmlFor="filter-category" className={labelClass}>
                        Kategori
                    </label>
                    <Select
                        id="filter-category"
                        value={values.category}
                        onChange={(event) => change('category', event.target.value as Values['category'])}
                    >
                        <option value="">Semua kategori</option>
                        {options.categories.map((category) => (
                            <option key={category} value={category}>
                                {label(assetCategoryLabels, category)}
                            </option>
                        ))}
                    </Select>
                </div>
                <div className="flex flex-col gap-1">
                    <label htmlFor="filter-location" className={labelClass}>
                        Lokasi
                    </label>
                    <Select
                        id="filter-location"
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
                    <label htmlFor="filter-criticality" className={labelClass}>
                        Kritikalitas
                    </label>
                    <Select
                        id="filter-criticality"
                        value={values.criticality}
                        onChange={(event) => change('criticality', event.target.value as Values['criticality'])}
                    >
                        <option value="">Semua kritikalitas</option>
                        {options.criticalities.map((criticality) => (
                            <option key={criticality} value={criticality}>
                                {label(criticalityLabels, criticality)}
                            </option>
                        ))}
                    </Select>
                </div>
                <div className="flex sm:col-span-2 sm:justify-end lg:col-span-6">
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
