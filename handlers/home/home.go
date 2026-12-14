package home

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type settingsProp struct {
	*models.SiteSetting
	ProfilePhotoURL *string `json:"profile_photo_url"`
}

type photoProp struct {
	ID        int64   `json:"id"`
	ImageURL  string  `json:"image_url"`
	AltText   *string `json:"alt_text"`
	SortOrder int64   `json:"sort_order"`
}

type approachProp struct {
	ID          int64       `json:"id"`
	Key         string      `json:"key"`
	Title       string      `json:"title"`
	Description *string     `json:"description"`
	Photos      []photoProp `json:"photos"`
}

func Show(r *web.Request) *web.Response {
	settings, err := models.CurrentSiteSetting(r)
	if err != nil {
		return web.Fail(err)
	}

	settingsOut := settingsProp{SiteSetting: settings}
	if settings.ProfilePhotoPath != nil && *settings.ProfilePhotoPath != "" {
		url, urlErr := storage.Use("public").URL(r, *settings.ProfilePhotoPath)
		if urlErr != nil {
			return web.Fail(urlErr)
		}
		settingsOut.ProfilePhotoURL = &url
	}

	experiences, err := model.Query[models.Experience]().OrderBy("sort_order").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	approaches, err := model.Query[models.PhotoApproach]().
		With("photos").
		OrderBy("sort_order").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	approachProps := make([]approachProp, 0, len(approaches))
	for _, approach := range approaches {
		photos := make([]photoProp, 0, len(approach.Photos))
		ordered := append([]models.ApproachPhoto(nil), approach.Photos...)
		slices.SortFunc(ordered, func(a, b models.ApproachPhoto) int {
			if a.SortOrder != b.SortOrder {
				return int(a.SortOrder - b.SortOrder)
			}
			return int(a.ID - b.ID)
		})
		for _, photo := range ordered {
			url, urlErr := storage.Use("public").URL(r, photo.ImagePath)
			if urlErr != nil {
				return web.Fail(urlErr)
			}
			photos = append(photos, photoProp{
				ID:        photo.ID,
				ImageURL:  url,
				AltText:   photo.AltText,
				SortOrder: photo.SortOrder,
			})
		}
		approachProps = append(approachProps, approachProp{
			ID:          approach.ID,
			Key:         approach.Key,
			Title:       approach.Title,
			Description: approach.Description,
			Photos:      photos,
		})
	}

	return inertia.Render("Home", inertia.Props{
		"settings":    settingsOut,
		"experiences": experiences,
		"approaches":  approachProps,
	})
}

type ContactForm struct {
	Name    string `json:"name"`
	Email   string `json:"email" transform:"lowercase"`
	Message string `json:"message"`
}

func (f *ContactForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Message, rule.Required, rule.Max(5000)),
	)
}

func Contact(r *web.Request) *web.Response {
	form, err := r.Validate[ContactForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Create(r, &models.ContactMessage{
		Name:    form.Name,
		Email:   form.Email,
		Message: form.Message,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Gracias. Tu mensaje quedó registrado.")
	return web.Redirect("/#contacto")
}
