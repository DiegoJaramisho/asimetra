package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminCanChangePassword(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.User)

	client.ActingAs(&user).
		From("/admin/password").
		Put("/admin/password", url.Values{
			"current_password":      {"password"},
			"password":              {"nueva-clave-segura"},
			"password_confirmation": {"nueva-clave-segura"},
		}).
		AssertRedirect("/admin/password")

	updated, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatalf("reload user: %v", err)
	}
	if !hash.Check("nueva-clave-segura", updated.Password) {
		t.Fatalf("password was not updated")
	}
}

func TestAdminCannotChangePasswordWithWrongCurrent(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.User)

	client.ActingAs(&user).
		From("/admin/password").
		Put("/admin/password", url.Values{
			"current_password":      {"wrong-password"},
			"password":              {"nueva-clave-segura"},
			"password_confirmation": {"nueva-clave-segura"},
		}).
		AssertRedirectBackWithErrors("current_password")
}

func TestGuestCannotOpenPasswordPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/admin/password").AssertRedirect("/login")
}
