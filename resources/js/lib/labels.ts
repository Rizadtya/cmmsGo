import type {
    ActivityAction,
    AssetCategory,
    AssetStatus,
    AttachmentKind,
    Criticality,
    Frequency,
    LocationType,
    Priority,
    RejectReason,
    Role,
    ScheduleStatus,
    WorkOrderStatus,
    WorkOrderType,
} from '@/types';

export const roleLabels: Record<Role, string> = {
    admin: 'Admin',
    technician: 'Teknisi',
    requester: 'Pelapor',
};

export const assetStatusLabels: Record<AssetStatus, string> = {
    operational: 'Beroperasi',
    maintenance: 'Dalam perawatan',
    down: 'Rusak',
    retired: 'Tidak digunakan',
};

export const criticalityLabels: Record<Criticality, string> = {
    low: 'Rendah',
    medium: 'Sedang',
    high: 'Tinggi',
    critical: 'Kritis',
};

export const assetCategoryLabels: Record<AssetCategory, string> = {
    production_machine: 'Mesin produksi',
    hvac: 'HVAC',
    electrical: 'Kelistrikan',
    utility: 'Utilitas',
    vehicle: 'Kendaraan',
    it_network: 'IT & jaringan',
    other: 'Lainnya',
};

export const locationTypeLabels: Record<LocationType, string> = {
    building: 'Gedung',
    floor: 'Lantai',
    area: 'Area',
};

export const activityActionLabels: Record<ActivityAction, string> = {
    created: 'Dibuat',
    updated: 'Diperbarui',
    deleted: 'Dihapus',
    activated: 'Diaktifkan',
    deactivated: 'Dinonaktifkan',
    assigned: 'Ditugaskan',
    status_changed: 'Status diubah',
    asset_status_changed: 'Status aset diubah',
    attachment_added: 'Foto ditambahkan',
    attachment_removed: 'Foto dihapus',
    rejected_transition: 'Percobaan ditolak',
    generated: 'Dibuat otomatis',
    part_used: 'Suku cadang dipakai',
    part_returned: 'Suku cadang dikembalikan',
    stock_adjusted: 'Stok disesuaikan',
};

/** Looks up a label and falls back to the raw value for unknown keys from the server. */
export function label<K extends string>(labels: Record<K, string>, value: string): string {
    return (labels as Record<string, string>)[value] ?? value;
}

/** Asset field names as they appear in activity log changes. */
export const assetFieldLabels: Record<string, string> = {
    asset_code: 'Kode aset',
    name: 'Nama',
    category: 'Kategori',
    location_id: 'Lokasi',
    status: 'Status',
    criticality: 'Kritikalitas',
    brand: 'Merek',
    model: 'Model',
    serial_number: 'Nomor seri',
    purchase_date: 'Tanggal pembelian',
    warranty_until: 'Garansi sampai',
    photo: 'Foto',
    notes: 'Catatan',
};

export const workOrderStatusLabels: Record<WorkOrderStatus, string> = {
    open: 'Terbuka',
    assigned: 'Ditugaskan',
    in_progress: 'Dikerjakan',
    on_hold: 'Ditunda',
    completed: 'Selesai',
    cancelled: 'Dibatalkan',
};

export const priorityLabels: Record<Priority, string> = {
    low: 'Rendah',
    medium: 'Sedang',
    high: 'Tinggi',
    urgent: 'Darurat',
};

export const workOrderTypeLabels: Record<WorkOrderType, string> = {
    corrective: 'Perbaikan',
    preventive: 'Preventif',
    inspection: 'Inspeksi',
};

export const attachmentKindLabels: Record<AttachmentKind, string> = {
    problem: 'Foto masalah',
    completion: 'Bukti selesai',
};

