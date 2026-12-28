import { Head, Link, usePage } from '@inertiajs/react';
import { useRef } from 'react';
import Badge, { PriorityBadge, WorkOrderStatusBadge, WorkOrderTypeBadge } from '@/components/Badge';
import Pagination from '@/components/Pagination';
import TableWrapper from '@/components/TableWrapper';
import Card from '@/components/ui/Card';
import { cx, focusRing } from '@/components/ui/classes';
import EmptyState from '@/components/ui/EmptyState';
import Icon from '@/components/ui/Icon';
import LinkButton from '@/components/ui/LinkButton';
import PageHeader from '@/components/ui/PageHeader';
import WorkOrderFilters, {
    hasActiveFilters,
    type WorkOrderFiltersHandle,
} from '@/components/workorders/WorkOrderFilters';
import { formatDate, formatNumber } from '@/lib/format';
import type {
    Role,
    SortDirection,
    WorkOrderFilters as Filters,
    WorkOrderRow,
    WorkOrderSort,
    WorkOrdersIndexProps,
} from '@/types';

const descriptions: Record<Role, string> = {
    admin: 'Semua laporan kerusakan dan pekerjaan pemeliharaan.',
    technician: 'Work order yang ditugaskan kepada Anda.',
    requester: 'Laporan kerusakan yang Anda buat beserta progresnya.',
};

function OverdueBadge() {
    return (
        <Badge tone="red" dot>
            Terlambat
        </Badge>
    );
}

function DueDate({ row, showBadge = true }: { row: WorkOrderRow; showBadge?: boolean }) {
    if (!row.due_date) {
        return <span className="text-muted">—</span>;
    }
    return (
        <span className="inline-flex flex-wrap items-center gap-1.5">
            <time dateTime={row.due_date} className={row.is_overdue ? 'font-medium text-status-danger' : 'text-ink'}>
                {formatDate(row.due_date)}
            </time>
            {showBadge && row.is_overdue && <OverdueBadge />}
        </span>
    );
}

function AssetOrLocation({ row }: { row: WorkOrderRow }) {
    if (row.asset) {
        return (
            <span className="break-words">
                <span className="font-mono text-xs text-muted">{row.asset.asset_code}</span>{' '}
                <span>{row.asset.name}</span>
            </span>
        );
    }
    if (row.location) {
        return (
            <span className="break-words">
                {row.location.name} <span className="font-mono text-xs text-muted">{row.location.code}</span>
            </span>
        );
    }
    return <span className="text-muted">—</span>;
}

const linkClass = cx('rounded-sm text-ink hover:underline', focusRing);

const sortLabels: Record<WorkOrderSort, string> = {
    ticket_number: 'Tiket',
    priority: 'Prioritas',
    status: 'Status',
    due_date: 'Tenggat',
    created_at: 'Dibuat',
};

const defaultDirections: Record<WorkOrderSort, SortDirection> = {
    ticket_number: 'asc',
    priority: 'desc',
    status: 'asc',
    due_date: 'asc',
    created_at: 'desc',
};

function SortableHeader({
    sort,
    filters,
    onSort,
}: {
    sort: WorkOrderSort;
    filters: Filters;
    onSort: (sort: WorkOrderSort, direction: SortDirection) => void;
}) {
    const active = filters.sort === sort;
    const nextDirection = active ? (filters.direction === 'asc' ? 'desc' : 'asc') : defaultDirections[sort];
    const nextDirectionLabel = nextDirection === 'asc' ? 'menaik' : 'menurun';

    return (
        <th
            scope="col"
            aria-sort={active ? (filters.direction === 'asc' ? 'ascending' : 'descending') : undefined}
            className="px-4 py-3"
        >
            <button
                type="button"
                onClick={() => onSort(sort, nextDirection)}
                className={cx(
                    'inline-flex items-center gap-1 rounded-md text-left hover:text-ink',
                    active ? 'text-ink' : 'text-muted',
                    focusRing,
                )}
            >
                {sortLabels[sort]}
                <Icon
                    name="chevron-down"
                    size="sm"
                    className={cx(
                        'transition-transform motion-reduce:transition-none',
                        active ? 'opacity-100' : 'opacity-45',
                        active && filters.direction === 'asc' && 'rotate-180',
                    )}
                />
                <span className="sr-only">, urutkan {nextDirectionLabel}</span>
            </button>
        </th>
    );
}

