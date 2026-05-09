package models

import "time"

type Movie struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	Title           string     `gorm:"not null" json:"title"`
	Description     string     `json:"description"`
	ReleaseYear     int        `json:"release_year"`
	DurationMinutes int        `json:"duration_minutes"`

	LanguageID uint     `json:"language_id"`
	Language   Language `json:"language"`

	Genres []Genre `gorm:"many2many:movie_genres;" json:"genres"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}