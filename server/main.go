package main

import (
	"log"
	"net-sentinel/api"
	"net-sentinel/model"
	"net-sentinel/monitor"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	db, err := gorm.Open(sqlite.Open("/app/data/sentinel.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	sqlDB, _ := db.DB()
	sqlDB.Exec("PRAGMA journal_mode=WAL;")

	if err := db.AutoMigrate(&model.Node{}, &model.PingResult{}); err != nil {
		log.Fatalf("failed to migrate: %v", err)
	}

	scheduler := monitor.NewScheduler(db)
	scheduler.Start()

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		AllowCredentials: true,
	}))

	handler := api.NewHandler(db, scheduler)
	handler.RegisterRoutes(r)

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
