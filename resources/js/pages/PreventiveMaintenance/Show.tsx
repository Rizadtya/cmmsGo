import { Deferred, Head, Link, router } from '@inertiajs/react';
import { useState } from 'react';
import Badge, { ActiveBadge, PriorityBadge, WorkOrderStatusBadge } from '@/components/Badge';
import ConfirmDialog from '@/components/ConfirmDialog';
import Button from '@/components/ui/Button';
import Card from '@/components/ui/Card';
import { cx, focusRing } from '@/components/ui/classes';
import { DescriptionItem, DescriptionList } from '@/components/ui/DescriptionList';
import EmptyState from '@/components/ui/EmptyState';
import Icon from '@/components/ui/Icon';
import LinkButton from '@/components/ui/LinkButton';
import PageHeader from '@/components/ui/PageHeader';
import { SkeletonText } from '@/components/ui/Skeleton';
import { formatDate, formatDateLong, formatDateTime } from '@/lib/format';
import {
    activityActionLabels,
    frequencyText,
    label,
    priorityLabels,
    scheduleFieldLabels,
    scheduleReasonLabels,
} from '@/lib/labels';
import type { ActivityRow, FieldChange, ScheduleShowProps } from '@/types';

type Confirm = 'toggle' | 'delete' | null;

const linkClass = cx('rounded-sm font-medium text-gray-900 hover:underline', focusRing);

