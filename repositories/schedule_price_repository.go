package repositories

import (
	"bioskop-backend/config"
	"bioskop-backend/models"
)

type SeatPriceRepository struct{}

func NewSeatPriceRepository() *SeatPriceRepository {
	return &SeatPriceRepository{}
}

func (r *SeatPriceRepository) FindByScheduleID(scheduleID uint) ([]models.SchedulePrice, error) {
	var prices []models.SchedulePrice
	err := config.DB.Where("schedule_id = ?", scheduleID).
		Preload("SeatType").Find(&prices).Error
	return prices, err
}

func (r *SeatPriceRepository) CreateBatch(prices []models.SchedulePrice) error {
	return config.DB.CreateInBatches(prices, 100).Error
}

func (r *SeatPriceRepository) DeleteByScheduleID(scheduleID uint) error {
	return config.DB.Where("schedule_id = ?", scheduleID).
		Delete(&models.SchedulePrice{}).Error
}
