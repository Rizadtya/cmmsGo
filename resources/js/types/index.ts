import '@inertiajs/core';

export type Role = 'admin' | 'technician' | 'requester';
export type LocationType = 'building' | 'floor' | 'area';
export type AssetStatus = 'operational' | 'maintenance' | 'down' | 'retired';
export type Criticality = 'low' | 'medium' | 'high' | 'critical';
export type AssetCategory =
    | 'production_machine'
    | 'hvac'
    | 'electrical'
    | 'utility'
    | 'vehicle'
    | 'it_network'
    | 'other';
export type WorkOrderStatus = 'open' | 'assigned' | 'in_progress' | 'on_hold' | 'completed' | 'cancelled';
export type Priority = 'low' | 'medium' | 'high' | 'urgent';
export type WorkOrderType = 'corrective' | 'preventive' | 'inspection';
export type WorkOrderView =
    | 'active'
    | 'overdue'
    | 'completed_this_month'
    | 'mttr_this_month'
    | 'attention'
    | 'unassigned';
export type WorkOrderSort = 'priority' | 'status' | 'due_date' | 'created_at' | 'ticket_number';
export type SortDirection = 'asc' | 'desc';
export type AttachmentKind = 'problem' | 'completion';
export type ActivityAction =
    | 'created'
    | 'updated'
    | 'deleted'
    | 'activated'
    | 'deactivated'
    | 'assigned'
    | 'status_changed'
    | 'asset_status_changed'
    | 'attachment_added'
    | 'attachment_removed'
    | 'rejected_transition'
    | 'generated'
    | 'part_used'
    | 'part_returned'
    | 'stock_adjusted';
export type Frequency = 'daily' | 'weekly' | 'monthly' | 'yearly' | 'custom';
export type ScheduleStatus = 'active' | 'inactive';
export type ScheduleDue = 'next_7_days';
export type RejectReason =
    | 'role_not_allowed'
    | 'not_assignee'
    | 'not_requester'
    | 'invalid_transition'
    | 'terminal_status'
    | 'stale_status'
    | 'missing_resolution_notes'
    | 'technician_invalid'
    | 'same_technician'
    | 'asset_not_eligible'
    | 'asset_status_unchanged'
    | 'asset_held_by_other';

/** ISO 8601 timestamp from a Go `time.Time`. */
export type Timestamp = string;
/** `YYYY-MM-DD` from a Go `date.Date`. */
export type DateString = string;

// Shared props (bootstrap/app.go `share`)

export interface AuthUser {
    id: number;
    name: string;
    email: string;
    role: Role;
}

export interface Permissions {
    manage_users: boolean;
    manage_locations: boolean;
    manage_assets: boolean;
    view_asset_details: boolean;
    view_work_orders: boolean;
    create_work_orders: boolean;
    manage_work_orders: boolean;
    view_schedules: boolean;
    manage_schedules: boolean;
    view_reports: boolean;
    view_spare_parts: boolean;
    manage_spare_parts: boolean;
}

export interface NavigationCounts {
    /** Work orders visible to the user that are nonterminal and overdue in WIB. */
    overdue_work_orders?: number;
    /** Active, visible PM schedules due no later than seven days from today. */
    maintenance_due_soon?: number;
    /** Only sent when the user may view spare parts. */
    low_stock_spare_parts?: number;
}

export interface SharedProps {
    [key: string]: unknown;
    name: string;
    status?: string | null;
    /** Deferred: absent until loaded, and omitted if its query fails. */
    navigation_counts?: NavigationCounts;
    auth: {
        user: AuthUser | null;
        can: Permissions;
    };
}

export interface Toast {
    type: 'success' | 'error';
    message: string;
}

/** Page-level `flash` (inertia.Flash), read from `usePage().flash`, not from props. */
export interface FlashData {
    [key: string]: unknown;
    toast?: Toast;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: SharedProps;
        flashDataType: FlashData;
    }
}

// Pagination (go.laravel.com/pagination Paginator.MarshalJSON)

