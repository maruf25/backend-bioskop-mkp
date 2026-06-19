package seeds

import (
	"fmt"
	"gorm.io/gorm"
	"bioskop-backend/models"
)

func SeedLayouts(db *gorm.DB) {
	var count int64
	db.Model(&models.SeatLayout{}).Count(&count)
	if count > 0 {
		fmt.Println("[SEED] Layouts sudah ada, skip")
		return
	}

	// Ambil seat_type_id
	var regularID, vipID, coupleID, familyID, aisleID, emptyID uint
	db.Model(&models.SeatType{}).Where("code = ?", "regular").Pluck("id", &regularID)
	db.Model(&models.SeatType{}).Where("code = ?", "vip").Pluck("id", &vipID)
	db.Model(&models.SeatType{}).Where("code = ?", "couple").Pluck("id", &coupleID)
	db.Model(&models.SeatType{}).Where("code = ?", "family").Pluck("id", &familyID)
	db.Model(&models.SeatType{}).Where("code = ?", "aisle").Pluck("id", &aisleID)
	db.Model(&models.SeatType{}).Where("code = ?", "empty").Pluck("id", &emptyID)

	// Layout 1: Studio Reguler 5x8
	layout1 := models.SeatLayout{
		Name:        "Studio Reguler 5x8",
		Description: "Layout studio reguler, 5 baris, 8 kolom",
		TotalRows:   5,
		TotalCols:   8,
	}
	db.Create(&layout1)

	for row := 0; row < 5; row++ {
		for col := 1; col <= 8; col++ {
			var stID uint
			if col == 5 {
				stID = aisleID
			} else if row < 2 {
				stID = regularID
			} else if row == 2 {
				stID = vipID
			} else if row == 3 {
				if col <= 4 {
					stID = familyID
				} else if col >= 6 {
					stID = coupleID
				} else {
					stID = emptyID
				}
			} else {
				stID = regularID
			}

			cell := models.SeatLayoutCell{
				LayoutID:   layout1.ID,
				RowPos:     row + 1,
				ColPos:     col,
				SeatTypeID: stID,
			}
			db.Create(&cell)
		}
	}

	// Layout 2: Studio VIP 4x6
	layout2 := models.SeatLayout{
		Name:        "Studio VIP 4x6",
		Description: "Layout VIP, 4 baris, 6 kolom",
		TotalRows:   4,
		TotalCols:   6,
	}
	db.Create(&layout2)

	for row := 0; row < 4; row++ {
		for col := 1; col <= 6; col++ {
			var stID uint
			if col == 4 {
				stID = aisleID
			} else {
				stID = vipID
			}
			cell := models.SeatLayoutCell{
				LayoutID:   layout2.ID,
				RowPos:     row + 1,
				ColPos:     col,
				SeatTypeID: stID,
			}
			db.Create(&cell)
		}
	}

	fmt.Println("[SEED] 2 layouts inserted")
}
