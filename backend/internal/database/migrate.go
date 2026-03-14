package database

import (
	"log"
	"gorm.io/gorm"
	"backend/internal/models"
)


func RunMigrations(db *gorm.DB) error {
	log.Println("Running migrations...")

	// Auto create / update tables
	err := db.AutoMigrate(
		&models.Project{},
	)

	if err != nil {
		return err
	}

	// Optional: Seed dummy data
	return seed(db)
}

func seed(db *gorm.DB) error {
	var count int64
	db.Model(&models.Project{}).Count(&count)

	
	log.Println("Checking if seed data exists...")
	if count > 0 {
		return nil // Already seeded
	}

	projects := []models.Project{
		{Name: "Project Alpha", Description: "Seeded project", Owner: "google-oauth2|113438989530427937694"},
		{Name: "Second Project", Description: "Another seeded project", Owner: "google-oauth2|113438989530427937694"},
		{Name: "Internal Tooling", Description: "Another seeded project", Owner: "google-oauth2|113438989530427937694"},
	}

	err := db.Create(&projects).Error
	if err != nil {
		return err
	}

	log.Println("Dummy data inserted.")

	return nil
}