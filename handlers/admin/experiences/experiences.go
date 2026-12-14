package experiences

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.Experience]().OrderBy("sort_order").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Experiences/Index", inertia.Props{
		"experiences": items,
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Admin/Experiences/Form", inertia.Props{
		"experience": nil,
	})
}

type ExperienceForm struct {
	Title        string     `json:"title"`
	Organization *string    `json:"organization"`
	Place        *string    `json:"place"`
	StartedOn    date.Date  `json:"started_on"`
	EndedOn      *date.Date `json:"ended_on"`
	Description  *string    `json:"description"`
	SortOrder    int64      `json:"sort_order"`
}

func (f *ExperienceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(160)),
		rule.Field(&f.Organization, rule.Max(160)),
		rule.Field(&f.Place, rule.Max(160)),
		rule.Field(&f.StartedOn, rule.Required),
		rule.Field(&f.Description, rule.Max(5000)),
		rule.Field(&f.SortOrder, rule.Min(0)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ExperienceForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Create(r, &models.Experience{
		Title:        form.Title,
		Organization: form.Organization,
		Place:        form.Place,
		StartedOn:    form.StartedOn,
		EndedOn:      form.EndedOn,
		Description:  form.Description,
		SortOrder:    form.SortOrder,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Experiencia creada.")
	return web.RedirectRoute("admin.experiences.index")
}

func Edit(r *web.Request) *web.Response {
	experience, err := model.FromRoute[models.Experience](r, "experience")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Experiences/Form", inertia.Props{
		"experience": experience,
	})
}

func Update(r *web.Request) *web.Response {
	experience, err := model.FromRoute[models.Experience](r, "experience")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ExperienceForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &experience, db.Values{
		"title":        form.Title,
		"organization": form.Organization,
		"place":        form.Place,
		"started_on":   form.StartedOn,
		"ended_on":     form.EndedOn,
		"description":  form.Description,
		"sort_order":   form.SortOrder,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Experiencia actualizada.")
	return web.RedirectRoute("admin.experiences.index")
}

func Destroy(r *web.Request) *web.Response {
	experience, err := model.FromRoute[models.Experience](r, "experience")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &experience); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Experiencia eliminada.")
	return web.RedirectRoute("admin.experiences.index")
}
