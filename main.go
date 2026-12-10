package main

import (
	"educonnect-api/config"
	"educonnect-api/database"
	"educonnect-api/routes"
	"fmt"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// 1. Load konfigurasi & environment (.env)
	cfg := config.LoadConfig()

	// 2. Koneksi ke PostgreSQL via GORM
	db := config.ConnectDatabase(cfg)

	// 3. Auto-migrate & seed data awal
	if err := database.MigrateAndSeed(db); err != nil {
		log.Fatalf("Gagal migrasi/seeding database: %v", err)
	}

	// 4. Inisialisasi Echo
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Health check endpoint
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "ok",
			"service": "EduConnect API",
		})
	})

	// Daftarkan semua route aplikasi (/gateway/...)
	routes.RegisterRoutes(e, db, cfg)

	// 5. Jalankan server
	addr := fmt.Sprintf(":%s", cfg.AppPort)
	log.Printf("Server EduConnect berjalan di http://localhost%s", addr)
	if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server berhenti dengan error: %v", err)
	}
}
