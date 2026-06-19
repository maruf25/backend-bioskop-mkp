package cmd

import (
	"flag"
	"fmt"
	"log"

	"bioskop-backend/config"
	"bioskop-backend/models"
)

func init() {
	Register(&Command{
		Flag:    flag.Bool("migrate", false, "Migrate saja (tanpa server)"),
		Execute: RunMigrate,
	})
}

func RunMigrate() {
	fmt.Println("Migrating...")

	err := config.DB.AutoMigrate(
		&models.User{},
		&models.Branch{},
		&models.SeatType{},
		&models.SeatLayout{},
		&models.SeatLayoutCell{},
		&models.Studio{},
		&models.StudioSeat{},
		&models.Movie{},
		&models.Schedule{},
		&models.SchedulePrice{},
		&models.Booking{},
		&models.BookingSeat{},
	)
	if err != nil {
		log.Fatal("Gagal migrate:", err)
	}

	fmt.Println("Migration selesai!")
}
