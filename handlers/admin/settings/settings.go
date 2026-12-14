package settings

import (
	"go.laravel.com/db"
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

func Edit(r *web.Request) *web.Response {
	settings, err := models.CurrentSiteSetting(r)
	if err != nil {
		return web.Fail(err)
	}

	out := settingsProp{SiteSetting: settings}
	if settings.ProfilePhotoPath != nil && *settings.ProfilePhotoPath != "" {
		url, urlErr := storage.Use("public").URL(r, *settings.ProfilePhotoPath)
		if urlErr != nil {
			return web.Fail(urlErr)
		}
		out.ProfilePhotoURL = &url
	}

	return inertia.Render("Admin/Settings/Edit", inertia.Props{
		"settings": out,
	})
}

type UpdateSettings struct {
	HeroName        string      `json:"hero_name"`
	HeroTitle       string      `json:"hero_title"`
	HeroTagline     *string     `json:"hero_tagline"`
	AboutTitle      string      `json:"about_title"`
	AboutBody       string      `json:"about_body"`
	ContactEmail    *string     `json:"contact_email"`
	ContactPhone    *string     `json:"contact_phone"`
	ContactLocation *string     `json:"contact_location"`
	SocialInstagram *string     `json:"social_instagram"`
	SocialVimeo     *string     `json:"social_vimeo"`
	SocialYoutube   *string     `json:"social_youtube"`
	SocialLinkedin  *string     `json:"social_linkedin"`
	ProfilePhoto    *web.Upload `json:"profile_photo"`
	ClearPhoto      bool        `json:"clear_photo"`
}

func (f *UpdateSettings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.HeroName, rule.Required, rule.Max(120)),
		rule.Field(&f.HeroTitle, rule.Required, rule.Max(180)),
		rule.Field(&f.HeroTagline, rule.Max(500)),
		rule.Field(&f.AboutTitle, rule.Required, rule.Max(120)),
		rule.Field(&f.AboutBody, rule.Required, rule.Max(10000)),
		rule.Field(&f.ContactEmail, rule.Email, rule.Max(255)),
		rule.Field(&f.ContactPhone, rule.Max(60)),
		rule.Field(&f.ContactLocation, rule.Max(180)),
		rule.Field(&f.SocialInstagram, rule.Max(255)),
		rule.Field(&f.SocialVimeo, rule.Max(255)),
		rule.Field(&f.SocialYoutube, rule.Max(255)),
		rule.Field(&f.SocialLinkedin, rule.Max(255)),
		rule.Field(&f.ProfilePhoto, rule.Image, rule.Max(5120)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateSettings]()
	if err != nil {
		return web.Fail(err)
	}

	settings, err := models.CurrentSiteSetting(r)
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"hero_name":        form.HeroName,
		"hero_title":       form.HeroTitle,
		"hero_tagline":     form.HeroTagline,
		"about_title":      form.AboutTitle,
		"about_body":       form.AboutBody,
		"contact_email":    form.ContactEmail,
		"contact_phone":    form.ContactPhone,
		"contact_location": form.ContactLocation,
		"social_instagram": form.SocialInstagram,
		"social_vimeo":     form.SocialVimeo,
		"social_youtube":   form.SocialYoutube,
		"social_linkedin":  form.SocialLinkedin,
	}

	if form.ClearPhoto && settings.ProfilePhotoPath != nil {
		_ = storage.Use("public").Delete(r, *settings.ProfilePhotoPath)
		values["profile_photo_path"] = nil
	}

	if form.ProfilePhoto != nil {
		if settings.ProfilePhotoPath != nil {
			_ = storage.Use("public").Delete(r, *settings.ProfilePhotoPath)
		}
		path, storeErr := form.ProfilePhoto.Store(r, storage.Use("public"), "profile")
		if storeErr != nil {
			return web.Fail(storeErr)
		}
		values["profile_photo_path"] = path
	}

	if err := model.Update(r, settings, values); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Perfil actualizado.")
	return web.RedirectRoute("admin.settings.edit")
}
