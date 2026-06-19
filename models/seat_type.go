package models

import "time"

type SeatType struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Code         string    `gorm:"type:varchar(20);uniqueIndex;not null" json:"code"`
	Name         string    `gorm:"type:varchar(50);not null" json:"name"`
	DefaultPrice float64   `gorm:"type:decimal(12,2);not null" json:"default_price"`
	SeatCount    int       `gorm:"default:1" json:"seat_count"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`

	LayoutCells    []SeatLayoutCell `gorm:"foreignKey:SeatTypeID" json:"layout_cells,omitempty"`
	StudioSeats    []StudioSeat     `gorm:"foreignKey:SeatTypeID" json:"studio_seats,omitempty"`
	SchedulePrices []SchedulePrice  `gorm:"foreignKey:SeatTypeID" json:"schedule_prices,omitempty"`
}
