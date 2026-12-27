import { Link } from '@inertiajs/react';
import Badge, { PriorityBadge, WorkOrderStatusBadge } from '@/components/Badge';
import Card from '@/components/ui/Card';
import { cx, focusRing } from '@/components/ui/classes';
import EmptyState from '@/components/ui/EmptyState';
import Icon from '@/components/ui/Icon';
import LinkButton from '@/components/ui/LinkButton';
import { formatDate, formatNumber } from '@/lib/format';
import type { DashboardWorkList, WorkOrderRow } from '@/types';

interface Props {
    list: DashboardWorkList;
    emptyTitle: string;
    emptyDescription: string;
    /** Admin lists show who is handling each ticket. */
    showAssignee?: boolean;
}

/** Rows of one dashboard list; each row is a single link to its work order. */
export default function WorkOrderList({ list, emptyTitle, emptyDescription, showAssignee = false }: Props) {
    if (list.items.length === 0) {
        return <EmptyState icon="check" title={emptyTitle} description={emptyDescription} className="py-6" />;
    }

    const hidden = list.total - list.items.length;

    return (
        <>
            <ul className="divide-y divide-gray-200">
                {list.items.map((row) => (
                    <li key={row.id}>
                        <Link
                            href={`/work-orders/${row.id}`}
                            className={cx(
                                'flex flex-col gap-2 px-4 py-3 hover:bg-gray-50 focus-visible:ring-inset sm:flex-row sm:items-center sm:justify-between sm:gap-4 md:px-6',
                                focusRing,
                            )}
                        >
                            <span className="min-w-0">
                                <span className="block truncate text-sm font-semibold text-gray-900" title={row.title}>
                                    {row.title}
                                </span>
                                <span className="mt-0.5 block text-sm text-gray-600">
                                    <span className="font-mono text-xs tabular-nums">{row.ticket_number}</span>
                                    {' · '}
                                    {row.asset?.name ?? row.location?.name}
                                    {showAssignee && ` · ${row.assignee?.name ?? 'Belum ditugaskan'}`}
                                </span>
                            </span>
                            <Meta row={row} />
                        </Link>
                    </li>
                ))}
            </ul>
            {hidden > 0 && (
                <p className="border-t border-gray-200 px-4 py-3 text-sm text-gray-600 md:px-6">
                    {formatNumber(hidden)} lainnya tidak ditampilkan.
                </p>
            )}
        </>
    );
}

function Meta({ row }: { row: WorkOrderRow }) {
    return (
        <span className="flex shrink-0 flex-wrap items-center gap-1.5">
            {row.due_date && (
                <span className={cx('mr-1 text-sm', row.is_overdue ? 'font-medium text-red-700' : 'text-gray-600')}>
                    Tenggat {formatDate(row.due_date)}
                </span>
            )}
            {row.is_overdue && (
                <Badge tone="red" dot>
                    Terlambat
                </Badge>
            )}
            <PriorityBadge priority={row.priority} />
            <WorkOrderStatusBadge status={row.status} />
        </span>
    );
}

/** The card around a list, with a link to the full, unfiltered work order page. */
export function WorkListCard({
    title,
    description,
    linkLabel,
    children,
}: {
    title: string;
    description: string;
    linkLabel: string;
    children: React.ReactNode;
}) {
    return (
        <Card
            padding="none"
            title={title}
            description={description}
            actions={
                <LinkButton href="/work-orders" variant="secondary" leadingIcon={<Icon name="wrench" size="sm" />}>
                    {linkLabel}
                </LinkButton>
            }
        >
            {children}
        </Card>
    );
}
