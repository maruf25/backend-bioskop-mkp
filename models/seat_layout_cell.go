package models

type SeatLayoutCell struct {
	ID         uint `gorm:"primaryKey" json:"id"`
	LayoutID   uint `gorm:"not null" json:"layout_id"`
	RowPos     int  `gorm:"not null" json:"row_pos"`
	ColPos     int  `gorm:"not null" json:"col_pos"`
	SeatTypeID uint `gorm:"not null" json:"seat_type_id"`

	Layout   SeatLayout `gorm:"foreignKey:LayoutID" json:"layout,omitempty"`
	SeatType SeatType   `gorm:"foreignKey:SeatTypeID" json:"seat_type,omitempty"`
}
