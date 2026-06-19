package seeds

import (
	"fmt"
	"gorm.io/gorm"
	"bioskop-backend/models"
)

func SeedSeatTypes(db *gorm.DB) {
	var count int64
	db.Model(&models.SeatType{}).Count(&count)
	if count > 0 {
		fmt.Println("[SEED] SeatTypes sudah ada, skip")
		return
	}

	seatTypes := []models.SeatType{
		{Code: "regular", Name: "Regular", DefaultPrice: 50000, SeatCount: 1},
		{Code: "vip", Name: "VIP", DefaultPrice: 75000, SeatCount: 1},
		{Code: "couple", Name: "Couple", DefaultPrice: 100000, SeatCount: 2},
		{Code: "family", Name: "Family", DefaultPrice: 180000, SeatCount: 4},
		{Code: "aisle", Name: "Gang", DefaultPrice: 0, SeatCount: 0},
		{Code: "empty", Name: "Kosong", DefaultPrice: 0, SeatCount: 0},
	}
	for _, st := range seatTypes {
		db.Create(&st)
	}

	fmt.Println("[SEED] 6 seat types inserted")
}
