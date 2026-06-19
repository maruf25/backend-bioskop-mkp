package models

import "time"

type Studio struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	BranchID     uint      `gorm:"not null" json:"branch_id"`
	LayoutID     uint      `gorm:"not null" json:"layout_id"`
	Name         string    `gorm:"type:varchar(50);not null" json:"name"`
	SeatCapacity int       `gorm:"not null" json:"seat_capacity"`
	Class        string    `gorm:"type:varchar(20);default:regular" json:"class"`
	CreatedAt    time.Time `json:"created_at"`

	Branch    Branch       `gorm:"foreignKey:BranchID" json:"branch,omitempty"`
	Layout    SeatLayout   `gorm:"foreignKey:LayoutID" json:"layout,omitempty"`
	Seats     []StudioSeat `gorm:"foreignKey:StudioID" json:"seats,omitempty"`
	Schedules []Schedule   `gorm:"foreignKey:StudioID" json:"schedules,omitempty"`
}
