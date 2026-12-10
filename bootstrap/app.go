package bootstrap

import (
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/resources"
	"app/routes"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			// A browser sends the JWT cookie automatically, so writes still
			// need cross-origin protection even without a session.
			m.Web.Remove(middleware.EncryptCookies{}, middleware.StartSession{}, middleware.ValidateCSRFToken{})
			m.Web.Append(web.WrapMiddleware(http.NewCrossOriginProtection().Handler))
			m.Web.Append(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
				return next(r).WithHeader("Cache-Control", "no-store")
			}))
		},
		Views:      resources.Views,
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Commands:   []laravel.Command{commands.CreateAccount{}},
	}
}
