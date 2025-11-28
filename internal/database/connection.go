package database

import (
	"fmt"
	"log"
	"novalux-backend/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() *gorm.DB {
	host := config.Cfg.DBHost
	port := config.Cfg.DBPort
	user := config.Cfg.DBUser
	pass := config.Cfg.DBPass
	name := config.Cfg.DBName

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, pass, name, port,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ failed to connect to postgres: %v", err)
	}

	DB = db
	log.Println("✅ PostgreSQL Connected")
	return db
}
