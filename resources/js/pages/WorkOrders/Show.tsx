import { Head, Link } from '@inertiajs/react';
import Badge, { ActiveBadge, PriorityBadge, WorkOrderStatusBadge, WorkOrderTypeBadge } from '@/components/Badge';
import Card from '@/components/ui/Card';
import { cx, focusRing } from '@/components/ui/classes';
import { DescriptionItem, DescriptionList } from '@/components/ui/DescriptionList';
import KeptDeferred from '@/components/ui/KeptDeferred';
import PageHeader from '@/components/ui/PageHeader';
import { SkeletonTimeline } from '@/components/ui/Skeleton';
import AssetStatusPanel from '@/components/workorders/AssetStatusPanel';
import AssignmentPanel from '@/components/workorders/AssignmentPanel';
import AttachmentGallery from '@/components/workorders/AttachmentGallery';
import PlanningPanel from '@/components/workorders/PlanningPanel';
import SparePartsPanel from '@/components/workorders/SparePartsPanel';
import StatusActions from '@/components/workorders/StatusActions';
import StatusProgress from '@/components/workorders/StatusProgress';
import Timeline from '@/components/workorders/Timeline';
import { formatDateLong, formatDateTime } from '@/lib/format';
import { assetStatusLabels, label } from '@/lib/labels';
import type { WorkOrderDetail, WorkOrdersShowProps } from '@/types';

const linkClass = cx('rounded-sm font-medium text-gray-900 underline-offset-2 hover:underline', focusRing);

