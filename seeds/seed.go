package seeds

import "gorm.io/gorm"

func SeedAll(db *gorm.DB) {
	SeedUsers(db)
	SeedSeatTypes(db)
	SeedBranches(db)
	SeedLayouts(db)
	SeedStudios(db)
	SeedStudioSeats(db)
	SeedMovies(db)
}