export default function ScheduleShow({ schedule, work_orders, visible_work_order_ids, timeline }: ScheduleShowProps) {
    const [confirm, setConfirm] = useState<Confirm>(null);
    const [processing, setProcessing] = useState(false);
    const visibleWorkOrderIDs = new Set(visible_work_order_ids);

    const options = {
        preserveScroll: true,
        onStart: () => setProcessing(true),
        onFinish: () => {
            setProcessing(false);
            setConfirm(null);
        },
    };

    function confirmToggle() {
        const url = `/maintenance-schedules/${schedule.id}/activation`;
        if (schedule.is_active) {
            router.delete(url, options);
        } else {
            router.post(url, {}, options);
        }
    }

    function confirmDelete() {
        router.delete(`/maintenance-schedules/${schedule.id}`, options);
    }

    const { can } = schedule;
    const hasActions = can.update || can.toggle || can.delete;

    return (
        <>
            <Head title={schedule.title} />

            <PageHeader
                title={<span className="break-words">{schedule.title}</span>}
                description={
                    <span className="mt-1 flex flex-wrap items-center gap-2">
                        <ActiveBadge active={schedule.is_active} dot />
                        <PriorityBadge priority={schedule.priority} />
                        {schedule.is_due && <Badge tone="red">Jatuh tempo</Badge>}
                    </span>
                }
                back={{ href: '/maintenance-schedules', label: 'Kembali ke daftar jadwal' }}
            />

            <div className={cx('grid grid-cols-1 gap-6', hasActions && 'lg:grid-cols-[minmax(0,1fr)_18rem]')}>
                <div className="flex min-w-0 flex-col gap-6">
                    <Card title="Ringkasan">
                        <DescriptionList>
                            {schedule.asset && (
                                <DescriptionItem label="Aset">
                                    <Link href={`/assets/${schedule.asset.id}`} className={linkClass}>
                                        <span className="font-mono">{schedule.asset.asset_code}</span> ·{' '}
                                        {schedule.asset.name}
                                    </Link>
                                </DescriptionItem>
                            )}
                            <DescriptionItem label="Lokasi">
                                {schedule.location && `${schedule.location.code} · ${schedule.location.name}`}
                            </DescriptionItem>
                            <DescriptionItem label="Frekuensi">
                                {frequencyText(schedule.frequency, schedule.interval_days)}
                            </DescriptionItem>
                            <DescriptionItem label="Tanggal mulai">
                                {formatDateLong(schedule.start_date)}
                            </DescriptionItem>
                            <DescriptionItem label="Jatuh tempo berikutnya">
                                <span className="inline-flex flex-wrap items-center gap-1.5">
                                    <span className={cx(schedule.is_due && 'font-medium text-red-700')}>
                                        {formatDateLong(schedule.next_due_at)}
                                    </span>
                                    {schedule.is_due && <Badge tone="red">Jatuh tempo</Badge>}
                                </span>
                            </DescriptionItem>
                            <DescriptionItem label="Work order terakhir dibuat">
                                {schedule.last_generated_at
                                    ? formatDateTime(schedule.last_generated_at)
                                    : 'Belum pernah'}
                            </DescriptionItem>
                            <DescriptionItem label="Teknisi">
                                {schedule.assignee?.name ?? 'Tanpa teknisi'}
                            </DescriptionItem>
                            <DescriptionItem label="Dibuat oleh">{schedule.creator?.name}</DescriptionItem>
                        </DescriptionList>
                    </Card>

                    <Card title="Checklist">
                        {schedule.checklist_items.length === 0 ? (
                            <p className="text-sm text-gray-600">Tidak ada checklist.</p>
                        ) : (
                            <ol className="flex flex-col gap-2">
                                {schedule.checklist_items.map((item, index) => (
                                    <li key={`${index}-${item}`} className="flex gap-3 text-sm text-gray-900">
                                        <span
                                            aria-hidden="true"
                                            className="flex size-6 shrink-0 items-center justify-center rounded-full bg-gray-100 text-xs font-medium text-gray-700 tabular-nums"
                                        >
                                            {index + 1}
                                        </span>
                                        <span className="min-w-0 pt-0.5 break-words">{item}</span>
                                    </li>
                                ))}
                            </ol>
                        )}
                    </Card>

                    <Card title="Work order terbaru" padding="none">
                        {work_orders.length === 0 ? (
                            <EmptyState
                                icon="wrench"
                                title="Belum ada work order dari jadwal ini."
                                description="Work order dibuat otomatis saat jadwal jatuh tempo."
                            />
                        ) : (
                            <ul className="divide-y divide-gray-200">
                                {work_orders.map((wo) => (
                                    <li
                                        key={wo.id}
                                        className="flex flex-col gap-2 px-4 py-3 text-sm sm:flex-row sm:items-center sm:justify-between"
                                    >
                                        <div className="min-w-0">
                                            <Link
                                                href={`/work-orders/${wo.id}`}
                                                className={cx(
                                                    linkClass,
                                                    'inline-flex min-h-11 items-center sm:min-h-0',
                                                )}
                                            >
                                                <span className="font-mono tabular-nums">{wo.ticket_number}</span>
                                            </Link>
                                            <p className="break-words text-gray-700">{wo.title}</p>
                                        </div>
                                        <div className="flex shrink-0 flex-wrap items-center gap-3">
                                            <span className="text-gray-600">
                                                Tenggat:{' '}
                                                <span
                                                    className={cx(
                                                        'tabular-nums',
                                                        wo.is_overdue ? 'font-medium text-red-700' : 'text-gray-900',
                                                    )}
                                                >
                                                    {formatDate(wo.due_date)}
                                                </span>
                                            </span>
                                            <WorkOrderStatusBadge status={wo.status} />
                                        </div>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </Card>

                    <Card title="Riwayat aktivitas">
                        <Deferred
                            data="timeline"
                            fallback={<SkeletonText lines={4} label="Memuat riwayat aktivitas…" />}
                        >
                            <TimelineList entries={timeline ?? []} visibleWorkOrderIDs={visibleWorkOrderIDs} />
                        </Deferred>
                    </Card>
                </div>

                {hasActions && (
                    <aside className="order-first lg:order-last lg:self-start">
                        <Card title="Tindakan">
                            <div className="flex flex-col gap-3">
                                {can.update && (
                                    <LinkButton
                                        href={`/maintenance-schedules/${schedule.id}/edit`}
                                        variant="secondary"
                                        leadingIcon={<Icon name="pencil" size="sm" />}
                                        className="w-full"
                                    >
                                        Ubah
                                    </LinkButton>
                                )}
                                {can.toggle && (
                                    <div className="flex flex-col gap-1">
                                        <Button
                                            variant="secondary"
                                            disabled={processing}
                                            onClick={() => setConfirm('toggle')}
                                            leadingIcon={<Icon name="power" size="sm" />}
                                            className="w-full"
                                        >
                                            {schedule.is_active ? 'Nonaktifkan' : 'Aktifkan'}
                                        </Button>
                                        <p className="text-sm text-gray-600">
                                            {schedule.is_active
                                                ? 'Hentikan pembuatan work order untuk sementara.'
                                                : 'Lanjutkan pembuatan work order sesuai jadwal.'}
                                        </p>
                                    </div>
                                )}
                                {can.delete && (
                                    <Button
                                        variant="danger"
                                        disabled={processing}
                                        onClick={() => setConfirm('delete')}
                                        leadingIcon={<Icon name="trash" size="sm" />}
                                        className="w-full"
                                    >
                                        Hapus
                                    </Button>
                                )}
                            </div>
                        </Card>
                    </aside>
                )}
            </div>

            <ConfirmDialog
                open={confirm === 'toggle'}
                title={schedule.is_active ? 'Nonaktifkan jadwal?' : 'Aktifkan jadwal?'}
                message={
                    schedule.is_active
                        ? 'Nonaktifkan jadwal ini? Work order tidak akan dibuat sampai jadwal diaktifkan kembali.'
                        : 'Aktifkan jadwal ini? Work order akan dibuat lagi sesuai jadwal.'
                }
                confirmLabel={schedule.is_active ? 'Nonaktifkan' : 'Aktifkan'}
                destructive={schedule.is_active}
                processing={processing}
                onConfirm={confirmToggle}
                onCancel={() => setConfirm(null)}
            />
            <ConfirmDialog
                open={confirm === 'delete'}
                title="Hapus jadwal?"
                message="Hapus jadwal ini? Tindakan ini tidak dapat dibatalkan."
                confirmLabel="Hapus"
                processing={processing}
                onConfirm={confirmDelete}
                onCancel={() => setConfirm(null)}
            />
        </>
    );
}

function formatValue(field: string, value: unknown): string {
    if (value === null || value === undefined || value === '') {
        return '—';
    }
    const text = typeof value === 'object' ? JSON.stringify(value) : String(value as string | number | boolean);
    switch (field) {
        case 'frequency':
            return frequencyText(text as Parameters<typeof frequencyText>[0]);
        case 'priority':
            return label(priorityLabels, text);
        case 'is_active':
            return value === true || value === 'true' ? 'Aktif' : 'Nonaktif';
        case 'start_date':
        case 'next_due_at':
            return formatDateLong(text);
        case 'checklist':
            return value === true ? 'Ada' : 'Tidak ada';
        case 'reason':
            return label(scheduleReasonLabels, text);
        case 'assignee_fallback':
            return value === true ? 'Ya' : text;
        default:
            return text;
    }
}

function ChangeLine({
    field,
    change,
    action,
    canLinkWorkOrder,
}: {
    field: string;
    change: FieldChange;
    action: string;
    canLinkWorkOrder: (id: number) => boolean;
}) {
    const name = label(scheduleFieldLabels, field);
    if (field === 'work_order_id' && change.new !== null && change.new !== undefined) {
        const id = Number(change.new);
        return (
            <li className="text-gray-700">
                <span className="text-gray-600">{name}:</span>{' '}
                {Number.isInteger(id) && canLinkWorkOrder(id) ? (
                    <Link href={`/work-orders/${id}`} className={linkClass}>
                        Lihat work order
                    </Link>
                ) : (
                    'Dibuat'
                )}
            </li>
        );
    }
    const showOld = action === 'generated' && field === 'next_due_at';
    const oldEmpty = change.old === null || change.old === undefined;
    return (
        <li className="break-words text-gray-700">
            <span className="text-gray-600">{name}:</span>{' '}
            {oldEmpty && !showOld ? (
                formatValue(field, change.new)
            ) : (
                <>
                    {formatValue(field, change.old)}
                    <span aria-hidden="true"> → </span>
                    <span className="sr-only"> menjadi </span>
                    {formatValue(field, change.new)}
                </>
            )}
        </li>
    );
}

function TimelineList({ entries, visibleWorkOrderIDs }: { entries: ActivityRow[]; visibleWorkOrderIDs: Set<number> }) {
    if (entries.length === 0) {
        return (
            <EmptyState
                icon="clock"
                title="Belum ada riwayat aktivitas."
                description="Perubahan jadwal dan work order yang dibuat akan tercatat di sini."
                className="py-6"
            />
        );
    }
    return (
        <ol className="relative ml-1.5 border-l border-gray-200">
            {entries.map((entry) => (
                <li key={entry.id} className="relative pb-6 pl-6 text-sm last:pb-0">
                    <span
                        aria-hidden="true"
                        className="absolute top-1.5 -left-[5px] size-2.5 rounded-full bg-gray-400 ring-4 ring-white"
                    />
                    <div className="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
                        <p className="font-semibold text-gray-900">{label(activityActionLabels, entry.action)}</p>
                        <time dateTime={entry.created_at} className="text-xs text-gray-600 tabular-nums">
                            {formatDateTime(entry.created_at)}
                        </time>
                    </div>
                    <p className="text-xs text-gray-600">oleh {entry.user?.name ?? 'Sistem'}</p>
                    {entry.changes && Object.keys(entry.changes).length > 0 && (
                        <ul className="mt-2 flex flex-col gap-1 rounded-md bg-gray-50 p-3">
                            {Object.entries(entry.changes).map(([field, change]) => (
                                <ChangeLine
                                    key={field}
                                    field={field}
                                    change={change}
                                    action={entry.action}
                                    canLinkWorkOrder={(id) => visibleWorkOrderIDs.has(id)}
                                />
                            ))}
                        </ul>
                    )}
                </li>
            ))}
        </ol>
    );
}
