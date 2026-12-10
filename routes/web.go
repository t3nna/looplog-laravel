package routes

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/habits"
	"app/handlers/signin"
)

func Web(route *routing.Router, homeTimezone *time.Location) {
	route.
		Get("/login", signin.Show).
		Name("login")
	route.
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("login")).
		Post("/login", signin.Store)
	route.
		Post("/logout", signin.Destroy).Name("logout")
	dashboard := habits.Dashboard{HomeTimezone: homeTimezone}
	route.Middleware(auth.Via(signin.User)).Group(func(route *routing.Router) {
		route.Get("/", dashboard.Show).Name("dashboard")
		route.Get("/archive", dashboard.ArchiveIndex).Name("archive")
		route.Post("/habits", dashboard.Create)
		route.Post("/habits/{habit}/rename", dashboard.Rename)
		route.Post("/habits/{habit}/archive", dashboard.Archive)
		route.Get("/habits/{habit}/calendar", dashboard.Calendar).Name("habit.calendar")
		route.Get("/habits/{habit}/days/{day}", dashboard.EditEntry)
		route.Post("/habits/{habit}/days/{day}", dashboard.SaveEntry)
		route.Post("/habits/{habit}/today/done", dashboard.MarkTodayDone)
	})
}
