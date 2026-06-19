package repositories

import (
	"time"

	"bioskop-backend/config"
	"bioskop-backend/models"

	"gorm.io/gorm"
)

type ScheduleRepository struct{}

func NewScheduleRepository() *ScheduleRepository {
	return &ScheduleRepository{}
}

func (r *ScheduleRepository) FindByID(id uint) (*models.Schedule, error) {
	var schedule models.Schedule
	err := config.DB.Preload("Movie").Preload("Studio").Preload("Prices.SeatType").
		First(&schedule, id).Error
	return &schedule, err
}

func (r *ScheduleRepository) FindAll(movieID, studioID uint, date string) ([]models.Schedule, error) {
	var schedules []models.Schedule
	query := config.DB.Preload("Movie").Preload("Studio").Preload("Prices.SeatType")

	if movieID > 0 {
		query = query.Where("movie_id = ?", movieID)
	}
	if studioID > 0 {
		query = query.Where("studio_id = ?", studioID)
	}
	if date != "" {
		query = query.Where("show_time::date = ?", date)
	}

	err := query.Order("show_time ASC").Find(&schedules).Error
	return schedules, err
}

func (r *ScheduleRepository) FindConflicting(studioID uint, showTime, endShow time.Time, excludeID uint) (int64, error) {
	var schedules []models.Schedule
	cleanupTime := 30
	newEndTimeWithCleanup := endShow.Add(time.Duration(cleanupTime) * time.Minute)

	query := config.DB.Model(&models.Schedule{}).
		Where("studio_id = ? AND show_time::date = ?::date", studioID, showTime)

	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}

	if err := query.Order("show_time ASC").Find(&schedules).Error; err != nil {
		return 0, err
	}

	var count int64
	for _, existing := range schedules {
		existingEndTimeWithCleanup := existing.EndShow.Add(time.Duration(cleanupTime) * time.Minute)

		if existing.ShowTime.Before(newEndTimeWithCleanup) && showTime.Before(existingEndTimeWithCleanup) {
			count++
		}
	}

	return count, nil
}

func (r *ScheduleRepository) HasBookings(scheduleID uint) (bool, error) {
	var count int64
	err := config.DB.Model(&models.BookingSeat{}).
		Where("schedule_id = ?", scheduleID).
		Count(&count).Error
	return count > 0, err
}

func (r *ScheduleRepository) Create(schedule *models.Schedule) error {
	return config.DB.Create(schedule).Error
}

func (r *ScheduleRepository) CreateBatch(schedules []models.Schedule) error {
	return config.DB.CreateInBatches(schedules, 100).Error
}

func (r *ScheduleRepository) Update(schedule *models.Schedule) error {
	return config.DB.Save(schedule).Error
}

func (r *ScheduleRepository) Delete(id uint) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("schedule_id = ?", id).Delete(&models.SchedulePrice{}).Error; err != nil {
			return err
		}

		return tx.Delete(&models.Schedule{}, id).Error
	})
}

func calculateEndShowTime(showTime time.Time, duration int) time.Time {
	return showTime.Add(time.Duration(duration) * time.Minute)
}
