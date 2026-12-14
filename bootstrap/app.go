package bootstrap

import (
	"strconv"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: configure,
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Render (and similar hosts) terminate TLS at the proxy.
			if cfg.App.Env == "production" {
				m.Proxies = []string{"*"}
			}

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func configure(cfg *config.Config, env *config.Env) {
	// Platforms like Render inject PORT; Laravel reads SERVER_PORT unless on Laravel Cloud.
	if env.String("SERVER_PORT", "") == "" {
		if port := env.String("PORT", ""); port != "" {
			if n, err := strconv.Atoi(port); err == nil && n > 0 && n <= 65535 {
				cfg.Server.Port = n
			}
		}
	}
	if env.String("SERVER_HOST", "") == "" && (env.String("PORT", "") != "" || env.String("RENDER", "") != "") {
		cfg.Server.Host = "0.0.0.0"
	}
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}

	if user := models.CurrentUser(r); user != nil {
		props["auth"] = map[string]any{
			"user": map[string]any{
				"id":    user.ID,
				"name":  user.Name,
				"email": user.Email,
			},
		}
	} else {
		props["auth"] = map[string]any{"user": nil}
	}

	return props, nil
}
