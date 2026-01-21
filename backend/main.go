package main

import (
	"bills/internal/config"
	"bills/internal/database"
	"bills/internal/handlers"
	"bills/internal/seed"
	"fmt"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db := database.Init(cfg.DatabasePath)
	database.Migrate(db)

	seed.Seed(db)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/api/bills", handlers.GetBills(db))

	fmt.Printf("Server running at http://localhost:%s\n", cfg.ServerPort)
	r.Run(":" + cfg.ServerPort)
}
