package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admin/approaches"
	"app/handlers/admin/dashboard"
	"app/handlers/admin/experiences"
	"app/handlers/admin/messages"
	"app/handlers/admin/password"
	"app/handlers/admin/settings"
	"app/handlers/home"
	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")
	route.Post("/contacto", home.Contact).Name("contact.store")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")
	})

	route.Prefix("/admin").Name("admin.").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", dashboard.Show).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/settings", settings.Edit).Name("settings.edit")
		route.Post("/settings", settings.Update).Name("settings.update")

		route.Get("/password", password.Edit).Name("password.edit")
		route.Put("/password", password.Update).Name("password.update")

		route.Get("/experiences", experiences.Index).Name("experiences.index")
		route.Get("/experiences/create", experiences.Create).Name("experiences.create")
		route.Post("/experiences", experiences.Store).Name("experiences.store")
		route.Get("/experiences/{experience}/edit", experiences.Edit).Name("experiences.edit")
		route.Put("/experiences/{experience}", experiences.Update).Name("experiences.update")
		route.Delete("/experiences/{experience}", experiences.Destroy).Name("experiences.destroy")

		route.Get("/approaches", approaches.Index).Name("approaches.index")
		route.Get("/approaches/{approach}/edit", approaches.Edit).Name("approaches.edit")
		route.Put("/approaches/{approach}", approaches.Update).Name("approaches.update")
		route.Post("/approaches/{approach}/photos", approaches.StorePhotoHandler).Name("approaches.photos.store")
		route.Put("/approaches/photos/{photo}", approaches.UpdatePhotoHandler).Name("approaches.photos.update")
		route.Delete("/approaches/photos/{photo}", approaches.DestroyPhoto).Name("approaches.photos.destroy")

		route.Get("/messages", messages.Index).Name("messages.index")
		route.Delete("/messages/{message}", messages.Destroy).Name("messages.destroy")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
