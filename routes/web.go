package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/signin"
)

func Web(route *routing.Router, _ *config.Config) {
	route.
		Get("/login", signin.Show).
		Name("login")
	route.
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("login")).
		Post("/login", signin.Store)
	route.
		Post("/logout", signin.Destroy).Name("logout")
	route.Middleware(auth.Via(signin.User)).
		Get("/", func(*web.Request) *web.Response {
			return web.View("dashboard", nil)
		}).
		Name("dashboard")
}
