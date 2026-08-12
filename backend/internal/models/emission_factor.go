package models

import (
	"time"
	"gorm.io/gorm"
)

type EmissionFactor struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"not null" json:"name"`
	Category  string         `gorm:"not null" json:"category"`
	Value     float64        `gorm:"not null" json:"value"`
	Unit      string         `gorm:"not null" json:"unit"`
	Source    string         `json:"source"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
