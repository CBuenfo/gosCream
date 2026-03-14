package database

import (
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL not set in environment")
	}

	var err error
	maxRetries := 10
	retryDelay := 2 * time.Second

	for i := 1; i <= maxRetries; i++ {

		DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {

			// verify connection is actually alive
			sqlDB, errPing := DB.DB()
			if errPing == nil {
				if errPing = sqlDB.Ping(); errPing == nil {
					log.Println("✅ Connected to database")
					return DB, nil
				}
			}
			err = errPing
		}

		log.Printf("⏳ Database not ready (attempt %d/%d): %v\n", i, maxRetries, err)
		time.Sleep(retryDelay)
	}

	log.Fatal("❌ Could not connect to database after retries")
	return nil, err
}