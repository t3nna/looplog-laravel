package routes

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/habits"
	"app/handlers/signin"
)

func API(route *routing.Router, homeTimezone *time.Location) {
	api := route.Prefix("/api").JSON()
	api.Middleware(middleware.ThrottlePerMinute(10).WithBucket("login")).Post("/login", signin.Store)
	api.Post("/logout", signin.Destroy)

	dashboard := habits.Dashboard{HomeTimezone: homeTimezone}
	api.Middleware(auth.Via(signin.User)).Group(func(route *routing.Router) {
		route.Get("/session", func(_ *web.Request) *web.Response { return web.NoContent() })
		route.Get("/dashboard", dashboard.Show)
		route.Get("/activity/{day}", dashboard.ActivityDay)
		route.Get("/archive", dashboard.ArchiveIndex)
		route.Post("/habits", dashboard.Create)
		route.Post("/habits/{habit}/rename", dashboard.Rename)
		route.Post("/habits/{habit}/archive", dashboard.Archive)
		route.Get("/habits/{habit}/calendar", dashboard.Calendar)
		route.Get("/habits/{habit}/days/{day}", dashboard.EditEntry)
		route.Post("/habits/{habit}/days/{day}", dashboard.SaveEntry)
		route.Post("/habits/{habit}/today/done", dashboard.MarkTodayDone)
	})
}