export default function Index({ work_orders, status_counts, filters, options, technicians }: WorkOrdersIndexProps) {
    const filtersRef = useRef<WorkOrderFiltersHandle>(null);
    const { auth } = usePage().props;
    const { can } = auth;
    const filtered = hasActiveFilters(filters);
    const rows = work_orders.data;
    const description = auth.user ? descriptions[auth.user.role] : undefined;

    const createAction = can.create_work_orders ? (
        <LinkButton href="/work-orders/create" leadingIcon={<Icon name="plus" size="sm" />}>
            Buat laporan
        </LinkButton>
    ) : undefined;

    return (
        <>
            <Head title="Work Order" />
            <PageHeader
                title="Work Order"
                description={description}
                actions={createAction}
                breadcrumbs={[{ label: 'Dashboard', href: '/dashboard' }, { label: 'Work Order' }]}
            />

            <WorkOrderFilters
                ref={filtersRef}
                filters={filters}
                options={options}
                statusCounts={status_counts}
                technicians={technicians}
                canManage={can.manage_work_orders}
                role={auth.user?.role}
            />

            <p role="status" aria-live="polite" className="mb-3 text-sm text-muted">
                <span className="font-semibold text-ink tabular-nums">{formatNumber(work_orders.total)}</span> work
                order {filtered ? 'cocok dengan filter' : 'ditemukan'}
            </p>

            {rows.length === 0 ? (
                <Card padding="none">
                    {filtered ? (
                        <EmptyState
                            icon="search"
                            title="Tidak ada work order yang cocok dengan filter."
                            description="Ubah kata kunci atau filter, atau reset untuk melihat semua work order."
                            action={
                                <LinkButton
                                    href={`/work-orders?sort=${filters.sort}&direction=${filters.direction}`}
                                    variant="secondary"
                                    leadingIcon={<Icon name="x" size="sm" />}
                                >
                                    Reset filter
                                </LinkButton>
                            }
                        />
                    ) : (
                        <EmptyState
                            icon="wrench"
                            title="Belum ada work order."
                            description={
                                can.create_work_orders
                                    ? 'Laporkan kerusakan pertama agar dapat ditangani teknisi.'
                                    : 'Work order akan muncul di sini setelah dibuat.'
                            }
                            action={createAction}
                        />
                    )}
                </Card>
            ) : (
                <>
                    <div className="hidden md:block">
                        <TableWrapper caption="Daftar work order" stickyHeader maxHeight densityAware>
                            <thead className="bg-subtle text-xs font-semibold tracking-wide text-muted uppercase">
                                <tr>
                                    <SortableHeader
                                        sort="ticket_number"
                                        filters={filters}
                                        onSort={(sort, direction) => filtersRef.current?.sort(sort, direction)}
                                    />
                                    <th scope="col" className="px-4 py-3">
                                        Aset/Lokasi
                                    </th>
                                    <th scope="col" className="px-4 py-3">
                                        Tipe
                                    </th>
                                    <SortableHeader
                                        sort="priority"
                                        filters={filters}
                                        onSort={(sort, direction) => filtersRef.current?.sort(sort, direction)}
                                    />
                                    <SortableHeader
                                        sort="status"
                                        filters={filters}
                                        onSort={(sort, direction) => filtersRef.current?.sort(sort, direction)}
                                    />
                                    <th scope="col" className="px-4 py-3">
                                        Teknisi
                                    </th>
                                    <SortableHeader
                                        sort="due_date"
                                        filters={filters}
                                        onSort={(sort, direction) => filtersRef.current?.sort(sort, direction)}
                                    />
                                    <SortableHeader
                                        sort="created_at"
                                        filters={filters}
                                        onSort={(sort, direction) => filtersRef.current?.sort(sort, direction)}
                                    />
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-border">
                                {rows.map((row) => (
                                    <tr
                                        key={row.id}
                                        className="align-top transition-colors duration-150 hover:bg-subtle motion-reduce:transition-none"
                                    >
                                        <td
                                            className={cx(
                                                'max-w-xs min-w-48 border-l-4 border-l-transparent px-4 py-3',
                                                row.priority === 'urgent' && 'border-l-red-600 dark:border-l-red-400',
                                            )}
                                        >
                                            <p className="font-mono text-xs text-muted tabular-nums">
                                                {row.ticket_number}
                                            </p>
                                            <Link
                                                href={`/work-orders/${row.id}`}
                                                className={cx('mt-0.5 block font-semibold break-words', linkClass)}
                                            >
                                                {row.title}
                                            </Link>
                                        </td>
                                        <td className="max-w-56 px-4 py-3 text-ink">
                                            <AssetOrLocation row={row} />
                                        </td>
                                        <td className="px-4 py-3">
                                            <WorkOrderTypeBadge type={row.type} />
                                        </td>
                                        <td className="px-4 py-3">
                                            <PriorityBadge priority={row.priority} />
                                        </td>
                                        <td className="px-4 py-3">
                                            <WorkOrderStatusBadge status={row.status} />
                                        </td>
                                        <td className="px-4 py-3 break-words text-ink">
                                            {row.assignee ? (
                                                row.assignee.name
                                            ) : (
                                                <span className="text-muted">Belum ditugaskan</span>
                                            )}
                                        </td>
                                        <td className="px-4 py-3 whitespace-nowrap">
                                            <DueDate row={row} />
                                        </td>
                                        <td className="px-4 py-3 whitespace-nowrap text-ink">
                                            <time dateTime={row.created_at}>{formatDate(row.created_at)}</time>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </TableWrapper>
                    </div>

                    <ul className="flex flex-col gap-3 md:hidden" aria-label="Daftar work order">
                        {rows.map((row) => (
                            <li
                                key={row.id}
                                className={cx(
                                    'min-w-0 rounded-xl border border-border bg-surface p-4 shadow-xs',
                                    row.priority === 'urgent' && 'border-l-4 border-l-red-600 dark:border-l-red-400',
                                )}
                            >
                                <p className="font-mono text-xs text-muted tabular-nums">{row.ticket_number}</p>
                                <Link
                                    href={`/work-orders/${row.id}`}
                                    className={cx('mt-0.5 block text-base font-semibold break-words', linkClass)}
                                >
                                    {row.title}
                                </Link>
                                <div className="mt-2 flex flex-wrap gap-1.5">
                                    <WorkOrderStatusBadge status={row.status} />
                                    <PriorityBadge priority={row.priority} />
                                    {row.is_overdue && <OverdueBadge />}
                                </div>
                                <dl className="mt-4 grid grid-cols-[auto_minmax(0,1fr)] gap-x-3 gap-y-2 border-t border-border pt-3 text-sm">
                                    <dt className="text-muted">Tipe</dt>
                                    <dd className="text-ink">
                                        <WorkOrderTypeBadge type={row.type} />
                                    </dd>
                                    <dt className="text-muted">Aset/Lokasi</dt>
                                    <dd className="text-ink">
                                        <AssetOrLocation row={row} />
                                    </dd>
                                    <dt className="text-muted">Teknisi</dt>
                                    <dd className="break-words text-ink">
                                        {row.assignee ? row.assignee.name : 'Belum ditugaskan'}
                                    </dd>
                                    <dt className="text-muted">Tenggat</dt>
                                    <dd>
                                        <DueDate row={row} showBadge={false} />
                                    </dd>
                                    <dt className="text-muted">Dibuat</dt>
                                    <dd className="text-ink">
                                        <time dateTime={row.created_at}>{formatDate(row.created_at)}</time>
                                    </dd>
                                </dl>
                            </li>
                        ))}
                    </ul>
                </>
            )}

            <div className="mt-4">
                <Pagination paginator={work_orders} />
            </div>
        </>
    );
}
