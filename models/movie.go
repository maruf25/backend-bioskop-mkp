package models

import "time"

type Movie struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	Title           string    `gorm:"type:varchar(200);not null" json:"title"`
	Synopsis        string    `gorm:"type:text" json:"synopsis"`
	DurationMinutes int       `gorm:"not null" json:"duration_minutes"`
	Genre           string    `gorm:"type:varchar(100)" json:"genre"`
	PosterURL       string    `gorm:"type:varchar(500)" json:"poster_url"`
	Rating          string    `gorm:"type:varchar(10)" json:"rating"`
	ReleaseDate     time.Time `json:"release_date"`
	Status          string    `gorm:"type:varchar(20);default:now_showing" json:"status"`
	CreatedAt       time.Time `json:"created_at"`

	Schedules []Schedule `gorm:"foreignKey:MovieID" json:"schedules,omitempty"`
}