export default function Show({ work_order: workOrder, timeline, technicians }: WorkOrdersShowProps) {
    const locationNames = workOrder.location_path.map((crumb) => crumb.name).join(' › ');
    const lastCrumb = workOrder.location_path[workOrder.location_path.length - 1];
    const hold = workOrder.asset_hold;
    const can = workOrder.can;
    // Assigning is the next step on an unassigned ticket, so the form moves into the status card.
    const assignFirst = can.assign && workOrder.status === 'open';
    // Mirrors the render conditions of the panels in the side column, so it is left out when all would be empty.
    const hasSidePanels = (can.assign && !assignFirst) || can.update || can.change_asset_status;
    const mainSpan = hasSidePanels ? 'lg:col-span-2' : 'lg:col-span-3';

    return (
        <>
            <Head title={`${workOrder.ticket_number} — ${workOrder.title}`} />

            <PageHeader
                back={{ href: '/work-orders', label: 'Kembali ke daftar work order' }}
                title={
                    <>
                        <span className="block font-mono text-sm font-normal text-gray-600 tabular-nums">
                            {workOrder.ticket_number}
                        </span>
                        <span className="mt-1 block break-words">{workOrder.title}</span>
                    </>
                }
                description={
                    <span className="mt-1 flex flex-wrap items-center gap-2">
                        <WorkOrderStatusBadge status={workOrder.status} dot />
                        <PriorityBadge priority={workOrder.priority} />
                        <WorkOrderTypeBadge type={workOrder.type} />
                        {workOrder.is_overdue && (
                            <Badge tone="red" dot>
                                Terlambat
                            </Badge>
                        )}
                    </span>
                }
            />

            <div className="mb-6">
                <Card title="Alur status" description={nextStep(workOrder)}>
                    <div className="flex flex-col gap-5">
                        <StatusProgress workOrder={workOrder} />
                        {assignFirst && (
                            <AssignmentPanel workOrder={workOrder} technicians={technicians ?? []} inline />
                        )}
                        <StatusActions workOrder={workOrder} />
                    </div>
                </Card>
            </div>

            <div className="grid grid-cols-1 gap-6 lg:grid-cols-3 lg:items-start">
                <div className={cx('flex min-w-0 flex-col gap-6', mainSpan)}>
                    <Card title="Ringkasan" description="Siapa yang melapor, apa yang ditangani, dan kapan.">
                        <DescriptionList>
                            <DescriptionItem label="Pelapor">{workOrder.requester.name}</DescriptionItem>
                            <DescriptionItem label="Teknisi">
                                {workOrder.assignee ? (
                                    <span className="inline-flex flex-wrap items-center gap-2">
                                        {workOrder.assignee.name}
                                        {workOrder.assignee_active === false && <ActiveBadge active={false} />}
                                    </span>
                                ) : (
                                    <span className="text-gray-600">Belum ditugaskan</span>
                                )}
                            </DescriptionItem>
                            <DescriptionItem label="Aset">
                                {workOrder.asset && (
                                    <Link href={`/assets/${workOrder.asset.id}`} className={linkClass}>
                                        <span className="font-mono text-xs text-gray-600">
                                            {workOrder.asset.asset_code}
                                        </span>{' '}
                                        {workOrder.asset.name}
                                    </Link>
                                )}
                            </DescriptionItem>
                            <DescriptionItem label="Lokasi">
                                {locationNames &&
                                    (lastCrumb ? (
                                        <Link href={`/locations/${lastCrumb.id}`} className={linkClass}>
                                            {locationNames}
                                        </Link>
                                    ) : (
                                        locationNames
                                    ))}
                            </DescriptionItem>
                            <DescriptionItem label="Tenggat">
                                {workOrder.due_date && (
                                    <span className="inline-flex flex-wrap items-center gap-2">
                                        <span className={workOrder.is_overdue ? 'font-medium text-red-700' : undefined}>
                                            {formatDateLong(workOrder.due_date)}
                                        </span>
                                        {workOrder.is_overdue && (
                                            <Badge tone="red" dot>
                                                Terlambat
                                            </Badge>
                                        )}
                                    </span>
                                )}
                            </DescriptionItem>
                            <DescriptionItem label="Tipe">
                                <WorkOrderTypeBadge type={workOrder.type} />
                            </DescriptionItem>
                            {workOrder.schedule && (
                                <DescriptionItem label="Dibuat dari jadwal PM">
                                    <Link
                                        href={`/maintenance-schedules/${workOrder.schedule.id}`}
                                        className={linkClass}
                                    >
                                        {workOrder.schedule.title}
                                    </Link>
                                </DescriptionItem>
                            )}
                            <DescriptionItem label="Dibuat">{formatDateTime(workOrder.created_at)}</DescriptionItem>
                            <DescriptionItem label="Dimulai">{formatDateTime(workOrder.started_at)}</DescriptionItem>
                            <DescriptionItem label="Selesai">{formatDateTime(workOrder.completed_at)}</DescriptionItem>
                            <DescriptionItem label="Dibatalkan">
                                {formatDateTime(workOrder.cancelled_at)}
                            </DescriptionItem>
                            {workOrder.asset_status && (
                                <DescriptionItem label="Status aset">
                                    {label(assetStatusLabels, workOrder.asset_status)}
                                </DescriptionItem>
                            )}
                            {hold && (
                                <DescriptionItem label="Status aset ditahan">
                                    {label(assetStatusLabels, hold.before)}
                                    <span aria-hidden="true"> → </span>
                                    <span className="sr-only"> menjadi </span>
                                    {label(assetStatusLabels, hold.applied)}
                                </DescriptionItem>
                            )}
                        </DescriptionList>
                    </Card>

                    <Card title="Deskripsi">
                        <p className="text-sm break-words whitespace-pre-wrap text-gray-900">{workOrder.description}</p>
                    </Card>

                    {workOrder.resolution_notes && (
                        <Card title="Catatan penyelesaian">
                            <p className="text-sm break-words whitespace-pre-wrap text-gray-900">
                                {workOrder.resolution_notes}
                            </p>
                        </Card>
                    )}
                </div>

                {hasSidePanels && (
                    <aside
                        aria-label="Tindakan work order"
                        className="flex min-w-0 flex-col gap-6 lg:col-start-3 lg:row-span-2 lg:row-start-1"
                    >
                        {!assignFirst && <AssignmentPanel workOrder={workOrder} technicians={technicians ?? []} />}
                        <PlanningPanel workOrder={workOrder} />
                        <AssetStatusPanel workOrder={workOrder} />
                    </aside>
                )}

                <div className={cx('flex min-w-0 flex-col gap-6', mainSpan)}>
                    <AttachmentGallery workOrder={workOrder} />
                    <SparePartsPanel workOrder={workOrder} />
                    <KeptDeferred key={workOrder.id} data="timeline" value={timeline} fallback={<TimelineSkeleton />}>
                        {(entries) => <Timeline timeline={entries} technicians={technicians} />}
                    </KeptDeferred>
                </div>
            </div>
        </>
    );
}

/** One plain sentence about where the ticket stands, worded for every role. */
function nextStep(workOrder: WorkOrderDetail): string {
    switch (workOrder.status) {
        case 'open':
            return 'Menunggu penugasan teknisi.';
        case 'assigned':
            return 'Menunggu teknisi memulai pekerjaan.';
        case 'in_progress':
            return 'Pekerjaan sedang berlangsung.';
        case 'on_hold':
            return 'Pekerjaan ditunda. Jika ada catatan, lihat riwayat aktivitas.';
        case 'completed':
            return `Selesai pada ${formatDateTime(workOrder.completed_at)}.`;
        case 'cancelled':
            return `Dibatalkan pada ${formatDateTime(workOrder.cancelled_at)}.`;
    }
}

function TimelineSkeleton() {
    return (
        <Card title="Riwayat aktivitas" description="Semua perubahan pada work order ini, terbaru di atas.">
            <SkeletonTimeline label="Memuat riwayat work order…" />
        </Card>
    );
}
