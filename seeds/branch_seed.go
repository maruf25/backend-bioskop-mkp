package seeds

import (
	"fmt"
	"gorm.io/gorm"
	"bioskop-backend/models"
)

func SeedBranches(db *gorm.DB) {
	var count int64
	db.Model(&models.Branch{}).Count(&count)
	if count > 0 {
		fmt.Println("[SEED] Branches sudah ada, skip")
		return
	}

	branches := []models.Branch{
		{City: "Jakarta", Name: "XXI Plaza Senayan", Address: "Jl. Asia Afrika No.8, Senayan", Phone: "021-5725555"},
		{City: "Jakarta", Name: "CGV Mall Kelapa Gading", Address: "Jl. Blvd. Kelapa Gading Blok M", Phone: "021-45856789"},
		{City: "Bandung", Name: "XXI Bandung Supermall", Address: "Jl. Batu Permata No.15, Buah Batu", Phone: "022-7301234"},
	}
	for _, b := range branches {
		db.Create(&b)
	}

	fmt.Println("[SEED] 3 branches inserted")
}
