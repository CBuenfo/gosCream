package repository

import (
	"backend/internal/models"
	"context"
	"log"

	"gorm.io/gorm"
)

type ProjectRepository struct {
	DB *gorm.DB
}

func NewProjectRepository(db *gorm.DB) *ProjectRepository {
	return &ProjectRepository{DB: db}
}

func (r *ProjectRepository) GetByOwner(ctx context.Context, ownerID string) ([]models.Project, error) {
	log.Println("DB: GetByOwner for", ownerID)

	var projects []models.Project

	err := r.DB.WithContext(ctx).
		Where("owner = ?", ownerID).
		Order("created_at DESC").
		Find(&projects).Error

	if err != nil {
		log.Println("DB Query Error:", err)
		return nil, err
	}

	log.Println("DB returned", len(projects), "projects")
	return projects, nil
}

func (r *ProjectRepository) GetByID(ctx context.Context, id uint, ownerID string) (*models.Project, error) {

	log.Println("Request to get project by ID:", id)

	var p models.Project

	err := r.DB.WithContext(ctx).
		Where("id = ? AND owner = ?", id, ownerID).
		First(&p).Error

	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (r *ProjectRepository) Create(ctx context.Context, p *models.Project) error {

	log.Println("Inserting project to database")

	return r.DB.WithContext(ctx).
		Create(p).Error
}

func (r *ProjectRepository) Update(ctx context.Context, id uint, ownerID, name string) error {

	log.Println("Updating project in database")

	return r.DB.WithContext(ctx).
		Model(&models.Project{}).
		Where("id = ? AND owner = ?", id, ownerID).
		Update("name", name).Error
}

func (r *ProjectRepository) Delete(ctx context.Context, id uint, ownerID string) error {

	log.Println("Deleting project from database")

	return r.DB.WithContext(ctx).
		Where("id = ? AND owner = ?", id, ownerID).
		Delete(&models.Project{}).Error
}

