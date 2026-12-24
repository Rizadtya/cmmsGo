package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSparePartsTable(ctx context.Context) error {
	return schema.Create(ctx, "spare_parts", func(table *schema.Blueprint) {
		table.ID()
		table.String("part_number").Length(50).Unique()
		table.String("name").Length(150)
		table.String("unit").Length(20)
		table.Integer("stock").Default(0)
		table.Integer("min_stock").Default(0)
		table.Text("description").Nullable()
		table.Timestamps()

		table.Index("name")
		table.Check("spare_parts_stock_check", "stock >= 0")
		table.Check("spare_parts_min_stock_check", "min_stock >= 0")
	})
}
