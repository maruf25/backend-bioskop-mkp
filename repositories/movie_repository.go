package repositories

import (
	"bioskop-backend/config"
	"bioskop-backend/models"
)

type MovieRepository struct{}

func NewMovieRepository() *MovieRepository {
	return &MovieRepository{}
}

func (r *MovieRepository) FindByID(id uint) (*models.Movie, error) {
	var movie models.Movie
	err := config.DB.First(&movie, id).Error
	return &movie, err
}
