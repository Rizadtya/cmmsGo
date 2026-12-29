import { Deferred, Head, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { CriticalityBadge, StatusBadge, WorkOrderStatusBadge } from '@/components/Badge';
import ConfirmDialog from '@/components/ConfirmDialog';
import Pagination from '@/components/Pagination';
import Alert from '@/components/ui/Alert';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import { cx, focusRing } from '@/components/ui/classes';
import { DescriptionItem, DescriptionList } from '@/components/ui/DescriptionList';
import EmptyState from '@/components/ui/EmptyState';
import Icon from '@/components/ui/Icon';
import LinkButton from '@/components/ui/LinkButton';
import PageHeader from '@/components/ui/PageHeader';
import { SkeletonText } from '@/components/ui/Skeleton';
import { EMPTY, formatDate, formatDateLong, formatDateTime } from '@/lib/format';
import {
    activityActionLabels,
    assetCategoryLabels,
    assetFieldLabels,
    assetStatusLabels,
    criticalityLabels,
    label,
} from '@/lib/labels';
import type {
    ActivityRow,
    AssetDetail,
    AssetWorkOrder,
    FieldChange,
    LocationCrumb,
    Paginated,
    Permissions,
} from '@/types';

interface Props {
    asset: AssetDetail;
    /** From the top-level location down to the asset's own location. */
    location_path: LocationCrumb[];
    /** Only the work orders the signed-in user may list. */
    work_orders: Paginated<AssetWorkOrder>;
    /** Deferred, and never sent to users who may not view asset details. */
    activity?: ActivityRow[];
}

const linkClass = cx('rounded-sm font-medium text-gray-900 underline-offset-2 hover:underline', focusRing);

function formatChangeValue(field: string, value: unknown): string {
    if (value === null || value === undefined || value === '') {
        return EMPTY;
    }
    const text = typeof value === 'string' ? value : JSON.stringify(value);
    switch (field) {
        case 'status':
            return label(assetStatusLabels, text);
        case 'criticality':
            return label(criticalityLabels, text);
        case 'category':
            return label(assetCategoryLabels, text);
        case 'location_id':
            return `#${text}`;
        case 'purchase_date':
        case 'warranty_until':
            return formatDateLong(text);
        default:
            return text;
    }
}

// The "photo" field logs only whether a photo exists, plus "replaced" when one photo replaces another.
function photoChange(change: FieldChange): string {
    if (change.new === 'replaced') {
        return 'Foto diganti';
    }
    const before = change.old === true;
    const after = change.new === true;
    if (!before && after) {
        return 'Foto ditambahkan';
    }
    if (before && !after) {
        return 'Foto dihapus';
    }
    return 'Tanpa foto';
}

function optionalDate(value: string | undefined): string | undefined {
    return value ? formatDateLong(value) : undefined;
}

// Says whose work orders the list holds; the server decides which rows each role gets.
function workOrderScope(can: Permissions): string {
    if (can.manage_work_orders) {
        return 'Semua work order untuk aset ini.';
    }
    return can.view_schedules
        ? 'Work order aset ini yang ditugaskan kepada Anda.'
        : 'Laporan yang Anda buat untuk aset ini.';
}

export default function Show({ asset, location_path, work_orders, activity }: Props) {
    const { can } = usePage().props.auth;
    const [confirming, setConfirming] = useState(false);
    const [processing, setProcessing] = useState(false);
    const [photoMissing, setPhotoMissing] = useState(false);

    function confirmDelete() {
        router.delete(`/assets/${asset.id}`, {
            onStart: () => setProcessing(true),
            onFinish: () => {
                setProcessing(false);
                setConfirming(false);
            },
        });
    }

    return (
        <>
            <Head title={`${asset.asset_code} — ${asset.name}`} />

            <PageHeader
                back={{ href: '/assets', label: 'Kembali ke daftar aset' }}
                title={<span className="break-words">{asset.name}</span>}
                description={
                    <span className="flex flex-wrap items-center gap-2">
                        <span className="font-mono tabular-nums">{asset.asset_code}</span>
                        <StatusBadge status={asset.status} dot />
                        <CriticalityBadge criticality={asset.criticality} />
                    </span>
                }
                actions={
                    can.manage_assets ? (
                        <>
                            <LinkButton
                                href={`/assets/${asset.id}/edit`}
                                variant="secondary"
                                leadingIcon={<Icon name="pencil" size="sm" />}
                            >
                                Ubah
                            </LinkButton>
                            <Button
                                variant="danger"
                                disabled={processing}
                                onClick={() => setConfirming(true)}
                                leadingIcon={<Icon name="trash" size="sm" />}
                            >
                                Hapus
                            </Button>
                        </>
                    ) : undefined
                }
            />

            <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
                <div className="flex min-w-0 flex-col gap-6 lg:col-span-2">
                    <Card title="Informasi aset">
                        <DescriptionList>
                            <DescriptionItem label="Kode aset">
                                <span className="font-mono tabular-nums">{asset.asset_code}</span>
                            </DescriptionItem>
                            <DescriptionItem label="Nama">{asset.name}</DescriptionItem>
                            <DescriptionItem label="Kategori">
                                {label(assetCategoryLabels, asset.category)}
                            </DescriptionItem>
                            <DescriptionItem label="Lokasi">
                                {location_path.length > 0 ? (
                                    <nav aria-label="Jalur lokasi">
                                        <ol className="flex flex-wrap items-center gap-x-1 gap-y-0.5">
                                            {location_path.map((crumb, index) => (
                                                <li key={crumb.id} className="flex items-center gap-1">
                                                    {index > 0 && (
                                                        <span aria-hidden="true" className="text-gray-400">
                                                            ›
                                                        </span>
                                                    )}
                                                    <Link href={`/locations/${crumb.id}`} className={linkClass}>
                                                        {crumb.name}
                                                    </Link>
                                                </li>
                                            ))}
                                        </ol>
                                    </nav>
                                ) : undefined}
                            </DescriptionItem>
                            <DescriptionItem label="Status">
                                <StatusBadge status={asset.status} dot />
                            </DescriptionItem>
                            <DescriptionItem label="Kritikalitas">
                                <CriticalityBadge criticality={asset.criticality} />
                            </DescriptionItem>
                        </DescriptionList>
                    </Card>

                    {can.view_asset_details && (
                        <Card title="Detail tambahan">
                            <DescriptionList>
                                <DescriptionItem label="Merek">{asset.brand}</DescriptionItem>
                                <DescriptionItem label="Model">{asset.model}</DescriptionItem>
                                <DescriptionItem label="Nomor seri">
                                    {asset.serial_number ? (
                                        <span className="font-mono tabular-nums">{asset.serial_number}</span>
                                    ) : undefined}
                                </DescriptionItem>
                                <DescriptionItem label="Tanggal pembelian">
                                    {optionalDate(asset.purchase_date)}
                                </DescriptionItem>
                                <DescriptionItem label="Garansi sampai">
                                    {optionalDate(asset.warranty_until)}
                                </DescriptionItem>
                                <DescriptionItem label="Catatan" full>
                                    {asset.notes ? (
                                        <span className="whitespace-pre-line">{asset.notes}</span>
                                    ) : undefined}
                                </DescriptionItem>
                            </DescriptionList>
                        </Card>
                    )}
                </div>

                <Card title="Foto" className="self-start">
                    {asset.has_photo && !photoMissing ? (
                        <img
                            src={`/assets/${asset.id}/photo`}
                            alt={`Foto aset ${asset.name}`}
                            loading="lazy"
                            onError={() => setPhotoMissing(true)}
                            className="aspect-4/3 w-full rounded-md border border-gray-200 bg-gray-50 object-contain"
                        />
                    ) : (
                        <EmptyState
                            icon="camera"
                            title={photoMissing ? 'Foto tidak tersedia.' : 'Belum ada foto.'}
                            description={
                                photoMissing
                                    ? can.manage_assets
                                        ? 'Unggah foto baru lewat tombol Ubah.'
                                        : 'Berkas foto tidak ditemukan.'
                                    : can.manage_assets
                                      ? 'Tambahkan foto lewat tombol Ubah.'
                                      : undefined
                            }
                            className="py-6"
                        />
                    )}
                </Card>
            </div>

            <Card title="Work order" description={workOrderScope(can)} padding="none" className="mt-6">
                <WorkOrderHistory rows={work_orders.data} />
                {work_orders.last_page > 1 && (
                    <div className="border-t border-gray-200 p-4">
                        <Pagination paginator={work_orders} preserveScroll />
                    </div>
                )}
            </Card>

            {can.view_asset_details && (
                <Card title="Riwayat aktivitas" className="mt-6">
                    <Deferred
                        data="activity"
                        fallback={<SkeletonText lines={4} label="Memuat riwayat aktivitas…" />}
                        rescue={<ActivityError />}
                    >
                        {activity ? <ActivityList entries={activity} /> : <ActivityError />}
                    </Deferred>
                </Card>
            )}

            <ConfirmDialog
                open={confirming}
                title="Hapus aset?"
                message={
                    <>
                        Aset <strong>{asset.name}</strong> ({asset.asset_code}) beserta fotonya akan dihapus permanen.
                        Tindakan ini tidak dapat dibatalkan.
                    </>
                }
                confirmLabel="Hapus aset"
                processing={processing}
                onConfirm={confirmDelete}
                onCancel={() => setConfirming(false)}
            />
        </>
    );
}

function WorkOrderHistory({ rows }: { rows: AssetWorkOrder[] }) {
    if (rows.length === 0) {
        return <EmptyState icon="wrench" title="Belum ada work order." className="py-6" />;
    }
    return (
        <>
            <div className="hidden overflow-x-auto md:block">
                <table className="min-w-full divide-y divide-gray-200 text-left text-sm">
                    <caption className="sr-only">Work order aset ini</caption>
                    <thead className="bg-gray-50 text-xs font-semibold tracking-wide text-gray-600 uppercase">
                        <tr>
                            <th scope="col" className="px-4 py-3">
                                Nomor
                            </th>
                            <th scope="col" className="px-4 py-3">
                                Judul
                            </th>
                            <th scope="col" className="px-4 py-3">
                                Status
                            </th>
                            <th scope="col" className="px-4 py-3">
                                Dibuat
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
                                <td className="px-4 py-3 break-words text-gray-900">{row.title}</td>
                                <td className="px-4 py-3">
                                    <WorkOrderStatusBadge status={row.status} />
                                </td>
                                <td className="px-4 py-3 whitespace-nowrap text-gray-700 tabular-nums">
                                    {formatDate(row.created_at)}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>

            <ul className="divide-y divide-gray-200 md:hidden">
                {rows.map((row) => (
                    <li key={row.id} className="p-4">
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
                        <div className="mt-2 flex flex-wrap items-center gap-2 text-sm text-gray-600">
                            <WorkOrderStatusBadge status={row.status} />
                            <span className="tabular-nums">{formatDate(row.created_at)}</span>
                        </div>
                    </li>
                ))}
            </ul>
        </>
    );
}

function ActivityList({ entries }: { entries: ActivityRow[] }) {
    if (entries.length === 0) {
        return (
            <EmptyState
                icon="clock"
                title="Belum ada riwayat aktivitas."
                description="Perubahan data aset akan tercatat di sini."
                className="py-6"
            />
        );
    }
    return (
        <ol className="divide-y divide-gray-200">
            {entries.map((entry) => (
                <li key={entry.id} className="py-3 text-sm first:pt-0 last:pb-0">
                    <div className="flex flex-col gap-1 sm:flex-row sm:items-baseline sm:justify-between sm:gap-3">
                        <p className="min-w-0 break-words text-gray-900">
                            <span className="font-medium">{label(activityActionLabels, entry.action)}</span>
                            <span className="text-gray-600"> oleh {entry.user?.name ?? 'Pengguna terhapus'}</span>
                        </p>
                        <time dateTime={entry.created_at} className="shrink-0 text-xs text-gray-600 tabular-nums">
                            {formatDateTime(entry.created_at)}
                        </time>
                    </div>
                    {entry.changes && Object.keys(entry.changes).length > 0 && (
                        <ul className="mt-2 space-y-1 break-words text-gray-700">
                            {Object.entries(entry.changes).map(([field, change]) => (
                                <li key={field}>
                                    <span className="text-gray-600">{label(assetFieldLabels, field)}:</span>{' '}
                                    {field === 'photo' ? (
                                        photoChange(change)
                                    ) : (
                                        <>
                                            {formatChangeValue(field, change.old)}
                                            <span aria-hidden="true"> → </span>
                                            <span className="sr-only"> menjadi </span>
                                            {formatChangeValue(field, change.new)}
                                        </>
                                    )}
                                </li>
                            ))}
                        </ul>
                    )}
                </li>
            ))}
        </ol>
    );
}

function ActivityError() {
    return <Alert tone="error">Riwayat aktivitas gagal dimuat. Muat ulang halaman untuk mencoba lagi.</Alert>;
}
