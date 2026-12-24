import { Deferred, Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import Card from '@/components/ui/Card';
import { cx, focusRing, type Tone } from '@/components/ui/classes';
import EmptyState from '@/components/ui/EmptyState';
import Icon from '@/components/ui/Icon';
import LinkButton from '@/components/ui/LinkButton';
import PageHeader from '@/components/ui/PageHeader';
import { SkeletonCards, SkeletonText } from '@/components/ui/Skeleton';
import StatCard from '@/components/ui/StatCard';
import { formatHours, formatNumber } from '@/lib/format';
import { assetStatusLabels } from '@/lib/labels';
import type { AssetStats, AssetStatus, DashboardKpi, DashboardTopAsset, Permissions } from '@/types';

interface Props {
    user_name: string;
    stats?: AssetStats;
    kpi?: DashboardKpi;
    top_assets?: DashboardTopAsset[];
}

const statuses: AssetStatus[] = ['operational', 'maintenance', 'down', 'retired'];

const statusTones: Record<AssetStatus, Tone> = {
    operational: 'green',
    maintenance: 'yellow',
    down: 'red',
    retired: 'gray',
};

// Must match handlers/dashboard topAssetsDays.
const topAssetsDays = 90;

interface Context {
    description: string;
    /** Describes whose work orders the KPI counts. */
    scope: string;
    actions?: ReactNode;
}

// Chosen from permission flags only; the server decides what each flag means per role.
function contextFor(can: Permissions): Context {
    if (can.manage_work_orders) {
        return {
            description: 'Ringkasan operasional.',
            scope: 'Semua work order yang belum selesai',
            actions: (
                <>
                    {can.create_work_orders && (
                        <LinkButton href="/work-orders/create" leadingIcon={<Icon name="plus" size="sm" />}>
                            Buat laporan
                        </LinkButton>
                    )}
                    {can.view_reports && (
                        <LinkButton href="/reports" variant="secondary" leadingIcon={<Icon name="chart" size="sm" />}>
                            Laporan
                        </LinkButton>
                    )}
                </>
            ),
        };
    }
    if (can.view_schedules && !can.manage_schedules) {
        return {
            description: 'Pekerjaan dan jadwal yang ditugaskan kepada Anda.',
            scope: 'Ditugaskan kepada Anda',
            actions: (
                <>
                    {can.view_work_orders && (
                        <LinkButton href="/work-orders" leadingIcon={<Icon name="wrench" size="sm" />}>
                            Lihat pekerjaan saya
                        </LinkButton>
                    )}
                    <LinkButton
                        href="/maintenance-schedules"
                        variant="secondary"
                        leadingIcon={<Icon name="calendar" size="sm" />}
                    >
                        Jadwal PM
                    </LinkButton>
                </>
            ),
        };
    }
    if (can.create_work_orders) {
        return {
            description: 'Pantau laporan kerusakan Anda.',
            scope: 'Laporan Anda yang belum selesai',
            actions: (
                <LinkButton href="/work-orders/create" leadingIcon={<Icon name="plus" size="sm" />}>
                    Laporkan kerusakan
                </LinkButton>
            ),
        };
    }
    return { description: 'Selamat datang di CMMS.', scope: 'Work order yang belum selesai' };
}

export default function Dashboard({ user_name, stats, kpi, top_assets }: Props) {
    const { can } = usePage().props.auth;
    const context = contextFor(can);
    // Mirrors the server: stats and top_assets are only deferred for users who may view asset details.
    const showAssets = can.view_asset_details;
    // MTTR and the PM count are only filled in for users who can view schedules.
    const kpiCount = can.view_schedules ? 5 : 3;

    return (
        <>
            <Head title="Dashboard" />
            <PageHeader title={`Halo, ${user_name}`} description={context.description} actions={context.actions} />

            <div className="flex flex-col gap-8">
                <section aria-labelledby="kpi-heading">
                    <h2 id="kpi-heading" className="mb-3 text-base font-semibold text-gray-900">
                        Ringkasan pekerjaan
                    </h2>
                    <Deferred
                        data="kpi"
                        fallback={<SkeletonCards count={kpiCount} label="Memuat ringkasan pekerjaan…" />}
                    >
                        {kpi && <KpiGrid kpi={kpi} can={can} scope={context.scope} />}
                    </Deferred>
                </section>

                {/* Reporters see no asset panels, so point them to the full list of their reports instead. */}
                {!showAssets && can.view_work_orders && (
                    <Card
                        title="Laporan Anda"
                        description="Lihat status, teknisi yang menangani, dan riwayat setiap laporan yang pernah Anda buat."
                        actions={
                            <LinkButton
                                href="/work-orders"
                                variant="secondary"
                                leadingIcon={<Icon name="wrench" size="sm" />}
                            >
                                Lihat semua laporan
                            </LinkButton>
                        }
                    />
                )}

                {showAssets && (
                    <section aria-labelledby="asset-stats-heading">
                        <h2 id="asset-stats-heading" className="mb-3 text-base font-semibold text-gray-900">
                            Ringkasan aset per status
                        </h2>
                        <Deferred data="stats" fallback={<SkeletonCards count={4} label="Memuat ringkasan aset…" />}>
                            {stats && <StatsGrid stats={stats} />}
                        </Deferred>
                    </section>
                )}

                {showAssets && (
                    <Card
                        padding="none"
                        title="Aset paling sering rusak"
                        description={`Berdasarkan work order korektif dalam ${topAssetsDays} hari terakhir.`}
                    >
                        <Deferred
                            data="top_assets"
                            fallback={<SkeletonText lines={5} label="Memuat daftar aset…" className="p-4" />}
                        >
                            {top_assets && <TopAssets assets={top_assets} />}
                        </Deferred>
                    </Card>
                )}
            </div>
        </>
    );
}

function KpiGrid({ kpi, can, scope }: { kpi: DashboardKpi; can: Permissions; scope: string }) {
    const list = (href: string) => (can.view_work_orders ? href : undefined);
    const showMttr = can.view_schedules;
    const showPm = kpi.pm_due_soon !== undefined;
    const wide = showMttr || showPm;

    return (
        <div
            className={cx(
                'grid grid-cols-1 gap-4 sm:grid-cols-2',
                wide ? 'lg:grid-cols-3 2xl:grid-cols-5' : 'lg:grid-cols-3',
            )}
        >
            <StatCard
                label="Work order aktif"
                value={formatNumber(kpi.active_work_orders)}
                description={scope}
                href={list('/work-orders')}
            />
            <StatCard
                label="Terlambat"
                value={formatNumber(kpi.overdue_work_orders)}
                description={
                    kpi.overdue_work_orders > 0 ? 'Melewati tenggat dan belum selesai' : 'Tidak ada yang terlambat'
                }
                tone={kpi.overdue_work_orders > 0 ? 'red' : undefined}
                href={list('/work-orders')}
            />
            <StatCard
                label="Selesai bulan ini"
                value={formatNumber(kpi.completed_this_month)}
                description="Berdasarkan tanggal selesai (WIB)"
            />
            {showMttr && (
                <StatCard
                    label="MTTR bulan ini"
                    value={formatHours(kpi.mttr_hours)}
                    description={
                        kpi.mttr_hours === null
                            ? 'Belum ada perbaikan korektif selesai bulan ini'
                            : 'Rata-rata waktu perbaikan korektif'
                    }
                />
            )}
            {showPm && (
                <StatCard
                    label="Jadwal PM ≤ 7 hari"
                    value={formatNumber(kpi.pm_due_soon)}
                    description="Jadwal aktif, termasuk yang sudah jatuh tempo"
                    tone={(kpi.pm_due_soon ?? 0) > 0 ? 'orange' : undefined}
                    href="/maintenance-schedules?status=active"
                />
            )}
        </div>
    );
}

function StatsGrid({ stats }: { stats: AssetStats }) {
    return (
        <div className="grid grid-cols-2 gap-3 sm:gap-4 xl:grid-cols-4">
            {statuses.map((status) => (
                <StatCard
                    key={status}
                    label={assetStatusLabels[status]}
                    value={formatNumber(stats[status] ?? 0)}
                    tone={statusTones[status]}
                    href={`/assets?status=${status}`}
                />
            ))}
        </div>
    );
}

const linkClass = cx('rounded-sm font-medium text-gray-900 hover:underline', focusRing);

function TopAssets({ assets }: { assets: DashboardTopAsset[] }) {
    if (assets.length === 0) {
        return (
            <EmptyState
                icon="wrench"
                title="Belum ada kerusakan tercatat."
                description={`Tidak ada work order korektif dalam ${topAssetsDays} hari terakhir.`}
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
                                Kerusakan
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
                                <td className="px-4 py-3 break-words text-gray-700">
                                    {asset.location ? asset.location.name : '—'}
                                </td>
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
