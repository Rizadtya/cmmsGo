import { Deferred, Head, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import Badge, {
    PriorityBadge,
    WorkOrderStatusBadge,
    WorkOrderTypeBadge,
    workOrderStatusFill,
} from '@/components/Badge';
import Pagination from '@/components/Pagination';
import ReportFilters, { queryString } from '@/components/reports/ReportFilters';
import TableWrapper from '@/components/TableWrapper';
import Alert from '@/components/ui/Alert';
import Card from '@/components/ui/Card';
import { cx, focusRing } from '@/components/ui/classes';
import EmptyState from '@/components/ui/EmptyState';
import Icon from '@/components/ui/Icon';
import LinkButton from '@/components/ui/LinkButton';
import PageHeader from '@/components/ui/PageHeader';
import { SkeletonCards, SkeletonText } from '@/components/ui/Skeleton';
import StatCard from '@/components/ui/StatCard';
import { formatDate, formatHours, formatNumber } from '@/lib/format';
import type {
    ReportFilters as Filters,
    ReportSummary,
    ReportsIndexProps,
    ReportTopAsset,
    WorkOrderRow,
    WorkOrderStatus,
    WorkOrderType,
} from '@/types';

const statuses: WorkOrderStatus[] = ['open', 'assigned', 'in_progress', 'on_hold', 'completed', 'cancelled'];
const types: WorkOrderType[] = ['corrective', 'preventive', 'inspection'];

const linkClass = cx('rounded-sm font-medium text-gray-900 hover:underline', focusRing);

function rangeText(filters: Filters): string {
    if (filters.from && filters.to) {
        return `${formatDate(filters.from)} – ${formatDate(filters.to)}`;
    }
    if (filters.from) {
        return `mulai ${formatDate(filters.from)}`;
    }
    if (filters.to) {
        return `sampai ${formatDate(filters.to)}`;
    }
    return 'semua tanggal';
}

function DueDate({ row }: { row: WorkOrderRow }) {
    if (!row.due_date) {
        return <span className="text-gray-600">—</span>;
    }
    return (
        <span className="inline-flex flex-wrap items-center gap-1.5">
            <span className={cx('tabular-nums', row.is_overdue ? 'font-medium text-red-700' : 'text-gray-700')}>
                {formatDate(row.due_date)}
            </span>
            {row.is_overdue && <Badge tone="red">Terlambat</Badge>}
        </span>
    );
}

function AssetOrLocation({ row }: { row: WorkOrderRow }) {
    if (row.asset) {
        return (
            <span className="break-words">
                <span className="font-mono text-xs text-gray-600">{row.asset.asset_code}</span>
                <span className="ml-1">{row.asset.name}</span>
            </span>
        );
    }
    if (row.location) {
        return (
            <span className="break-words">
                {row.location.name}
                <span className="ml-1 font-mono text-xs text-gray-600">{row.location.code}</span>
            </span>
        );
    }
    return <>—</>;
}

function Summary({ summary }: { summary: ReportSummary }) {
    return (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 xl:grid-cols-6">
            <StatCard label="Total" value={formatNumber(summary.total)} />
            <StatCard label="Selesai" value={formatNumber(summary.completed)} />
            <StatCard label="Dibatalkan" value={formatNumber(summary.cancelled)} />
            <StatCard label="Aktif" value={formatNumber(summary.active)} />
            <StatCard
                label="Terlambat"
                value={formatNumber(summary.overdue)}
                tone={summary.overdue > 0 ? 'red' : undefined}
            />
            <StatCard label="MTTR" value={formatHours(summary.mttr_hours)} description="WO korektif yang selesai" />
        </div>
    );
}

/** A labelled count with a proportional bar; the bar is decoration, the number and share stay readable as text. */
function Bar({
    label,
    count,
    total,
    fill = 'bg-gray-700',
}: {
    label: ReactNode;
    count: number;
    total: number;
    fill?: string;
}) {
    const share = total > 0 ? Math.round((count / total) * 100) : 0;
    return (
        <div className="flex flex-col gap-1.5 py-2">
            <div className="flex items-center justify-between gap-3">
                <dt className="min-w-0">{label}</dt>
                <dd className="text-sm text-gray-900 tabular-nums">
                    <span className="font-medium">{formatNumber(count)}</span>
                    <span className="ml-1 text-gray-600">({share}%)</span>
                </dd>
            </div>
            <div aria-hidden="true" className="h-2 overflow-hidden rounded-full bg-gray-100">
                <div className={cx('h-full rounded-full', fill)} style={{ width: `${share}%` }} />
            </div>
        </div>
    );
}

function Breakdown({ summary }: { summary: ReportSummary }) {
    return (
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
            <Card title="Per status" titleAs="h3" padding="sm">
                <dl className="divide-y divide-gray-100">
                    {statuses.map((status) => (
                        <Bar
                            key={status}
                            label={<WorkOrderStatusBadge status={status} />}
                            count={summary.by_status[status] ?? 0}
                            total={summary.total}
                            fill={workOrderStatusFill(status)}
                        />
                    ))}
                </dl>
            </Card>
            <Card title="Per jenis" titleAs="h3" padding="sm">
                <dl className="divide-y divide-gray-100">
                    {types.map((type) => (
                        <Bar
                            key={type}
                            label={<WorkOrderTypeBadge type={type} />}
                            count={summary.by_type[type] ?? 0}
                            total={summary.total}
                        />
                    ))}
                </dl>
            </Card>
        </div>
    );
}

function TopAssets({ assets }: { assets: ReportTopAsset[] }) {
    if (assets.length === 0) {
        return (
            <EmptyState
                icon="wrench"
                title="Tidak ada kerusakan pada rentang ini."
                description="Belum ada work order korektif untuk aset pada filter yang dipilih."
            />
        );
    }

    return (
        <>
            <div className="hidden overflow-x-auto md:block">
                <table className="min-w-full divide-y divide-gray-200 text-left text-sm">
                    <caption className="sr-only">Aset paling sering rusak</caption>
                    <thead className="bg-gray-50 text-xs font-semibold tracking-wide text-gray-600 uppercase">
                        <tr>
                            <th scope="col" className="px-4 py-3">
                                Aset
                            </th>
                            <th scope="col" className="px-4 py-3">
                                Lokasi
                            </th>
                            <th scope="col" className="px-4 py-3 text-right">
                                Jumlah kerusakan
                            </th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-200">
                        {assets.map((asset) => (
                            <tr key={asset.id}>
                                <td className="px-4 py-3">
                                    <Link href={`/assets/${asset.id}`} className={linkClass}>
                                        <span className="font-mono text-xs text-gray-600">{asset.asset_code}</span>
                                        <span className="ml-2 break-words">{asset.name}</span>
                                    </Link>
                                </td>
                                <td className="px-4 py-3 break-words text-gray-700">{asset.location?.name ?? '—'}</td>
                                <td className="px-4 py-3 text-right font-medium text-gray-900 tabular-nums">
                                    {formatNumber(asset.failures)}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>

            <ul className="divide-y divide-gray-200 md:hidden">
                {assets.map((asset) => (
                    <li key={asset.id} className="flex items-start justify-between gap-3 p-4">
                        <div className="min-w-0">
                            <Link
                                href={`/assets/${asset.id}`}
                                className={cx(linkClass, 'inline-flex min-h-11 flex-col justify-center')}
                            >
                                <span className="font-mono text-xs text-gray-600">{asset.asset_code}</span>
                                <span className="break-words">{asset.name}</span>
                            </Link>
                            <p className="text-sm break-words text-gray-600">{asset.location?.name ?? '—'}</p>
                        </div>
                        <p className="shrink-0 text-right text-sm text-gray-600">
                            <span className="block text-lg font-semibold text-gray-900 tabular-nums">
                                {formatNumber(asset.failures)}
                            </span>
                            kerusakan
                        </p>
                    </li>
                ))}
            </ul>
        </>
    );
}

function WorkOrderList({ rows }: { rows: WorkOrderRow[] }) {
    if (rows.length === 0) {
        return (
            <Card padding="none">
                <EmptyState
                    icon="search"
                    title="Tidak ada work order pada rentang dan filter ini."
                    description="Ubah rentang tanggal, lokasi, atau jenis WO."
                />
            </Card>
        );
    }

    return (
        <>
            <div className="hidden md:block">
                <TableWrapper caption="Daftar work order pada laporan">
                    <thead className="bg-gray-50 text-xs font-semibold tracking-wide text-gray-600 uppercase">
                        <tr>
                            <th scope="col" className="px-4 py-3">
                                Kode tiket
                            </th>
                            <th scope="col" className="px-4 py-3">
                                Judul
                            </th>
                            <th scope="col" className="px-4 py-3">
                                Tipe
                            </th>
                            <th scope="col" className="px-4 py-3">
                                Prioritas
                            </th>
                            <th scope="col" className="px-4 py-3">
                                Status
                            </th>
                            <th scope="col" className="px-4 py-3">
                                Aset/Lokasi
                            </th>
                            <th scope="col" className="px-4 py-3">
                                Teknisi
                            </th>
                            <th scope="col" className="px-4 py-3">
                                Dibuat
                            </th>
                            <th scope="col" className="px-4 py-3">
                                Tenggat
                            </th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-200">
                        {rows.map((row) => (
                            <tr key={row.id} className="hover:bg-gray-50">
                                <td className="px-4 py-3 whitespace-nowrap">
                                    <Link
                                        href={`/work-orders/${row.id}`}
                                        className={cx(linkClass, 'font-mono tabular-nums')}
                                    >
                                        {row.ticket_number}
                                    </Link>
                                </td>
                                <td className="max-w-xs px-4 py-3 break-words text-gray-900">{row.title}</td>
                                <td className="px-4 py-3">
                                    <WorkOrderTypeBadge type={row.type} />
                                </td>
                                <td className="px-4 py-3">
                                    <PriorityBadge priority={row.priority} />
                                </td>
                                <td className="px-4 py-3">
                                    <WorkOrderStatusBadge status={row.status} />
                                </td>
                                <td className="max-w-xs px-4 py-3 text-gray-700">
                                    <AssetOrLocation row={row} />
                                </td>
                                <td className="px-4 py-3 text-gray-700">{row.assignee?.name ?? '—'}</td>
                                <td className="px-4 py-3 whitespace-nowrap text-gray-700 tabular-nums">
                                    {formatDate(row.created_at)}
                                </td>
                                <td className="px-4 py-3 whitespace-nowrap">
                                    <DueDate row={row} />
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </TableWrapper>
            </div>

            <ul className="flex flex-col gap-3 md:hidden">
                {rows.map((row) => (
                    <li key={row.id} className="rounded-lg border border-gray-200 bg-white p-4">
                        <Link
                            href={`/work-orders/${row.id}`}
                            className={cx(
                                linkClass,
                                'inline-flex min-h-11 items-center font-mono text-sm tabular-nums',
                            )}
                        >
                            {row.ticket_number}
                        </Link>
                        <p className="text-sm font-medium break-words text-gray-900">{row.title}</p>
                        <div className="mt-2 flex flex-wrap gap-1.5">
                            <WorkOrderStatusBadge status={row.status} />
                            <PriorityBadge priority={row.priority} />
                            <WorkOrderTypeBadge type={row.type} />
                        </div>
                        <dl className="mt-3 grid grid-cols-1 gap-2 text-sm">
                            <div className="min-w-0">
                                <dt className="text-gray-600">Aset/Lokasi</dt>
                                <dd className="text-gray-900">
                                    <AssetOrLocation row={row} />
                                </dd>
                            </div>
                            <div>
                                <dt className="text-gray-600">Teknisi</dt>
                                <dd className="text-gray-900">{row.assignee?.name ?? '—'}</dd>
                            </div>
                            <div className="grid grid-cols-2 gap-2">
                                <div>
                                    <dt className="text-gray-600">Dibuat</dt>
                                    <dd className="text-gray-900 tabular-nums">{formatDate(row.created_at)}</dd>
                                </div>
                                <div>
                                    <dt className="text-gray-600">Tenggat</dt>
                                    <dd>
                                        <DueDate row={row} />
                                    </dd>
                                </div>
                            </div>
                        </dl>
                    </li>
                ))}
            </ul>
        </>
    );
}

export default function Index({ filters, options, summary, top_assets, work_orders }: ReportsIndexProps) {
    const exportQuery = queryString(filters);

    return (
        <>
            <Head title="Laporan" />
            <PageHeader
                title="Laporan"
                description={`Work order berdasarkan tanggal dibuat, rentang aktif: ${rangeText(filters)}.`}
                actions={
                    <LinkButton
                        external
                        variant="secondary"
                        href={`/reports/export${exportQuery === '' ? '' : `?${exportQuery}`}`}
                        leadingIcon={<Icon name="download" size="sm" />}
                    >
                        Unduh CSV
                    </LinkButton>
                }
            />

            <ReportFilters filters={filters} options={options} />

            <div className="flex flex-col gap-8">
                <section aria-labelledby="report-summary">
                    <h2 id="report-summary" className="mb-3 text-base font-semibold text-gray-900">
                        Ringkasan
                    </h2>
                    <Deferred
                        data="summary"
                        fallback={
                            <div className="flex flex-col gap-4">
                                <SkeletonCards count={6} label="Memuat ringkasan…" />
                                <SkeletonText lines={4} className="rounded-lg border border-gray-200 bg-white p-4" />
                            </div>
                        }
                        rescue={
                            <Alert tone="error" title="Ringkasan tidak dapat dimuat.">
                                Muat ulang halaman untuk mencoba lagi. Daftar work order di bawah tetap dapat dipakai.
                            </Alert>
                        }
                    >
                        {summary && (
                            <div className="flex flex-col gap-4">
                                <Summary summary={summary} />
                                <Breakdown summary={summary} />
                            </div>
                        )}
                    </Deferred>
                </section>

                <Card
                    padding="none"
                    title="Aset paling sering rusak"
                    description="Berdasarkan work order korektif pada rentang dan filter aktif."
                >
                    <Deferred
                        data="top_assets"
                        fallback={<SkeletonText lines={5} label="Memuat daftar aset…" className="p-4" />}
                        rescue={
                            <div className="p-4">
                                <Alert tone="error">
                                    Daftar aset tidak dapat dimuat. Muat ulang halaman untuk mencoba lagi.
                                </Alert>
                            </div>
                        }
                    >
                        {top_assets && <TopAssets assets={top_assets} />}
                    </Deferred>
                </Card>

                <section aria-labelledby="report-work-orders">
                    <div className="mb-3 flex flex-wrap items-baseline justify-between gap-2">
                        <h2 id="report-work-orders" className="text-base font-semibold text-gray-900">
                            Daftar work order
                        </h2>
                        <p className="text-sm text-gray-600 tabular-nums">
                            {formatNumber(work_orders.total)} work order
                        </p>
                    </div>
                    <WorkOrderList rows={work_orders.data} />
                    <div className="mt-4">
                        <Pagination paginator={work_orders} />
                    </div>
                </section>
            </div>
        </>
    );
}
