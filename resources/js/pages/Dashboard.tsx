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
    linkHref: string;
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
                linkLabel: 'Lihat semua yang perlu perhatian',
                linkHref: '/work-orders?view=attention',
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
                title: 'Pekerjaan aktif saya',
                description: 'Semua pekerjaan Anda yang belum selesai, paling mendesak di atas.',
                linkLabel: 'Lihat semua pekerjaan aktif',
                linkHref: '/work-orders?view=active',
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
                linkLabel: 'Lihat semua laporan',
                linkHref: '/work-orders',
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
            <PageHeader
                className="rounded-xl border border-border bg-linear-to-br from-surface via-surface to-selected/70 p-4 shadow-xs sm:p-6 dark:to-selected/50"
                title={
                    <span className="block">
                        <span className="block text-xs font-semibold tracking-[0.16em] text-selected-ink uppercase">
                            Pusat kendali pemeliharaan
                        </span>
                        <span className="mt-2 block">Halo, {user_name}</span>
                    </span>
                }
                description={context.description}
                actions={context.actions}
            />

            <div className="flex flex-col gap-6">
                <section aria-labelledby="kpi-heading">
                    <h2 id="kpi-heading" className="mb-3 text-lg font-semibold text-ink">
                        Ringkasan pekerjaan
                    </h2>
                    <Deferred data="kpi" fallback={<SkeletonCards count={2} label="Memuat ringkasan pekerjaan…" />}>
                        {kpi && <KpiGrid kpi={kpi} can={can} scope={context.scope} />}
                    </Deferred>
                </section>

                {list && (
                    <WorkListCard
                        title={list.title}
                        description={list.description}
                        linkLabel={list.linkLabel}
                        linkHref={list.linkHref}
                    >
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
                        <h2 id="asset-stats-heading" className="mb-3 text-lg font-semibold text-ink">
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
    const overdue = kpi.overdue_work_orders > 0;
    const activeHref = can.view_work_orders ? '/work-orders?view=active' : undefined;
    const overdueHref = can.view_work_orders ? '/work-orders?view=overdue' : undefined;
    const completedHref = can.view_work_orders ? '/work-orders?view=completed_this_month' : undefined;
    const mttrHref = can.view_work_orders ? '/work-orders?view=mttr_this_month' : undefined;

    return (
        <div className="flex flex-col gap-3">
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 sm:gap-4">
                <PrimaryKpi
                    label="Work order aktif"
                    value={kpi.active_work_orders}
                    description={scope}
                    href={activeHref}
                    actionLabel="Lihat pekerjaan aktif"
                />
                <PrimaryKpi
                    label="Terlambat"
                    value={kpi.overdue_work_orders}
                    description={overdue ? 'Melewati tenggat dan belum selesai' : 'Tidak ada yang terlambat'}
                    href={overdueHref}
                    actionLabel="Lihat work order terlambat"
                    alarm={overdue}
                />
            </div>
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
                <SecondaryKpi
                    label="Selesai bulan ini"
                    value={formatNumber(kpi.completed_this_month)}
                    hint="Berdasarkan tanggal selesai (WIB)"
                    href={completedHref}
                    actionLabel="Lihat yang selesai"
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
                        href={kpi.mttr_hours === null ? undefined : mttrHref}
                        actionLabel="Lihat sumber MTTR"
                    />
                )}
                {kpi.pm_due_soon !== undefined && (
                    <SecondaryKpi
                        label="Jadwal PM ≤ 7 hari"
                        value={formatNumber(kpi.pm_due_soon)}
                        hint="Jadwal aktif, termasuk yang sudah jatuh tempo"
                        href="/maintenance-schedules?status=active&due=next_7_days"
                        actionLabel="Lihat jadwal PM"
                        warn={kpi.pm_due_soon > 0}
                    />
                )}
            </div>
        </div>
    );
}

