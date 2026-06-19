package cmd

import (
	"flag"
	"fmt"

	"bioskop-backend/config"
	"bioskop-backend/models"
)

func init() {
	Register(&Command{
		Flag:    flag.Bool("fresh", false, "Drop semua tabel, migrate ulang (tanpa server)"),
		Execute: RunFresh,
	})
}

func RunFresh() {
	fmt.Println("FRESH: Drop semua tabel...")
	config.DB.Migrator().DropTable(
		&models.BookingSeat{},
		&models.Booking{},
		&models.SchedulePrice{},
		&models.Schedule{},
		&models.Movie{},
		&models.StudioSeat{},
		&models.Studio{},
		&models.SeatLayoutCell{},
		&models.SeatType{},
		&models.SeatLayout{},
		&models.Branch{},
		&models.User{},
	)
	fmt.Println("Semua tabel di-drop!")

	RunMigrate()
}
