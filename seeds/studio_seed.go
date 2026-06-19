package seeds

import (
	"fmt"
	"gorm.io/gorm"
	"bioskop-backend/models"
)

func SeedStudios(db *gorm.DB) {
	var count int64
	db.Model(&models.Studio{}).Count(&count)
	if count > 0 {
		fmt.Println("[SEED] Studios sudah ada, skip")
		return
	}

	var branch1ID, branch2ID, layout1ID, layout2ID uint
	db.Model(&models.Branch{}).Where("name = ?", "XXI Plaza Senayan").Pluck("id", &branch1ID)
	db.Model(&models.Branch{}).Where("name = ?", "CGV Mall Kelapa Gading").Pluck("id", &branch2ID)
	db.Model(&models.SeatLayout{}).Where("name = ?", "Studio Reguler 5x8").Pluck("id", &layout1ID)
	db.Model(&models.SeatLayout{}).Where("name = ?", "Studio VIP 4x6").Pluck("id", &layout2ID)

	// Hitung seat_capacity otomatis dari layout
	cap1 := countSeatsFromLayout(db, layout1ID)
	cap2 := countSeatsFromLayout(db, layout2ID)

	studios := []models.Studio{
		{BranchID: branch1ID, LayoutID: layout1ID, Name: "Studio 1", SeatCapacity: cap1, Class: "regular"},
		{BranchID: branch1ID, LayoutID: layout2ID, Name: "Studio 2", SeatCapacity: cap2, Class: "regular"},
		{BranchID: branch2ID, LayoutID: layout1ID, Name: "Studio 3", SeatCapacity: cap1, Class: "regular"},
	}
	for _, s := range studios {
		db.Create(&s)
	}

	fmt.Printf("[SEED] 3 studios inserted (capacity: Studio 1=%d, Studio 2=%d, Studio 3=%d)\n", cap1, cap2, cap1)
}

// countSeatsFromLayout hitung total kursi dari layout
func countSeatsFromLayout(db *gorm.DB, layoutID uint) int {
	var total int

	rows, _ := db.Model(&models.SeatLayoutCell{}).
		Select("seat_layout_cells.*, seat_types.seat_count").
		Joins("JOIN seat_types ON seat_types.id = seat_layout_cells.seat_type_id").
		Where("seat_layout_cells.layout_id = ? AND seat_types.seat_count > 0", layoutID).
		Rows()
	defer rows.Close()

	for rows.Next() {
		var cell models.SeatLayoutCell
		var seatCount int
		rows.Scan(&cell.ID, &cell.LayoutID, &cell.RowPos, &cell.ColPos, &cell.SeatTypeID, &seatCount)
		total += seatCount
	}

	return total
}
