package db

import (
	"log"
	"os"

	"github.com/tranduythuat/go-url-shortener/internal/modules/url/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	dsn := os.Getenv("DB_DSN")
	log.Println("Connecting to:", dsn)

	if dsn == "" {
		log.Fatal("DB_DSN is not set")
	}

	log.Println("Connecting to:", dsn)

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	sqlDB, err := database.DB()
	if err != nil {
		log.Fatal(err)
	}

	if err = sqlDB.Ping(); err != nil {
		log.Fatal("Ping failed:", err)
	}

	if err := database.AutoMigrate(&model.URL{}); err != nil {
		log.Fatal("Migration failed:", err)
	}

	log.Println("✅ Database ready")

	return database
}
