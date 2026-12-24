import { Head, Link, usePage } from '@inertiajs/react';
import Badge, { ActiveBadge, PriorityBadge } from '@/components/Badge';
import ScheduleFilters, { hasActiveFilters, resetScheduleFilters } from '@/components/maintenance/ScheduleFilters';
import Pagination from '@/components/Pagination';
import TableWrapper from '@/components/TableWrapper';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import { cx, focusRing } from '@/components/ui/classes';
import EmptyState from '@/components/ui/EmptyState';
import Icon from '@/components/ui/Icon';
import LinkButton from '@/components/ui/LinkButton';
import PageHeader from '@/components/ui/PageHeader';
import { formatDate, formatNumber } from '@/lib/format';
import { frequencyText } from '@/lib/labels';
import type { ScheduleRow, SchedulesIndexProps } from '@/types';

const linkClass = cx('rounded-sm font-medium break-words text-gray-900 hover:underline', focusRing);

function NextDue({ row }: { row: ScheduleRow }) {
    return (
        <span className="inline-flex flex-wrap items-center gap-1.5">
            <span className={cx('tabular-nums', row.is_due ? 'font-medium text-red-700' : 'text-gray-700')}>
                {formatDate(row.next_due_at)}
            </span>
            {row.is_due && <Badge tone="red">Jatuh tempo</Badge>}
        </span>
    );
}

function AssetOrLocation({ row }: { row: ScheduleRow }) {
    if (row.asset) {
        return (
            <span className="break-words">
                <span className="font-mono text-xs text-gray-600 tabular-nums">{row.asset.asset_code}</span>
                <span className="ml-1">{row.asset.name}</span>
            </span>
        );
    }
    if (row.location) {
        return <span className="break-words">{row.location.name}</span>;
    }
    return <>—</>;
}

export default function Index({ schedules, filters, options, technicians }: SchedulesIndexProps) {
    const { can } = usePage().props.auth;
    const filtered = hasActiveFilters(filters);
    const rows = schedules.data;

    const addButton = can.manage_schedules && (
        <LinkButton href="/maintenance-schedules/create" leadingIcon={<Icon name="plus" size="sm" />}>
            Tambah jadwal
        </LinkButton>
    );

    const empty = filtered ? (
        <EmptyState
            icon="search"
            title="Tidak ada jadwal yang cocok dengan filter."
            description="Ubah kata kunci atau filter, atau tampilkan semua jadwal."
            action={
                <Button variant="secondary" onClick={resetScheduleFilters} leadingIcon={<Icon name="x" size="sm" />}>
                    Reset filter
                </Button>
            }
        />
    ) : (
        <EmptyState
            icon="calendar"
            title="Belum ada jadwal preventive maintenance."
            description={
                can.manage_schedules
                    ? 'Buat jadwal agar work order perawatan dibuat otomatis sesuai frekuensi.'
                    : 'Jadwal yang ditugaskan kepada Anda akan muncul di sini.'
            }
            action={addButton || undefined}
        />
    );

    return (
        <>
            <Head title="Preventive Maintenance" />
            <PageHeader
                title="Preventive Maintenance"
                description={`${formatNumber(schedules.total)} jadwal ditemukan`}
                actions={addButton || undefined}
            />

            <ScheduleFilters
                filters={filters}
                options={options}
                technicians={technicians}
                canManage={can.manage_schedules}
            />

            {rows.length === 0 ? (
                <Card padding="none">{empty}</Card>
            ) : (
                <>
                    <div className="hidden md:block">
                        <TableWrapper caption="Daftar jadwal preventive maintenance">
                            <thead className="bg-gray-50 text-xs font-semibold tracking-wide text-gray-600 uppercase">
                                <tr>
                                    <th scope="col" className="px-4 py-3">
                                        Judul
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Aset/Lokasi
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Frekuensi
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Jatuh tempo berikutnya
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Teknisi
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Prioritas
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Status
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-gray-200">
                                {rows.map((row) => (
                                    <tr key={row.id} className="hover:bg-gray-50">
                                        <td className="max-w-xs px-4 py-3">
                                            <Link href={`/maintenance-schedules/${row.id}`} className={linkClass}>
                                                {row.title}
                                            </Link>
                                        </td>
                                        <td className="max-w-xs px-4 py-3 text-gray-700">
                                            <AssetOrLocation row={row} />
                                        </td>
                                        <td className="px-4 py-3 whitespace-nowrap text-gray-700">
                                            {frequencyText(row.frequency, row.interval_days)}
                                        </td>
                                        <td className="px-4 py-3 whitespace-nowrap">
                                            <NextDue row={row} />
                                        </td>
                                        <td className="px-4 py-3 text-gray-700">{row.assignee?.name ?? '—'}</td>
                                        <td className="px-4 py-3">
                                            <PriorityBadge priority={row.priority} />
                                        </td>
                                        <td className="px-4 py-3">
                                            <ActiveBadge active={row.is_active} />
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
                                    href={`/maintenance-schedules/${row.id}`}
                                    className={cx(linkClass, 'flex min-h-11 items-center text-sm')}
                                >
                                    {row.title}
                                </Link>
                                <div className="mt-1 flex flex-wrap gap-1.5">
                                    <ActiveBadge active={row.is_active} />
                                    <PriorityBadge priority={row.priority} />
                                </div>
                                <dl className="mt-3 grid grid-cols-1 gap-2 text-sm">
                                    <div className="min-w-0">
                                        <dt className="text-gray-600">Aset/Lokasi</dt>
                                        <dd className="text-gray-900">
                                            <AssetOrLocation row={row} />
                                        </dd>
                                    </div>
                                    <div>
                                        <dt className="text-gray-600">Frekuensi</dt>
                                        <dd className="text-gray-900">
                                            {frequencyText(row.frequency, row.interval_days)}
                                        </dd>
                                    </div>
                                    <div>
                                        <dt className="text-gray-600">Jatuh tempo berikutnya</dt>
                                        <dd>
                                            <NextDue row={row} />
                                        </dd>
                                    </div>
                                    <div>
                                        <dt className="text-gray-600">Teknisi</dt>
                                        <dd className="text-gray-900">{row.assignee?.name ?? '—'}</dd>
                                    </div>
                                </dl>
                            </li>
                        ))}
                    </ul>
                </>
            )}

            <div className="mt-4">
                <Pagination paginator={schedules} />
            </div>
        </>
    );
}
