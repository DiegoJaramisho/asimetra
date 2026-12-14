package models

import "time"

type PhotoApproach struct {
	ID          int64     `json:"id"`
	Key         string    `json:"key"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	SortOrder   int64     `json:"sort_order" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Photos []ApproachPhoto `json:"photos,omitzero" model:"has_many"`
}

type ApproachPhoto struct {
	ID              int64     `json:"id"`
	PhotoApproachID int64     `json:"photo_approach_id"`
	ImagePath       string    `json:"image_path"`
	AltText         *string   `json:"alt_text"`
	SortOrder       int64     `json:"sort_order" db:",default"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Approach *PhotoApproach `json:"approach,omitzero" model:"belongs_to"`
}

var DefaultApproaches = []struct {
	Key         string
	Title       string
	Description string
	SortOrder   int64
}{
	{"social", "Fotografía social", "Bodas, celebraciones y encuentros con mirada cercana y natural.", 1},
	{"producto", "Fotografía de producto o comercial", "Piezas para catálogo, campaña y e‑commerce con luz controlada.", 2},
	{"artistica", "Fotografía artística o conceptual", "Series personales y encargos con intención estética y narrativa.", 3},
	{"documental", "Fotografía documental", "Registro de territorios, comunidades y procesos en el tiempo.", 4},
	{"institucional", "Fotografía institucional", "Retrato corporativo, eventos y comunicación de marca u organización.", 5},
}
