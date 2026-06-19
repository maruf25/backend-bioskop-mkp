package repositories

import (
	"bioskop-backend/config"
	"bioskop-backend/models"
)

type SeatTypeRepository struct{}

func NewSeatTypeRepository() *SeatTypeRepository {
	return &SeatTypeRepository{}
}

func (r *SeatTypeRepository) FindAll() ([]models.SeatType, error) {
	var seatTypes []models.SeatType
	err := config.DB.Find(&seatTypes).Error
	return seatTypes, err
}
