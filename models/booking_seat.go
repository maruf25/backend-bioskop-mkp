package models

type BookingSeat struct {
	ID             uint    `gorm:"primaryKey" json:"id"`
	BookingID      uint    `gorm:"not null" json:"booking_id"`
	StudioSeatID   uint    `gorm:"not null" json:"studio_seat_id"`
	ScheduleID     uint    `gorm:"not null" json:"schedule_id"`
	PriceAtBooking float64 `gorm:"type:decimal(12,2);not null" json:"price_at_booking"`
	IsLocked       bool    `gorm:"default:true" json:"is_locked"`

	Booking    Booking    `gorm:"foreignKey:BookingID" json:"booking,omitempty"`
	StudioSeat StudioSeat `gorm:"foreignKey:StudioSeatID" json:"studio_seat,omitempty"`
	Schedule   Schedule   `gorm:"foreignKey:ScheduleID" json:"schedule,omitempty"`
}
