package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPortfolioTables(ctx context.Context) error {
	if err := schema.Create(ctx, "site_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("hero_name")
		table.String("hero_title")
		table.Text("hero_tagline").Nullable()
		table.String("about_title")
		table.Text("about_body")
		table.String("contact_email").Nullable()
		table.String("contact_phone").Nullable()
		table.String("contact_location").Nullable()
		table.String("social_instagram").Nullable()
		table.String("social_vimeo").Nullable()
		table.String("social_youtube").Nullable()
		table.String("social_linkedin").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "services", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Text("description")
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "projects", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Text("description").Nullable()
		table.String("image_path").Nullable()
		table.String("video_url").Nullable()
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "contact_messages", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email")
		table.Text("message")
		table.Timestamps()
	})
}
