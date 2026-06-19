package cmd

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bioskop-backend/config"
	"bioskop-backend/routes"
)

func RunServer() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r := routes.SetupRoutes()

	fmt.Println("========================================")
	fmt.Printf("  Server berjalan di http://localhost:%s\n", port)
	fmt.Println("========================================")
	fmt.Println("  GET  /api/health     - Health check")
	fmt.Println("========================================")

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	// Start server in goroutine
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("Server error: %s (restart in 3 seconds...)\n", err)
			time.Sleep(3 * time.Second)
			// Restart server
			go RunServer()
		}
	}()

	// Tunggu signal untuk shutdown manual
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\nShutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %s\n", err)
	}

	// Tutup koneksi database
	sqlDB, err := config.DB.DB()
	if err == nil {
		sqlDB.Close()
	}

	fmt.Println("Server stopped!")
}
