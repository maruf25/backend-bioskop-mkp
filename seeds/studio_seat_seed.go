package seeds

import (
	"fmt"
	"gorm.io/gorm"
	"bioskop-backend/models"
)

func SeedStudioSeats(db *gorm.DB) {
	var count int64
	db.Model(&models.StudioSeat{}).Count(&count)
	if count > 0 {
		fmt.Println("[SEED] StudioSeats sudah ada, skip")
		return
	}

	var studios []models.Studio
	db.Find(&studios)

	rowLabels := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"}

	for _, studio := range studios {
		var cells []models.SeatLayoutCell
		db.Table("seat_layout_cells").
			Select("seat_layout_cells.*, seat_types.seat_count").
			Joins("JOIN seat_types ON seat_types.id = seat_layout_cells.seat_type_id").
			Where("seat_layout_cells.layout_id = ? AND seat_types.seat_count > 0", studio.LayoutID).
			Order("row_pos, col_pos").
			Find(&cells)

		var seatCount int
		for _, cell := range cells {
			var seatType models.SeatType
			db.First(&seatType, cell.SeatTypeID)

			seat := models.StudioSeat{
				StudioID:   studio.ID,
				SeatTypeID: cell.SeatTypeID,
				RowLabel:   rowLabels[cell.RowPos-1],
				SeatNumber: seatCount + 1,
				IsActive:   true,
				ColSpan:    seatType.SeatCount,
			}
			db.Create(&seat)
			seatCount += seatType.SeatCount
		}

		if seatCount != studio.SeatCapacity {
			fmt.Printf("[SEED] WARNING: %s capacity=%d tapi generated=%d\n", studio.Name, studio.SeatCapacity, seatCount)
		}

		fmt.Printf("[SEED] %s: %d seats generated\n", studio.Name, seatCount)
	}
}
