package models

import "time"

type SeatLayout struct {
	ID          uint             `gorm:"primaryKey" json:"id"`
	Name        string           `gorm:"type:varchar(100);not null" json:"name"`
	Description string           `gorm:"type:text" json:"description"`
	TotalRows   int              `gorm:"not null" json:"total_rows"`
	TotalCols   int              `gorm:"not null" json:"total_cols"`
	CreatedAt   time.Time        `json:"created_at"`

	Cells   []SeatLayoutCell `gorm:"foreignKey:LayoutID" json:"cells,omitempty"`
	Studios []Studio         `gorm:"foreignKey:LayoutID" json:"studios,omitempty"`
}
