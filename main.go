package main

import (
	"log"

	"github.com/joho/godotenv"
	"bioskop-backend/cmd"
	"bioskop-backend/config"
)

func main() {
	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env tidak ditemukan")
	}

	// Koneksi database
	config.ConnectDatabase()

	// Parse flags & jalankan command
	cmd.ParseFlags()
	cmd.Run()
}