export interface PaginationLink {
    url: string | null;
    /** Page number, "...", "&laquo; Previous", or "Next &raquo;" (HTML entities). */
    label: string;
    /** Absent for "..." gaps, null for disabled previous/next links. */
    page?: number | null;
    active: boolean;
}

export interface Paginated<T> {
    data: T[];
    current_page: number;
    last_page: number;
    per_page: number;
    total: number;
    from: number | null;
    to: number | null;
    path: string;
    first_page_url: string;
    last_page_url: string;
    next_page_url: string | null;
    prev_page_url: string | null;
    links: PaginationLink[];
}

// Users (models.User, handlers/users.UserRow)

export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: Timestamp | null;
    role: Role;
    is_active: boolean;
    created_at: Timestamp;
    updated_at: Timestamp;
}

export interface UserRow {
    id: number;
    name: string;
    email: string;
    role: Role;
    is_active: boolean;
}

// Locations (models.Location, handlers/locations.Crumb, handlers/assets.LocationCrumb)

export interface Location {
    id: number;
    name: string;
    code: string;
    type: LocationType;
    parent_id: number | null;
    description: string | null;
    created_at: Timestamp;
    updated_at: Timestamp;
}

export interface LocationCrumb {
    id: number;
    name: string;
    code: string;
    type: LocationType;
}

export interface LocationRef {
    id: number;
    code: string;
    name: string;
}

// Assets (models.Asset, handlers/assets)

export interface Asset {
    id: number;
    asset_code: string;
    name: string;
    category: AssetCategory;
    location_id: number;
    status: AssetStatus;
    criticality: Criticality;
    brand: string | null;
    model: string | null;
    serial_number: string | null;
    purchase_date: DateString | null;
    warranty_until: DateString | null;
    notes: string | null;
    created_at: Timestamp;
    updated_at: Timestamp;
    location?: Location;
}

export interface AssetRow {
    id: number;
    asset_code: string;
    name: string;
    category: AssetCategory;
    status: AssetStatus;
    criticality: Criticality;
    has_photo: boolean;
    location: LocationRef | null;
}

/** The optional fields are only sent when `auth.can.view_asset_details` is true and the value is set. */
export interface AssetDetail {
    id: number;
    asset_code: string;
    name: string;
    category: AssetCategory;
    status: AssetStatus;
    criticality: Criticality;
    has_photo: boolean;
    brand?: string;
    model?: string;
    serial_number?: string;
    purchase_date?: DateString;
    warranty_until?: DateString;
    notes?: string;
}

/** One row of the work order history on the asset page, already scoped to the user. */
export interface AssetWorkOrder {
    id: number;
    ticket_number: string;
    title: string;
    status: WorkOrderStatus;
    created_at: string;
}

export interface AssetFilters {
    q: string;
    status: AssetStatus | '';
    category: AssetCategory | '';
    location_id: number;
    criticality: Criticality | '';
    page: number;
}

export interface Options {
    statuses: AssetStatus[];
    categories: AssetCategory[];
    criticalities: Criticality[];
}

export interface AssetStats {
    operational: number;
    maintenance: number;
    down: number;
    retired: number;
}

// Activity logs (models.ActivityLog, handlers/assets.ActivityRow)

export interface FieldChange {
    old: unknown;
    new: unknown;
}

export interface ActivityLog {
    id: number;
    user_id: number | null;
    action: ActivityAction;
    entity_type: string;
    entity_id: number;
    changes: Record<string, FieldChange> | null;
    created_at: Timestamp;
    user?: User;
}

export interface ActivityRow {
    id: number;
    action: ActivityAction;
    changes: Record<string, FieldChange> | null;
    created_at: Timestamp;
    user: { id: number; name: string } | null;
}

// Work orders (handlers/workorders)

export interface UserRef {
    id: number;
    name: string;
}

export interface WorkOrderAbilities {
    update: boolean;
    assign: boolean;
    start: boolean;
    hold: boolean;
    resume: boolean;
    complete: boolean;
    cancel: boolean;
    change_asset_status: boolean;
    add_problem_photo: boolean;
    add_completion_photo: boolean;
    record_spare_part: boolean;
}

