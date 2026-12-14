package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func redesignPortfolioSections(ctx context.Context) error {
	if err := schema.Alter(ctx, "site_settings", func(table *schema.Blueprint) {
		table.String("profile_photo_path").Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "experiences", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.String("organization").Nullable()
		table.String("place").Nullable()
		table.Date("started_on")
		table.Date("ended_on").Nullable()
		table.Text("description").Nullable()
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "photo_approaches", func(table *schema.Blueprint) {
		table.ID()
		table.String("key").Unique()
		table.String("title")
		table.Text("description").Nullable()
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "approach_photos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("photo_approach_id").Constrained().CascadeOnDelete()
		table.String("image_path")
		table.String("alt_text").Nullable()
		table.Integer("sort_order").Default(0)
		table.Timestamps()

		table.Index("photo_approach_id", "sort_order")
	}); err != nil {
		return err
	}

	if err := schema.DropIfExists(ctx, "projects"); err != nil {
		return err
	}

	return schema.DropIfExists(ctx, "services")
}
