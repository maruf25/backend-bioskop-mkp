package models

import "time"

type Booking struct {
	ID            uint         `gorm:"primaryKey" json:"id"`
	UserID        uint         `gorm:"not null" json:"user_id"`
	ScheduleID    uint         `gorm:"not null" json:"schedule_id"`
	BookingCode   string       `gorm:"type:varchar(20);uniqueIndex;not null" json:"booking_code"`
	TotalAmount   float64      `gorm:"type:decimal(12,2);not null" json:"total_amount"`
	Status        string       `gorm:"type:varchar(20);default:pending" json:"status"`
	PaymentMethod string       `gorm:"type:varchar(30)" json:"payment_method"`
	RefundReason  string       `gorm:"type:text" json:"refund_reason"`
	ExpiresAt     *time.Time   `json:"expires_at"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`

	User     User          `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Schedule Schedule      `gorm:"foreignKey:ScheduleID" json:"schedule,omitempty"`
	Seats    []BookingSeat `gorm:"foreignKey:BookingID" json:"seats,omitempty"`
}
