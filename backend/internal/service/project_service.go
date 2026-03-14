package service

import (
	"backend/internal/models"
	"backend/internal/repository"
	"context"
)

type ProjectService struct {
	repo *repository.ProjectRepository
}

func NewProjectService(repo *repository.ProjectRepository) *ProjectService {
	return &ProjectService{
		repo: repo,
	}
}

func (s *ProjectService) ListUserProjects(ctx context.Context, owner string) ([]models.Project, error) {
	return s.repo.GetByOwner(ctx, owner)
}

func (s *ProjectService) Create(ctx context.Context, p *models.Project) error {
	return s.repo.Create(ctx, p)
}

func (s *ProjectService) GetByOwner(ctx context.Context, ownerID string) ([]models.Project, error) {
	return s.repo.GetByOwner(ctx, ownerID)
}

func (s *ProjectService) GetByID(ctx context.Context, id uint, ownerID string) (*models.Project, error) {
	return s.repo.GetByID(ctx, id, ownerID)
}

func (s *ProjectService) Update(ctx context.Context, id uint, ownerID, name string) error {
	return s.repo.Update(ctx, id, ownerID, name)
}

func (s *ProjectService) Delete(ctx context.Context, id uint, ownerID string) error {
	return s.repo.Delete(ctx, id, ownerID)
}