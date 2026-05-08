package models

import "time"

type Movie struct {
	ID              uint      `gorm:"primaryKey"`
	Title           string    `gorm:"not null"`
	Description     string
	ReleaseYear     int
	DurationMinutes int
	CreatedAt       time.Time
}