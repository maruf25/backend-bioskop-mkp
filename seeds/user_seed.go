package seeds

import (
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"bioskop-backend/models"
)

func SeedUsers(db *gorm.DB) {
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 0 {
		fmt.Println("[SEED] Users sudah ada, skip")
		return
	}

	// Admin
	adminHash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	admin := models.User{
		Name:         "Admin Bioskop",
		Email:        "admin@bioskop.com",
		Phone:        "081234567890",
		PasswordHash: string(adminHash),
		Role:         "admin",
	}
	if err := db.Create(&admin).Error; err != nil {
		log.Fatal("Gagal seed admin:", err)
	}

	// Customer
	custHash, _ := bcrypt.GenerateFromPassword([]byte("customer123"), bcrypt.DefaultCost)
	customer := models.User{
		Name:         "Budi Santoso",
		Email:        "budi@email.com",
		Phone:        "081234567891",
		PasswordHash: string(custHash),
		Role:         "customer",
	}
	db.Create(&customer)

	fmt.Println("[SEED] Users: admin@bioskop.com / admin123, budi@email.com / customer123")
}
