package cmd

import (
	"flag"

	"bioskop-backend/config"
	"bioskop-backend/seeds"
)

func init() {
	Register(&Command{
		Flag:    flag.Bool("seed", false, "Seed data (tanpa server)"),
		Execute: RunSeed,
	})
}

func RunSeed() {
	seeds.SeedAll(config.DB)
}
