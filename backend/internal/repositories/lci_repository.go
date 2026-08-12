package repositories

import (
	"lca-backend/internal/models"
	"gorm.io/gorm"
)

type LCIRepository struct {
	db *gorm.DB
}

func NewLCIRepository(db *gorm.DB) *LCIRepository {
	return &LCIRepository{db: db}
}

func (r *LCIRepository) CreateProject(project *models.LCIProject) error {
	return r.db.Create(project).Error
}

func (r *LCIRepository) GetProjectsByUserID(userID uint) ([]models.LCIProject, error) {
	var projects []models.LCIProject
	err := r.db.Preload("Items").Preload("Items.EmissionFactor").Where("user_id = ?", userID).Find(&projects).Error
	return projects, err
}

func (r *LCIRepository) GetProjectByID(id uint) (*models.LCIProject, error) {
	var project models.LCIProject
	err := r.db.Preload("Items").Preload("Items.EmissionFactor").First(&project, id).Error
	if err != nil {
		return nil, err
	}
	return &project, nil
}

func (r *LCIRepository) AddItemToProject(item *models.LCIData) error {
	return r.db.Create(item).Error
}

func (r *LCIRepository) UpdateProject(project *models.LCIProject) error {
	return r.db.Save(project).Error
}

func (r *LCIRepository) DeleteProject(project *models.LCIProject) error {
	// Cascade delete items
	if err := r.db.Where("project_id = ?", project.ID).Delete(&models.LCIData{}).Error; err != nil {
		return err
	}
	return r.db.Delete(project).Error
}

func (r *LCIRepository) UpdateItem(item *models.LCIData) error {
	return r.db.Save(item).Error
}

func (r *LCIRepository) DeleteItem(item *models.LCIData) error {
	return r.db.Delete(item).Error
}

func (r *LCIRepository) GetItemByID(id uint) (*models.LCIData, error) {
	var item models.LCIData
	err := r.db.First(&item, id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}
