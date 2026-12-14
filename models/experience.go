package models

import (
	"time"

	"go.laravel.com/date"
)

type Experience struct {
	ID           int64      `json:"id"`
	Title        string     `json:"title"`
	Organization *string    `json:"organization"`
	Place        *string    `json:"place"`
	StartedOn    date.Date  `json:"started_on"`
	EndedOn      *date.Date `json:"ended_on"`
	Description  *string    `json:"description"`
	SortOrder    int64      `json:"sort_order" db:",default"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
