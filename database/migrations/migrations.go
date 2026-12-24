package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_01_01_000001_add_role_to_users_table", Run: addRoleToUsersTable},
	{Name: "2026_01_01_000002_create_locations_table", Run: createLocationsTable},
	{Name: "2026_01_01_000003_create_assets_table", Run: createAssetsTable},
	{Name: "2026_01_01_000004_create_activity_logs_table", Run: createActivityLogsTable},
	{Name: "2026_02_01_000001_create_work_order_counters_table", Run: createWorkOrderCountersTable},
	{Name: "2026_02_01_000002_create_work_orders_table", Run: createWorkOrdersTable},
	{Name: "2026_02_01_000003_create_work_order_attachments_table", Run: createWorkOrderAttachmentsTable},
	{Name: "2026_03_01_000001_create_maintenance_schedules_table", Run: createMaintenanceSchedulesTable},
	{Name: "2026_03_01_000002_add_schedule_columns_to_work_orders_table", Run: addScheduleColumnsToWorkOrdersTable},
	{Name: "2026_04_01_000001_create_spare_parts_table", Run: createSparePartsTable},
	{Name: "2026_04_01_000002_create_work_order_spare_parts_table", Run: createWorkOrderSparePartsTable},
}
