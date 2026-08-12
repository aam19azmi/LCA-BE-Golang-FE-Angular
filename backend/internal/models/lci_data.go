package models

import (
	"time"
	"gorm.io/gorm"
)

type LCIData struct {
	ID               uint           `gorm:"primaryKey" json:"id"`
	ProjectID        uint           `gorm:"not null" json:"project_id"`
	EmissionFactorID uint           `gorm:"not null" json:"emission_factor_id"`
	EmissionFactor   *EmissionFactor`gorm:"foreignKey:EmissionFactorID" json:"emission_factor,omitempty"`
	Quantity         float64        `gorm:"not null" json:"quantity"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}
