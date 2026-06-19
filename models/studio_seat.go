package models

type StudioSeat struct {
	ID         uint `gorm:"primaryKey" json:"id"`
	StudioID   uint `gorm:"not null" json:"studio_id"`
	SeatTypeID uint `gorm:"not null" json:"seat_type_id"`
	RowLabel   string `gorm:"type:varchar(5);not null" json:"row_label"`
	SeatNumber int    `gorm:"not null" json:"seat_number"`
	IsActive   bool   `gorm:"default:true" json:"is_active"`
	GroupID    string `gorm:"type:varchar(50)" json:"group_id"`
	ColSpan    int    `gorm:"default:1" json:"col_span"`

	Studio       Studio        `gorm:"foreignKey:StudioID" json:"studio,omitempty"`
	SeatType     SeatType      `gorm:"foreignKey:SeatTypeID" json:"seat_type,omitempty"`
	BookingSeats []BookingSeat `gorm:"foreignKey:StudioSeatID" json:"booking_seats,omitempty"`
}
