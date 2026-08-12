package services

import (
	"lca-backend/internal/calculators"
	"lca-backend/internal/models"
	"lca-backend/internal/repositories"
)

type LCIService struct {
	repo *repositories.LCIRepository
}

func NewLCIService(repo *repositories.LCIRepository) *LCIService {
	return &LCIService{repo: repo}
}

func (s *LCIService) CreateProject(name, description string, userID uint) (*models.LCIProject, error) {
	project := &models.LCIProject{
		Name:        name,
		Description: description,
		UserID:      userID,
	}

	if err := s.repo.CreateProject(project); err != nil {
		return nil, err
	}
	return project, nil
}

func (s *LCIService) AddItem(projectID, efID uint, quantity float64) (*models.LCIData, error) {
	item := &models.LCIData{
		ProjectID:        projectID,
		EmissionFactorID: efID,
		Quantity:         quantity,
	}

	if err := s.repo.AddItemToProject(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *LCIService) GetUserProjects(userID uint) ([]models.LCIProject, error) {
	return s.repo.GetProjectsByUserID(userID)
}

func (s *LCIService) CalculateProjectImpact(projectID uint) (*calculators.ImpactResult, error) {
	project, err := s.repo.GetProjectByID(projectID)
	if err != nil {
		return nil, err
	}

	result := calculators.CalculateTotalImpact(project)
	return result, nil
}

func (s *LCIService) UpdateProject(id uint, name, description string) (*models.LCIProject, error) {
	project, err := s.repo.GetProjectByID(id)
	if err != nil {
		return nil, err
	}
	
	project.Name = name
	project.Description = description

	if err := s.repo.UpdateProject(project); err != nil {
		return nil, err
	}
	return project, nil
}

func (s *LCIService) DeleteProject(id uint) error {
	project, err := s.repo.GetProjectByID(id)
	if err != nil {
		return err
	}
	return s.repo.DeleteProject(project)
}

func (s *LCIService) UpdateItem(id uint, quantity float64) (*models.LCIData, error) {
	item, err := s.repo.GetItemByID(id)
	if err != nil {
		return nil, err
	}
	item.Quantity = quantity
	if err := s.repo.UpdateItem(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *LCIService) DeleteItem(id uint) error {
	item, err := s.repo.GetItemByID(id)
	if err != nil {
		return err
	}
	return s.repo.DeleteItem(item)
}
