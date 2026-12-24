package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAssetsTable(ctx context.Context) error {
	return schema.Create(ctx, "assets", func(table *schema.Blueprint) {
		table.ID()
		table.String("asset_code").Length(50).Unique()
		table.String("name").Length(150)
		table.String("category").Length(50)
		table.ForeignID("location_id").References("locations").RestrictOnDelete()
		table.Enum("status", "operational", "maintenance", "down", "retired").Default("operational")
		table.Enum("criticality", "low", "medium", "high", "critical").Default("medium")
		table.String("brand").Length(100).Nullable()
		table.String("model").Length(100).Nullable()
		table.String("serial_number").Length(100).Nullable()
		table.Date("purchase_date").Nullable()
		table.Date("warranty_until").Nullable()
		table.String("photo_path").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()

		table.Index("location_id")
		table.Index("status")
		table.Index("category")
		table.Index("criticality")
		table.Check("assets_warranty_after_purchase_check",
			"warranty_until IS NULL OR purchase_date IS NULL OR warranty_until >= purchase_date")
	})
}