export interface WorkOrderRow {
    id: number;
    ticket_number: string;
    title: string;
    status: WorkOrderStatus;
    priority: Priority;
    type: WorkOrderType;
    due_date: DateString | null;
    is_overdue: boolean;
    created_at: Timestamp;
    asset: { id: number; asset_code: string; name: string } | null;
    location: LocationRef | null;
    assignee: UserRef | null;
}

export interface AttachmentRow {
    id: number;
    kind: AttachmentKind;
    original_name: string;
    size_bytes: number;
    uploader: UserRef | null;
    created_at: Timestamp;
    url: string;
    can_delete: boolean;
}

// Spare parts (models.SparePart, handlers/spareparts, handlers/workorders)

export interface SparePart {
    id: number;
    part_number: string;
    name: string;
    unit: string;
    stock: number;
    min_stock: number;
    description: string | null;
    created_at: Timestamp;
    updated_at: Timestamp;
}

export interface SparePartRow extends SparePart {
    low_stock: boolean;
}

export interface SparePartUsageRow {
    id: number;
    part_number: string;
    name: string;
    unit: string;
    quantity: number;
    used_by: UserRef | null;
    created_at: Timestamp;
    can_remove: boolean;
}

export interface SparePartOption {
    id: number;
    part_number: string;
    name: string;
    unit: string;
    stock: number;
    min_stock: number;
    low_stock: boolean;
}

export interface AssetHold {
    before: AssetStatus;
    applied: AssetStatus;
}

export interface WorkOrderDetail extends WorkOrderRow {
    description: string;
    resolution_notes: string | null;
    started_at: Timestamp | null;
    completed_at: Timestamp | null;
    cancelled_at: Timestamp | null;
    requester: UserRef;
    /** Originating PM schedule; null when none or when the user cannot view it. */
    schedule: { id: number; title: string } | null;
    /** Only sent to users who can manage work orders, and only when the work order has an assignee. */
    assignee_active?: boolean;
    location_path: LocationCrumb[];
    asset_hold: AssetHold | null;
    asset_status: AssetStatus | null;
    attachments: AttachmentRow[];
    /** Only sent to staff (admin and technician). */
    spare_parts?: SparePartUsageRow[];
    /** Only sent when the user may record usage. */
    part_options?: SparePartOption[];
    can: WorkOrderAbilities;
}

export interface WorkOrderFilters {
    q: string;
    view: WorkOrderView | '';
    status: WorkOrderStatus | '';
    priority: Priority | '';
    type: WorkOrderType | '';
    /** 0 means no filter. */
    assigned_to: number;
    created_from: DateString | null;
    created_to: DateString | null;
    sort: WorkOrderSort;
    direction: SortDirection;
    page: number;
}

export interface WorkOrderOptions {
    statuses: WorkOrderStatus[];
    priorities: Priority[];
    types: WorkOrderType[];
}

export interface AssetOption {
    id: number;
    asset_code: string;
    name: string;
    location_id: number;
    category: AssetCategory;
    status: AssetStatus;
    criticality: Criticality;
    photo_url: string | null;
}

export type StatusCounts = Record<WorkOrderStatus, number>;

export interface WorkOrdersIndexProps {
    work_orders: Paginated<WorkOrderRow>;
    /** Deferred: undefined until loaded, and left out when its query fails. */
    status_counts?: StatusCounts;
    filters: WorkOrderFilters;
    options: WorkOrderOptions;
    /** Only sent to users who can manage work orders. */
    technicians?: UserRef[];
}

export interface WorkOrdersCreateProps {
    assets: AssetOption[];
    locations: Location[];
    options: WorkOrderOptions;
    can_choose_type: boolean;
    selected_asset_id: number | null;
}

export interface WorkOrdersShowProps {
    work_order: WorkOrderDetail;
    /** Deferred: undefined until loaded. */
    timeline?: ActivityRow[];
    /** Only sent to users who can manage work orders. */
    technicians?: UserRef[];
}

