package bootstrap

import (
	"net/http"
	"time"
	_ "time/tzdata" // Keep IANA timezones available in the slim container.

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/resources"
	"app/routes"
)

func Options() laravel.Options {
	defaultHomeTimezone, _ := time.LoadLocation("Europe/Warsaw")
	homeTimezone := defaultHomeTimezone
	return laravel.Options{
		Configure: func(_ *config.Config, env *config.Env) {
			homeTimezone = env.Value("LOOPLOG_HOME_TIMEZONE", defaultHomeTimezone, time.LoadLocation)
		},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				routes.Web(route, homeTimezone)
			},
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Global.Replace(middleware.TrimStrings{Except: []string{"note"}})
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
