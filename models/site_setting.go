package models

import (
	"context"
	"time"

	"go.laravel.com/model"
)

type SiteSetting struct {
	ID               int64     `json:"id"`
	HeroName         string    `json:"hero_name"`
	HeroTitle        string    `json:"hero_title"`
	HeroTagline      *string   `json:"hero_tagline"`
	AboutTitle       string    `json:"about_title"`
	AboutBody        string    `json:"about_body"`
	ProfilePhotoPath *string   `json:"profile_photo_path"`
	ContactEmail     *string   `json:"contact_email"`
	ContactPhone     *string   `json:"contact_phone"`
	ContactLocation  *string   `json:"contact_location"`
	SocialInstagram  *string   `json:"social_instagram"`
	SocialVimeo      *string   `json:"social_vimeo"`
	SocialYoutube    *string   `json:"social_youtube"`
	SocialLinkedin   *string   `json:"social_linkedin"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func CurrentSiteSetting(ctx context.Context) (*SiteSetting, error) {
	setting, err := model.Query[SiteSetting]().OrderBy("id").First(ctx)
	if err != nil {
		return nil, err
	}

	return &setting, nil
}
