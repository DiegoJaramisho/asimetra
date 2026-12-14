package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	if err := seedAdmin(ctx); err != nil {
		return err
	}
	if err := seedSiteSettings(ctx); err != nil {
		return err
	}
	if err := seedApproaches(ctx); err != nil {
		return err
	}
	return seedExperiences(ctx)
}

func seedAdmin(ctx context.Context) error {
	exists, err := model.Query[models.User]().WhereEq("email", "admin@example.com").Exists(ctx)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	_, err = factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Administradora"
		user.Email = "admin@example.com"
	})
	return err
}

func seedSiteSettings(ctx context.Context) error {
	tagline := "Fotografía con mirada serena: luz natural, composición limpia y relatos visuales."
	email := "hola@camilavargas.studio"
	phone := "+57 300 000 0000"
	location := "Bogotá, Colombia"
	instagram := "https://instagram.com/"
	linkedin := "https://linkedin.com/"

	exists, err := model.Query[models.SiteSetting]().Exists(ctx)
	if err != nil {
		return err
	}
	if !exists {
		return model.Create(ctx, &models.SiteSetting{
			HeroName:        "Camila Vargas",
			HeroTitle:       "Fotógrafa",
			HeroTagline:     &tagline,
			AboutTitle:      "Perfil profesional",
			AboutBody:       "Soy fotógrafa independiente. Trabajo entre lo documental y lo comercial, con atención al detalle y a la atmósfera de cada encargo. Este texto es de ejemplo: edítalo desde el panel junto con tu retrato.",
			ContactEmail:    &email,
			ContactPhone:    &phone,
			ContactLocation: &location,
			SocialInstagram: &instagram,
			SocialLinkedin:  &linkedin,
		})
	}

	setting, err := models.CurrentSiteSetting(ctx)
	if err != nil {
		return err
	}

	return model.Update(ctx, setting, db.Values{
		"hero_title":       "Fotógrafa",
		"hero_tagline":     tagline,
		"about_title":      "Perfil profesional",
		"about_body":       "Soy fotógrafa independiente. Trabajo entre lo documental y lo comercial, con atención al detalle y a la atmósfera de cada encargo. Este texto es de ejemplo: edítalo desde el panel junto con tu retrato.",
		"contact_email":    email,
		"contact_phone":    phone,
		"contact_location": location,
		"social_instagram": instagram,
		"social_linkedin":  linkedin,
	})
}

func seedApproaches(ctx context.Context) error {
	for _, item := range models.DefaultApproaches {
		exists, err := model.Query[models.PhotoApproach]().WhereEq("key", item.Key).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		desc := item.Description
		if err := model.Create(ctx, &models.PhotoApproach{
			Key:         item.Key,
			Title:       item.Title,
			Description: &desc,
			SortOrder:   item.SortOrder,
		}); err != nil {
			return err
		}
	}
	return nil
}

func seedExperiences(ctx context.Context) error {
	count, err := model.Query[models.Experience]().Count(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	org1 := "Estudio Norte"
	place1 := "Bogotá, Colombia"
	desc1 := "Cobertura de bodas y eventos sociales: dirección de sesión, edición y entrega de galería."
	end1 := date.Date{Year: 2023, Month: 12, Day: 1}

	org2 := "Agencia Lumen"
	place2 := "Medellín, Colombia"
	desc2 := "Fotografía de producto para marcas de diseño y campañas digitales."

	org3 := "Proyecto independiente"
	place3 := "Colombia"
	desc3 := "Serie documental sobre oficios urbanos. Publicación en portafolio personal."
	end3 := date.Date{Year: 2021, Month: 8, Day: 1}

	items := []models.Experience{
		{
			Title:        "Fotógrafa de eventos",
			Organization: &org1,
			Place:        &place1,
			StartedOn:    date.Date{Year: 2022, Month: 1, Day: 1},
			EndedOn:      &end1,
			Description:  &desc1,
			SortOrder:    1,
		},
		{
			Title:        "Fotógrafa comercial",
			Organization: &org2,
			Place:        &place2,
			StartedOn:    date.Date{Year: 2024, Month: 1, Day: 1},
			Description:  &desc2,
			SortOrder:    2,
		},
		{
			Title:        "Ensayo documental",
			Organization: &org3,
			Place:        &place3,
			StartedOn:    date.Date{Year: 2020, Month: 3, Day: 1},
			EndedOn:      &end3,
			Description:  &desc3,
			SortOrder:    3,
		},
	}

	for i := range items {
		if err := model.Create(ctx, &items[i]); err != nil {
			return err
		}
	}
	return nil
}