function PrimaryKpi({
    label,
    value,
    description,
    href,
    actionLabel,
    alarm = false,
}: {
    label: string;
    value: number;
    description: string;
    href?: string;
    actionLabel: string;
    alarm?: boolean;
}) {
    const content = (
        <>
            <span
                className={cx(
                    'flex items-center gap-1.5 text-sm font-medium',
                    alarm ? 'text-status-danger' : 'text-muted',
                )}
            >
                {alarm && <Icon name="alert" size="sm" />}
                {label}
            </span>
            <span
                className={cx(
                    'mt-2 block text-4xl leading-none font-semibold tracking-tight tabular-nums sm:text-5xl',
                    alarm ? 'text-status-danger' : 'text-ink',
                )}
            >
                {formatNumber(value)}
            </span>
            <span className="mt-2 block text-sm text-muted">{description}</span>
            {href && (
                <span className="mt-auto inline-flex items-center gap-1 pt-4 text-xs font-semibold text-selected-ink">
                    {actionLabel}
                    <Icon name="chevron-right" size="sm" />
                </span>
            )}
        </>
    );
    const box = cx(
        'flex min-h-44 flex-col rounded-xl border border-border bg-surface p-4 shadow-xs sm:p-5',
        alarm
            ? 'border-l-4 border-l-red-600 dark:border-l-red-400'
            : 'border-l-4 border-l-brand-700 dark:border-l-teal-400',
        href && 'transition duration-150 ease-out hover:bg-subtle hover:shadow-sm motion-reduce:transition-none',
    );

    return href ? (
        <Link href={href} aria-label={`${actionLabel}: ${formatNumber(value)}`} className={cx(box, focusRing)}>
            {content}
        </Link>
    ) : (
        <div className={box}>{content}</div>
    );
}

function SecondaryKpi({
    label,
    value,
    hint,
    href,
    actionLabel,
    warn = false,
}: {
    label: string;
    value: string;
    hint?: string;
    href?: string;
    actionLabel: string;
    warn?: boolean;
}) {
    const content = (
        <>
            <span className="flex items-center gap-1.5 text-sm font-medium text-muted">
                {warn && <Icon name="alert" size="sm" className="text-orange-600 dark:text-orange-300" />}
                {label}
            </span>
            <span className="mt-2 block text-2xl font-semibold text-ink tabular-nums">{value}</span>
            {hint && <span className="mt-1 block text-xs text-muted">{hint}</span>}
            {href && (
                <span className="mt-auto inline-flex items-center gap-1 pt-3 text-xs font-semibold text-selected-ink">
                    {actionLabel}
                    <Icon name="chevron-right" size="sm" />
                </span>
            )}
        </>
    );
    const box = cx(
        'flex min-h-36 flex-col rounded-xl border border-border bg-surface p-4 shadow-xs',
        warn && 'border-l-4 border-l-orange-500 dark:border-l-orange-400',
        href && 'transition duration-150 ease-out hover:bg-subtle hover:shadow-sm motion-reduce:transition-none',
    );

    return href ? (
        <Link href={href} aria-label={`${actionLabel}: ${label} ${value}`} className={cx(box, focusRing)}>
            {content}
        </Link>
    ) : (
        <div className={box}>{content}</div>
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
                    description={
                        <span className="inline-flex items-center gap-1 font-medium text-ink">
                            Lihat aset
                            <Icon name="chevron-right" size="sm" />
                        </span>
                    }
                    tone={statusTones[status]}
                    href={`/assets?status=${status}`}
                    className="min-h-32"
                />
            ))}
        </div>
    );
}

const linkClass = cx('rounded-sm font-medium text-ink hover:underline', focusRing);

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
                <table className="min-w-full divide-y divide-border text-left text-sm">
                    <caption className="sr-only">Aset paling sering rusak</caption>
                    <thead className="bg-subtle text-xs font-semibold tracking-wide text-muted uppercase">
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
                    <tbody className="divide-y divide-border">
                        {assets.map((asset) => (
                            <tr
                                key={asset.id}
                                className="transition-colors duration-150 hover:bg-subtle motion-reduce:transition-none"
                            >
                                <td className="px-4 py-3">
                                    <Link href={`/assets/${asset.id}`} className={linkClass}>
                                        <span className="font-mono text-xs text-muted">{asset.asset_code}</span>
                                        <span className="ml-2 break-words">{asset.name}</span>
                                    </Link>
                                </td>
                                <td className="px-4 py-3 break-words text-muted">
                                    {asset.location ? asset.location.name : '—'}
                                </td>
                                <td className="px-4 py-3 text-right font-medium text-ink tabular-nums">
                                    {formatNumber(asset.failures)}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>

            <ul className="divide-y divide-border md:hidden">
                {assets.map((asset) => (
                    <li key={asset.id} className="flex items-start justify-between gap-3 p-4">
                        <div className="min-w-0">
                            <Link
                                href={`/assets/${asset.id}`}
                                className={cx(linkClass, 'inline-flex min-h-11 flex-col justify-center')}
                            >
                                <span className="font-mono text-xs text-muted">{asset.asset_code}</span>
                                <span className="break-words">{asset.name}</span>
                            </Link>
                            <p className="text-sm break-words text-muted">{asset.location?.name ?? '—'}</p>
                        </div>
                        <p className="shrink-0 text-right text-sm text-muted">
                            <span className="block text-lg font-semibold text-ink tabular-nums">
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
