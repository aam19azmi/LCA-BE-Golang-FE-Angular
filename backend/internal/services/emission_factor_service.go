package services

import (
	"lca-backend/internal/models"
	"lca-backend/internal/repositories"
)

type EmissionFactorService struct {
	repo *repositories.EmissionFactorRepository
}

func NewEmissionFactorService(repo *repositories.EmissionFactorRepository) *EmissionFactorService {
	return &EmissionFactorService{repo: repo}
}

func (s *EmissionFactorService) Create(name, category, unit, source string, value float64) (*models.EmissionFactor, error) {
	ef := &models.EmissionFactor{
		Name:     name,
		Category: category,
		Value:    value,
		Unit:     unit,
		Source:   source,
	}

	if err := s.repo.Create(ef); err != nil {
		return nil, err
	}

	return ef, nil
}

func (s *EmissionFactorService) GetAll() ([]models.EmissionFactor, error) {
	return s.repo.FindAll()
}

func (s *EmissionFactorService) GetByID(id uint) (*models.EmissionFactor, error) {
	return s.repo.FindByID(id)
}

func (s *EmissionFactorService) Update(id uint, name, category, unit, source string, value float64) (*models.EmissionFactor, error) {
	ef, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	ef.Name = name
	ef.Category = category
	ef.Unit = unit
	ef.Source = source
	ef.Value = value

	if err := s.repo.Update(ef); err != nil {
		return nil, err
	}

	return ef, nil
}

func (s *EmissionFactorService) Delete(id uint) error {
	ef, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	return s.repo.Delete(ef)
}
