package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLocationsTable(ctx context.Context) error {
	return schema.Create(ctx, "locations", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(150)
		table.String("code").Length(50).Unique()
		table.Enum("type", "building", "floor", "area")
		table.ForeignID("parent_id").Nullable().References("locations").RestrictOnDelete()
		table.Text("description").Nullable()
		table.Timestamps()

		table.Index("parent_id")
		table.Index("type")
		table.Check("locations_parent_not_self_check", "parent_id IS NULL OR parent_id <> id")
		table.Check("locations_type_parent_check",
			"(type = 'building' AND parent_id IS NULL) OR (type <> 'building' AND parent_id IS NOT NULL)")
	})
}
