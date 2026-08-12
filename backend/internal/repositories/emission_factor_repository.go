package repositories

import (
	"lca-backend/internal/models"
	"gorm.io/gorm"
)

type EmissionFactorRepository struct {
	db *gorm.DB
}

func NewEmissionFactorRepository(db *gorm.DB) *EmissionFactorRepository {
	return &EmissionFactorRepository{db: db}
}

func (r *EmissionFactorRepository) Create(ef *models.EmissionFactor) error {
	return r.db.Create(ef).Error
}

func (r *EmissionFactorRepository) FindAll() ([]models.EmissionFactor, error) {
	var efs []models.EmissionFactor
	err := r.db.Find(&efs).Error
	return efs, err
}

func (r *EmissionFactorRepository) FindByID(id uint) (*models.EmissionFactor, error) {
	var ef models.EmissionFactor
	err := r.db.First(&ef, id).Error
	if err != nil {
		return nil, err
	}
	return &ef, nil
}

func (r *EmissionFactorRepository) Update(ef *models.EmissionFactor) error {
	return r.db.Save(ef).Error
}

func (r *EmissionFactorRepository) Delete(ef *models.EmissionFactor) error {
	return r.db.Delete(ef).Error
}
