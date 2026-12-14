package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	settings, err := models.CurrentSiteSetting(r)
	if err != nil {
		return web.Fail(err)
	}

	experiencesCount, err := model.Query[models.Experience]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	photosCount, err := model.Query[models.ApproachPhoto]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	messagesCount, err := model.Query[models.ContactMessage]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Dashboard", inertia.Props{
		"settings":         settings,
		"experiencesCount": experiencesCount,
		"photosCount":      photosCount,
		"messagesCount":    messagesCount,
	})
}
