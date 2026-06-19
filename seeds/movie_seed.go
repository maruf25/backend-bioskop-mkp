package seeds

import (
	"fmt"
	"gorm.io/gorm"
	"bioskop-backend/models"
)

func SeedMovies(db *gorm.DB) {
	var count int64
	db.Model(&models.Movie{}).Count(&count)
	if count > 0 {
		fmt.Println("[SEED] Movies sudah ada, skip")
		return
	}

	movies := []models.Movie{
		{
			Title:           "Avengers: Secret Wars",
			Synopsis:        "Para Avengers kembali untuk petualangan terbesar melawan ancaman multiverse.",
			DurationMinutes: 160,
			Genre:           "Action, Sci-Fi",
			Rating:          "PG-13",
			Status:          "now_showing",
		},
		{
			Title:           "Dilan 1991",
			Synopsis:        "Kelanjutan kisah cinta Dilan dan Milea di tahun 1991.",
			DurationMinutes: 120,
			Genre:           "Romance, Drama",
			Rating:          "R13",
			Status:          "now_showing",
		},
		{
			Title:           "Toy Story 5",
			Synopsis:        "Woody dan Buzz kembali dalam petualangan baru yang lebih seru.",
			DurationMinutes: 105,
			Genre:           "Animation, Comedy",
			Rating:          "SU",
			Status:          "coming_soon",
		},
	}
	for _, m := range movies {
		db.Create(&m)
	}

	fmt.Println("[SEED] 3 movies inserted")
}
