package models

type SchedulePrice struct {
	ID         uint    `gorm:"primaryKey" json:"id"`
	ScheduleID uint    `gorm:"not null" json:"schedule_id"`
	SeatTypeID uint    `gorm:"not null" json:"seat_type_id"`
	Price      float64 `gorm:"type:decimal(12,2);not null" json:"price"`

	Schedule Schedule `gorm:"foreignKey:ScheduleID" json:"schedule,omitempty"`
	SeatType SeatType `gorm:"foreignKey:SeatTypeID" json:"seat_type,omitempty"`
}
