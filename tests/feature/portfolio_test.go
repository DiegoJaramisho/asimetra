package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminCanUpdateHeroAndSeeItOnHome(t *testing.T) {
	client := tests.New(t)
	client.Seed()

	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "editor@example.com"
	})

	client.ActingAs(&user).
		Post("/admin/settings", url.Values{
			"hero_name":        {"Valentina Mora"},
			"hero_title":       {"Fotógrafa"},
			"hero_tagline":     {"Luz y composición."},
			"about_title":      {"Perfil profesional"},
			"about_body":       {"Texto actualizado desde el panel."},
			"contact_email":    {"hola@valentina.studio"},
			"contact_location": {"Medellín"},
			"social_instagram": {"https://instagram.com/ejemplo"},
		}).
		AssertRedirect("/admin/settings")

	client.Get("/").
		AssertOK().
		AssertInertia("Home").
		AssertProp("settings.hero_name", "Valentina Mora").
		AssertProp("settings.hero_title", "Fotógrafa")
}

func TestGuestIsRedirectedFromAdmin(t *testing.T) {
	client := tests.New(t)

	client.Get("/admin").AssertRedirect("/login")
}

func TestContactFormStoresMessage(t *testing.T) {
	client := tests.New(t)
	client.Seed()

	client.Post("/contacto", url.Values{
		"name":    {"María"},
		"email":   {"maria@example.com"},
		"message": {"Hola, quiero cotizar una sesión."},
	}).AssertRedirect("/#contacto")

	client.AssertDatabaseHas("contact_messages", map[string]any{
		"email": "maria@example.com",
		"name":  "María",
	})
}

func TestHomeShowsApproachesAndExperiences(t *testing.T) {
	client := tests.New(t)
	client.Seed()

	client.Get("/").
		AssertOK().
		AssertInertia("Home").
		AssertProp("approaches.0.title", "Fotografía social").
		AssertProp("experiences.0.title", "Fotógrafa de eventos")
}