/** Reasons recorded on 
ejected_transition log entries. */
export const rejectReasonLabels: Record<RejectReason, string> = {
    role_not_allowed: 'Peran tidak berhak',
    not_assignee: 'Bukan teknisi yang ditugaskan',
    not_requester: 'Bukan pelapor',
    invalid_transition: 'Perubahan status tidak diizinkan',
    terminal_status: 'Work order sudah selesai atau dibatalkan',
    stale_status: 'Status sudah berubah',
    missing_resolution_notes: 'Catatan penyelesaian kosong',
    technician_invalid: 'Teknisi tidak valid atau nonaktif',
    same_technician: 'Teknisi yang sama',
    asset_not_eligible: 'Aset tidak memenuhi syarat',
    asset_status_unchanged: 'Status aset tidak berubah',
    asset_held_by_other: 'Status aset ditahan work order lain',
};

/** operation values on 
ejected_transition log entries. */
export const rejectOperationLabels: Record<string, string> = {
    transition: 'Ubah status',
    assign: 'Penugasan',
    asset_status: 'Ubah status aset',
};

/** Values of sset_restore in status_changed log entries. */
export const assetRestoreLabels: Record<string, string> = {
    skipped_by_user: 'Tidak dikembalikan atas pilihan pengguna',
    skipped_changed_elsewhere: 'Tidak dikembalikan karena status aset sudah berubah',
};

/** Work order field names as they appear in activity log changes. */
export const workOrderFieldLabels: Record<string, string> = {
    ticket_number: 'Nomor tiket',
    title: 'Judul',
    asset_id: 'Aset',
    location_id: 'Lokasi',
    requester_id: 'Pelapor',
    assigned_to: 'Teknisi',
    priority: 'Prioritas',
    type: 'Tipe',
    status: 'Status',
    due_date: 'Tenggat',
    resolution_notes: 'Catatan penyelesaian',
    note: 'Catatan',
    asset_status: 'Status aset',
    asset_restore: 'Pemulihan status aset',
    attachments: 'Jumlah foto',
    attachment: 'Foto',
    spare_part: 'Suku cadang',
    stock: 'Stok',
    operation: 'Operasi',
    reason: 'Alasan',
};

export const frequencyLabels: Record<Frequency, string> = {
    daily: 'Harian',
    weekly: 'Mingguan',
    monthly: 'Bulanan',
    yearly: 'Tahunan',
    custom: 'Interval hari',
};

/** "Setiap hari", "Setiap minggu", ... or "Setiap 14 hari" for custom intervals. */
export function frequencyText(frequency: Frequency, intervalDays?: number | null): string {
    switch (frequency) {
        case 'daily':
            return 'Setiap hari';
        case 'weekly':
            return 'Setiap minggu';
        case 'monthly':
            return 'Setiap bulan';
        case 'yearly':
            return 'Setiap tahun';
        case 'custom':
            return intervalDays ? `Setiap ${intervalDays} hari` : 'Interval hari';
        default:
            return String(frequency);
    }
}

export const scheduleStatusLabels: Record<ScheduleStatus, string> = {
    active: 'Aktif',
    inactive: 'Nonaktif',
};

/** PM schedule field names as they appear in activity log changes. */
export const scheduleFieldLabels: Record<string, string> = {
    title: 'Judul',
    asset_id: 'Aset',
    location_id: 'Lokasi',
    assignee_id: 'Teknisi',
    priority: 'Prioritas',
    frequency: 'Frekuensi',
    interval_days: 'Interval (hari)',
    start_date: 'Tanggal mulai',
    next_due_at: 'Jatuh tempo berikutnya',
    is_active: 'Aktif',
    checklist: 'Checklist',
    work_order_id: 'Work order',
    skipped_occurrences: 'Kemunculan dilewati',
    assignee_fallback: 'Teknisi diganti ke tanpa teknisi',
    reason: 'Alasan',
    maintenance_schedule_id: 'Jadwal PM',
};

/** Values of `reason` in PM schedule log entries. */
export const scheduleReasonLabels: Record<string, string> = {
    asset_retired: 'Aset sudah tidak digunakan',
};
