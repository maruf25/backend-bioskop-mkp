package models

import "time"

type Schedule struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	MovieID   uint      `gorm:"not null" json:"movie_id"`
	StudioID  uint      `gorm:"not null" json:"studio_id"`
	ShowTime  time.Time `gorm:"not null" json:"show_time"`
	EndShow   time.Time `gorm:"not null" json:"end_show"`
	Status    string    `gorm:"type:varchar(20);default:active" json:"status"`
	CreatedAt time.Time `json:"created_at"`

	Movie        Movie           `gorm:"foreignKey:MovieID" json:"movie,omitempty"`
	Studio       Studio          `gorm:"foreignKey:StudioID" json:"studio,omitempty"`
	Prices       []SchedulePrice `gorm:"foreignKey:ScheduleID" json:"prices,omitempty"`
	Bookings     []Booking       `gorm:"foreignKey:ScheduleID" json:"bookings,omitempty"`
	BookingSeats []BookingSeat   `gorm:"foreignKey:ScheduleID" json:"booking_seats,omitempty"`
}
