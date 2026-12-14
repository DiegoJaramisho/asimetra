package approaches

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
	SortOrder   int64       `json:"sort_order"`
	Photos      []photoProp `json:"photos"`
	PhotosCount int         `json:"photos_count"`
}

func toPhotos(r *web.Request, photos []models.ApproachPhoto) ([]photoProp, error) {
	out := make([]photoProp, 0, len(photos))
	for _, photo := range photos {
		url, err := storage.Use("public").URL(r, photo.ImagePath)
		if err != nil {
			return nil, err
		}
		out = append(out, photoProp{
			ID:        photo.ID,
			ImageURL:  url,
			AltText:   photo.AltText,
			SortOrder: photo.SortOrder,
		})
	}
	return out, nil
}

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.PhotoApproach]().
		With("photos").
		OrderBy("sort_order").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	props := make([]approachProp, 0, len(items))
	for _, item := range items {
		photos, err := toPhotos(r, item.Photos)
		if err != nil {
			return web.Fail(err)
		}
		props = append(props, approachProp{
			ID:          item.ID,
			Key:         item.Key,
			Title:       item.Title,
			Description: item.Description,
			SortOrder:   item.SortOrder,
			Photos:      photos,
			PhotosCount: len(photos),
		})
	}

	return inertia.Render("Admin/Approaches/Index", inertia.Props{
		"approaches": props,
	})
}

func Edit(r *web.Request) *web.Response {
	approach, err := model.FromRoute[models.PhotoApproach](r, "approach")
	if err != nil {
		return web.Fail(err)
	}

	photos, err := model.Query[models.ApproachPhoto]().
		WhereEq("photo_approach_id", approach.ID).
		OrderBy("sort_order").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	photoProps, err := toPhotos(r, photos)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Approaches/Edit", inertia.Props{
		"approach": approachProp{
			ID:          approach.ID,
			Key:         approach.Key,
			Title:       approach.Title,
			Description: approach.Description,
			SortOrder:   approach.SortOrder,
			Photos:      photoProps,
			PhotosCount: len(photoProps),
		},
	})
}

type UpdateApproach struct {
	Description *string `json:"description"`
}

func (f *UpdateApproach) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Description, rule.Max(2000)),
	)
}

func Update(r *web.Request) *web.Response {
	approach, err := model.FromRoute[models.PhotoApproach](r, "approach")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateApproach]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &approach, db.Values{
		"description": form.Description,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Enfoque actualizado.")
	return web.RedirectRoute("admin.approaches.edit", "approach", approach.ID)
}

type StorePhoto struct {
	Image     *web.Upload `json:"image"`
	AltText   *string     `json:"alt_text"`
	SortOrder int64       `json:"sort_order"`
}

func (f *StorePhoto) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Image, rule.Required, rule.Image, rule.Max(5120)),
		rule.Field(&f.AltText, rule.Max(255)),
		rule.Field(&f.SortOrder, rule.Min(0)),
	)
}

func StorePhotoHandler(r *web.Request) *web.Response {
	approach, err := model.FromRoute[models.PhotoApproach](r, "approach")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StorePhoto]()
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.Image.Store(r, storage.Use("public"), "approaches/"+approach.Key)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Create(r, &models.ApproachPhoto{
		PhotoApproachID: approach.ID,
		ImagePath:       path,
		AltText:         form.AltText,
		SortOrder:       form.SortOrder,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Fotografía añadida.")
	return web.RedirectRoute("admin.approaches.edit", "approach", approach.ID)
}

type UpdatePhoto struct {
	AltText   *string `json:"alt_text"`
	SortOrder int64   `json:"sort_order"`
}

func (f *UpdatePhoto) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AltText, rule.Max(255)),
		rule.Field(&f.SortOrder, rule.Min(0)),
	)
}

func UpdatePhotoHandler(r *web.Request) *web.Response {
	photo, err := model.FromRoute[models.ApproachPhoto](r, "photo")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdatePhoto]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &photo, db.Values{
		"alt_text":   form.AltText,
		"sort_order": form.SortOrder,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Fotografía actualizada.")
	return web.RedirectRoute("admin.approaches.edit", "approach", photo.PhotoApproachID)
}

func DestroyPhoto(r *web.Request) *web.Response {
	photo, err := model.FromRoute[models.ApproachPhoto](r, "photo")
	if err != nil {
		return web.Fail(err)
	}

	approachID := photo.PhotoApproachID
	_ = storage.Use("public").Delete(r, photo.ImagePath)

	if err := model.Delete(r, &photo); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Fotografía eliminada.")
	return web.RedirectRoute("admin.approaches.edit", "approach", approachID)
}
