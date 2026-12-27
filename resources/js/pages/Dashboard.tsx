import { Deferred, Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import WorkOrderList, { WorkListCard } from '@/components/dashboard/WorkOrderList';
import Alert from '@/components/ui/Alert';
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
import type { AssetStats, AssetStatus, DashboardKpi, DashboardTopAsset, DashboardWorkList, Permissions } from '@/types';

interface Props {
    user_name: string;
    stats?: AssetStats;
    kpi?: DashboardKpi;
    top_assets?: DashboardTopAsset[];
    /** The server sends exactly one of these, depending on the role. */
    attention?: DashboardWorkList;
    my_work?: DashboardWorkList;
    recent_reports?: DashboardWorkList;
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

interface ListConfig {
    /** The dashboard prop the server sends for this role. */
    name: 'attention' | 'my_work' | 'recent_reports';
    title: string;
    description: string;
    linkLabel: string;
    emptyTitle: string;
    emptyDescription: string;
    showAssignee?: boolean;
}

interface Context {
    description: string;
    /** Describes whose work orders the KPI counts. */
    scope: string;
    actions?: ReactNode;
    list?: ListConfig;
}

// Chosen from permission flags only; the server decides what each flag means per role.
function contextFor(can: Permissions): Context {
    if (can.manage_work_orders) {
        return {
            description: 'Ringkasan operasional.',
            scope: 'Semua work order yang belum selesai',
            list: {
                name: 'attention',
                title: 'Perlu perhatian',
                description: 'Work order yang terlambat atau berprioritas darurat dan belum selesai.',
                linkLabel: 'Semua work order',
                emptyTitle: 'Tidak ada yang perlu perhatian.',
                emptyDescription: 'Belum ada work order terlambat atau darurat.',
                showAssignee: true,
            },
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
            list: {
                name: 'my_work',
                title: 'Pekerjaan saya hari ini',
                description: 'Semua pekerjaan Anda yang belum selesai, paling mendesak di atas.',
                linkLabel: 'Semua pekerjaan',
                emptyTitle: 'Tidak ada pekerjaan terbuka.',
                emptyDescription: 'Work order yang ditugaskan kepada Anda akan muncul di sini.',
            },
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
            list: {
                name: 'recent_reports',
                title: 'Laporan terbaru Anda',
                description: 'Hingga lima laporan terbaru beserta statusnya.',
                linkLabel: 'Semua laporan',
                emptyTitle: 'Anda belum membuat laporan.',
                emptyDescription: 'Gunakan tombol Laporkan kerusakan di atas untuk membuat yang pertama.',
            },
            actions: (
                <LinkButton href="/work-orders/create" leadingIcon={<Icon name="plus" size="sm" />}>
                    Laporkan kerusakan
                </LinkButton>
            ),
        };
    }
    return { description: 'Selamat datang di CMMS.', scope: 'Work order yang belum selesai' };
}

export default function Dashboard(props: Props) {
    const { user_name, stats, kpi, top_assets } = props;
    const { can } = usePage().props.auth;
    const context = contextFor(can);
    const list = context.list;
    const listData = list && props[list.name];
    // Mirrors the server: stats and top_assets are only deferred for users who may view asset details.
    const showAssets = can.view_asset_details;

    return (
        <>
            <Head title="Dashboard" />
            <PageHeader title={`Halo, ${user_name}`} description={context.description} actions={context.actions} />

            <div className="flex flex-col gap-8">
                <section aria-labelledby="kpi-heading">
                    <h2 id="kpi-heading" className="mb-3 text-base font-semibold text-gray-900">
                        Ringkasan pekerjaan
                    </h2>
                    <Deferred data="kpi" fallback={<SkeletonCards count={2} label="Memuat ringkasan pekerjaan…" />}>
                        {kpi && <KpiGrid kpi={kpi} can={can} scope={context.scope} />}
                    </Deferred>
                </section>

                {list && (
                    <WorkListCard title={list.title} description={list.description} linkLabel={list.linkLabel}>
                        <ListData name={list.name}>
                            {listData && (
                                <WorkOrderList
                                    list={listData}
                                    showAssignee={list.showAssignee}
                                    emptyTitle={list.emptyTitle}
                                    emptyDescription={list.emptyDescription}
                                />
                            )}
                        </ListData>
                    </WorkListCard>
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

function ListData({ name, children }: { name: string; children: ReactNode }) {
    return (
        <Deferred
            data={name}
            fallback={<SkeletonText lines={4} label="Memuat daftar work order…" className="p-4 md:px-6" />}
            rescue={
                <div className="p-4 md:px-6">
                    <Alert tone="error">Daftar tidak dapat dimuat. Muat ulang halaman untuk mencoba lagi.</Alert>
                </div>
            }
        >
            {children}
        </Deferred>
    );
}

function KpiGrid({ kpi, can, scope }: { kpi: DashboardKpi; can: Permissions; scope: string }) {
    const href = can.view_work_orders ? '/work-orders' : undefined;
    const overdue = kpi.overdue_work_orders > 0;

    return (
        <div className="flex flex-col gap-3">
            <div className="grid grid-cols-2 gap-3 sm:gap-4">
                <PrimaryKpi label="Work order aktif" value={kpi.active_work_orders} description={scope} href={href} />
                <PrimaryKpi
                    label="Terlambat"
                    value={kpi.overdue_work_orders}
                    description={overdue ? 'Melewati tenggat dan belum selesai' : 'Tidak ada yang terlambat'}
                    href={href}
                    alarm={overdue}
                />
            </div>
            <dl className="flex flex-col divide-y divide-gray-200 rounded-lg border border-gray-200 bg-white sm:flex-row sm:divide-x sm:divide-y-0">
                <SecondaryKpi
                    label="Selesai bulan ini"
                    value={formatNumber(kpi.completed_this_month)}
                    hint="Berdasarkan tanggal selesai (WIB)"
                />
                {can.view_schedules && (
                    <SecondaryKpi
                        label="MTTR bulan ini"
                        value={formatHours(kpi.mttr_hours)}
                        hint={
                            kpi.mttr_hours === null
                                ? 'Belum ada perbaikan korektif selesai bulan ini'
                                : 'Rata-rata waktu perbaikan korektif'
                        }
                    />
                )}
                {kpi.pm_due_soon !== undefined && (
                    <SecondaryKpi
                        label="Jadwal PM ≤ 7 hari"
                        value={formatNumber(kpi.pm_due_soon)}
                        hint="Jadwal aktif, termasuk yang sudah jatuh tempo"
                        href="/maintenance-schedules?status=active"
                        warn={kpi.pm_due_soon > 0}
                    />
                )}
            </dl>
        </div>
    );
}

function PrimaryKpi({
    label,
    value,
    description,
    href,
    alarm = false,
}: {
    label: string;
    value: number;
    description: string;
    href?: string;
    alarm?: boolean;
}) {
    const body = (
        <>
            <span
                className={cx(
                    'flex items-center gap-1.5 text-sm font-medium',
                    alarm ? 'text-red-700' : 'text-gray-600',
                )}
            >
                {alarm && <Icon name="alert" size="sm" />}
                {label}
            </span>
            <span
                className={cx(
                    'mt-1 block text-4xl font-semibold tracking-tight tabular-nums sm:text-5xl',
                    alarm ? 'text-red-700' : 'text-gray-900',
                )}
            >
                {formatNumber(value)}
            </span>
            <span className="mt-1 block text-sm text-gray-600">{description}</span>
        </>
    );
    const box = cx(
        'block rounded-lg border p-4 md:p-6',
        alarm ? 'border-red-200 bg-red-50' : 'border-gray-200 bg-white',
    );

    return href ? (
        <Link href={href} className={cx(box, focusRing, alarm ? 'hover:border-red-300' : 'hover:border-brand-600')}>
            {body}
        </Link>
    ) : (
        <div className={box}>{body}</div>
    );
}

function SecondaryKpi({
    label,
    value,
    hint,
    href,
    warn = false,
}: {
    label: string;
    value: string;
    hint?: string;
    href?: string;
    warn?: boolean;
}) {
    return (
        <div className="min-w-0 flex-1 px-4 py-3 md:px-6">
            <dt className="flex items-center gap-1.5 text-sm text-gray-600">
                {warn && <Icon name="alert" size="sm" className="text-orange-600" />}
                {label}
            </dt>
            <dd className="mt-0.5">
                {href ? (
                    <Link
                        href={href}
                        className={cx(
                            'rounded-sm text-xl font-semibold text-brand-700 underline underline-offset-4 tabular-nums',
                            focusRing,
                        )}
                    >
                        {value}
                    </Link>
                ) : (
                    <span className="text-xl font-semibold text-gray-900 tabular-nums">{value}</span>
                )}
                {hint && <span className="mt-0.5 block text-xs text-gray-600">{hint}</span>}
            </dd>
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
