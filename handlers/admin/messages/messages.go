package messages

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.ContactMessage]().OrderByDesc("created_at").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Messages/Index", inertia.Props{
		"messages": items,
	})
}

func Destroy(r *web.Request) *web.Response {
	message, err := model.FromRoute[models.ContactMessage](r, "message")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &message); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Mensaje eliminado.")
	return web.RedirectRoute("admin.messages.index")
}
