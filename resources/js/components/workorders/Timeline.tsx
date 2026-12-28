import Card from '@/components/ui/Card';
import { cx, fadeIn } from '@/components/ui/classes';
import Icon, { type IconName } from '@/components/ui/Icon';
import { formatDateLong, formatDateTime } from '@/lib/format';
import {
    activityActionLabels,
    assetRestoreLabels,
    assetStatusLabels,
    attachmentKindLabels,
    label,
    priorityLabels,
    rejectOperationLabels,
    rejectReasonLabels,
    workOrderFieldLabels,
    workOrderStatusLabels,
    workOrderTypeLabels,
} from '@/lib/labels';
import type { ActivityAction, ActivityRow, FieldChange, UserRef } from '@/types';

const actionIcons: Record<ActivityAction, IconName> = {
    created: 'plus',
    updated: 'pencil',
    deleted: 'trash',
    activated: 'power',
    deactivated: 'power',
    assigned: 'users',
    status_changed: 'chevron-right',
    asset_status_changed: 'cube',
    attachment_added: 'camera',
    attachment_removed: 'trash',
    rejected_transition: 'alert',
    generated: 'calendar',
    part_used: 'cube',
    part_returned: 'inbox',
    stock_adjusted: 'cube',
};

interface Props {
    /** Newest first, as sent by the server. The page shows a skeleton while this is still deferred. */
    timeline: ActivityRow[];
    /** Used to show technician names for `assigned_to` changes; ids are shown when a name is unknown. */
    technicians?: UserRef[];
}

function isObject(value: unknown): value is Record<string, unknown> {
    return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function formatValue(field: string, value: unknown, technicians: UserRef[]): string {
    if (value === null || value === undefined || value === '') {
        return '-';
    }
    const text = isObject(value) ? JSON.stringify(value) : String(value as string | number | boolean);
    switch (field) {
        case 'status':
            return label(workOrderStatusLabels, text);
        case 'asset_status':
            return label(assetStatusLabels, text);
        case 'priority':
            return label(priorityLabels, text);
        case 'type':
            return label(workOrderTypeLabels, text);
        case 'due_date':
            return formatDateLong(text);
        case 'assigned_to':
            return technicians.find((technician) => String(technician.id) === text)?.name ?? `Pengguna #${text}`;
        case 'operation':
            return label(rejectOperationLabels, text);
        case 'reason':
            return label(rejectReasonLabels, text);
        case 'asset_restore':
            return label(assetRestoreLabels, text);
        case 'attachment':
            return isObject(value) && typeof value.kind === 'string' ? label(attachmentKindLabels, value.kind) : text;
        case 'spare_part':
            return isObject(value) && typeof value.name === 'string'
                ? `${value.name} × ${String(value.quantity)} ${typeof value.unit === 'string' ? value.unit : ''}`.trim()
                : text;
        default:
            return text;
    }
}

function ChangeLine({ field, change, technicians }: { field: string; change: FieldChange; technicians: UserRef[] }) {
    const oldEmpty = change.old === null || change.old === undefined;
    const next = formatValue(field, change.new, technicians);
    return (
        <li className="text-sm break-words text-gray-700">
            <span className="font-medium text-gray-900">{label(workOrderFieldLabels, field)}:</span>{' '}
            {oldEmpty ? (
                <span className="whitespace-pre-line">{next}</span>
            ) : (
                <span className="whitespace-pre-line">
                    {formatValue(field, change.old, technicians)}{' '}
                    <span aria-hidden="true" className="text-gray-500">
                        →
                    </span>
                    <span className="sr-only">menjadi</span> {next}
                </span>
            )}
        </li>
    );
}

// Rejection entries lead with the reason, then the operation, then whatever else was attempted.
const rejectionOrder = ['reason', 'operation', 'status', 'assigned_to'];

function orderedChanges(entry: ActivityRow): [string, FieldChange][] {
    const changes = Object.entries(entry.changes ?? {});
    if (entry.action !== 'rejected_transition') {
        return changes;
    }
    const rank = (field: string) => {
        const index = rejectionOrder.indexOf(field);
        return index === -1 ? rejectionOrder.length : index;
    };
    return changes.sort(([a], [b]) => rank(a) - rank(b));
}

/** Work order activity, newest first, on a vertical line. Rejected attempts (admin only) are tinted red with their reason. */
export default function Timeline({ timeline, technicians = [] }: Props) {
    return (
        <Card title="Riwayat aktivitas" description="Semua perubahan pada work order ini, terbaru di atas.">
            {timeline.length === 0 ? (
                <p className="text-sm text-gray-600">Belum ada aktivitas.</p>
            ) : (
                <ol className="flex flex-col">
                    {timeline.map((entry, index) => {
                        const rejected = entry.action === 'rejected_transition';
                        const last = index === timeline.length - 1;
                        return (
                            <li
                                key={entry.id}
                                data-rejected={rejected ? 'true' : undefined}
                                // Fades once: when the history first loads, and for entries added later.
                                className={cx('relative flex gap-3', fadeIn, !last && 'pb-5')}
                            >
                                {!last && (
                                    <span
                                        aria-hidden="true"
                                        className="absolute top-8 bottom-0 left-4 w-px -translate-x-1/2 bg-border"
                                    />
                                )}
                                <span
                                    aria-hidden="true"
                                    className={cx(
                                        'relative flex size-8 shrink-0 items-center justify-center rounded-full ring-4 ring-surface',
                                        rejected
                                            ? 'bg-red-100 text-red-700 dark:bg-red-950/70 dark:text-red-200'
                                            : 'bg-subtle text-muted',
                                    )}
                                >
                                    <Icon name={actionIcons[entry.action] ?? 'info'} size="sm" />
                                </span>
                                <div
                                    className={cx(
                                        'min-w-0 flex-1',
                                        rejected
                                            ? 'rounded-lg border border-red-200 bg-red-50 px-3 py-2 dark:border-red-900 dark:bg-red-950/50'
                                            : 'pt-1',
                                    )}
                                >
                                    <div className="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-0.5">
                                        <p
                                            className={cx(
                                                'text-sm font-semibold',
                                                rejected ? 'text-red-800' : 'text-gray-900',
                                            )}
                                        >
                                            {label(activityActionLabels, entry.action)}
                                        </p>
                                        <time
                                            dateTime={entry.created_at}
                                            className={cx('text-xs', rejected ? 'text-red-800' : 'text-gray-600')}
                                        >
                                            {formatDateTime(entry.created_at)}
                                        </time>
                                    </div>
                                    <p className={cx('text-xs', rejected ? 'text-red-800' : 'text-gray-600')}>
                                        oleh {entry.user?.name ?? 'Sistem'}
                                    </p>
                                    {entry.changes && Object.keys(entry.changes).length > 0 && (
                                        <ul className="mt-2 flex flex-col gap-1">
                                            {orderedChanges(entry).map(([field, change]) => (
                                                <ChangeLine
                                                    key={field}
                                                    field={field}
                                                    change={change}
                                                    technicians={technicians}
                                                />
                                            ))}
                                        </ul>
                                    )}
                                </div>
                            </li>
                        );
                    })}
                </ol>
            )}
        </Card>
    );
}