// Preventive maintenance schedules (models.MaintenanceSchedule, handlers/maintenanceschedules)

export interface MaintenanceSchedule {
    id: number;
    title: string;
    checklist: string | null;
    asset_id: number | null;
    location_id: number;
    assignee_id: number | null;
    created_by: number;
    priority: Priority;
    frequency: Frequency;
    interval_days: number | null;
    start_date: DateString;
    next_due_at: DateString;
    last_generated_at: Timestamp | null;
    is_active: boolean;
    created_at: Timestamp;
    updated_at: Timestamp;
}

export interface ScheduleRow {
    id: number;
    title: string;
    priority: Priority;
    frequency: Frequency;
    interval_days: number | null;
    next_due_at: DateString;
    is_active: boolean;
    is_due: boolean;
    asset: { id: number; asset_code: string; name: string } | null;
    location: LocationRef | null;
    assignee: UserRef | null;
}

export interface ScheduleAbilities {
    update: boolean;
    delete: boolean;
    toggle: boolean;
}

export interface ScheduleDetail extends ScheduleRow {
    checklist_items: string[];
    start_date: DateString;
    last_generated_at: Timestamp | null;
    creator: UserRef | null;
    can: ScheduleAbilities;
}

export interface ScheduleFilters {
    q: string;
    due: ScheduleDue | '';
    status: ScheduleStatus | '';
    frequency: Frequency | '';
    /** 0 means no filter. */
    assigned_to: number;
    page: number;
}

export interface ScheduleOptions {
    statuses: ScheduleStatus[];
    frequencies: Frequency[];
    priorities: Priority[];
}

export interface SchedulesIndexProps {
    schedules: Paginated<ScheduleRow>;
    filters: ScheduleFilters;
    options: ScheduleOptions;
    /** Only sent to users who can manage schedules. */
    technicians?: UserRef[];
}

export interface ScheduleShowProps {
    schedule: ScheduleDetail;
    work_orders: WorkOrderRow[];
    visible_work_order_ids: number[];
    /** Deferred: undefined until loaded. */
    timeline?: ActivityRow[];
}

export interface ScheduleFormProps {
    /** null on the create page. */
    schedule: MaintenanceSchedule | null;
    assets: AssetOption[];
    locations: Location[];
    technicians: UserRef[];
    options: ScheduleOptions;
}

// Dashboard (handlers/dashboard)

/** One of the dashboard work order lists; `total` counts every match, not only `items`. */
export interface DashboardWorkList {
    items: WorkOrderRow[];
    total: number;
}

export interface DashboardKpi {
    active_work_orders: number;
    overdue_work_orders: number;
    completed_this_month: number;
    /** null without data, and always null for requesters. */
    mttr_hours: number | null;
    /** Only sent to users who can view schedules. */
    pm_due_soon?: number;
}

export interface DashboardTopAsset {
    id: number;
    asset_code: string;
    name: string;
    location: LocationRef | null;
    failures: number;
}

// Reports (handlers/reports)

export interface ReportFilters {
    from: DateString | null;
    to: DateString | null;
    /** 0 means no filter. */
    location_id: number;
    type: WorkOrderType | '';
    page: number;
}

export interface ReportOptions {
    types: WorkOrderType[];
    locations: Location[];
}

export interface ReportSummary {
    total: number;
    completed: number;
    cancelled: number;
    active: number;
    overdue: number;
    mttr_hours: number | null;
    by_status: Partial<Record<WorkOrderStatus, number>>;
    by_type: Partial<Record<WorkOrderType, number>>;
}

export interface ReportTopAsset {
    id: number;
    asset_code: string;
    name: string;
    location: LocationRef | null;
    failures: number;
}

export interface ReportsIndexProps {
    filters: ReportFilters;
    options: ReportOptions;
    /** Deferred: undefined until loaded, and left out when its query fails. */
    summary?: ReportSummary;
    /** Deferred: undefined until loaded, and left out when its query fails. */
    top_assets?: ReportTopAsset[];
    work_orders: Paginated<WorkOrderRow>;
}
