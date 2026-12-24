package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/outbox"
	"app/resources"
	"app/routes"
	"app/services"
	"app/tenant"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(audit.CaptureOrigin{})
			m.Web.Append(auth.Session[models.User]{Username: "login"})
			m.Web.Append(tenant.EndRevokedSessions{})
			m.Web.Append(tenant.Resolve{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
			m.Web.Append(web.MiddlewareFunc(rootTheme))
			m.Web.Append(access.Enforce{})
		},
		Users:  []laravel.UserProvider{laravel.Users[models.User](models.Users{})},
		Errors: web.Errors{Render: renderError},
		Views:  resources.Views,

		Drivers:    []db.Driver{mysql.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
		Register: func(app *laravel.Registrar) error {
			for name, mailer := range outbox.Mailers(app.Config()) {
				app.Mailer(name, mailer)
			}

			return nil
		},
	}
}
