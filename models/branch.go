package models

import "time"

type Branch struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	City      string    `gorm:"type:varchar(100);not null" json:"city"`
	Name      string    `gorm:"type:varchar(100);not null" json:"name"`
	Address   string    `gorm:"type:text" json:"address"`
	Phone     string    `gorm:"type:varchar(20)" json:"phone"`
	CreatedAt time.Time `json:"created_at"`

	Studios []Studio `gorm:"foreignKey:BranchID" json:"studios,omitempty"`
}
