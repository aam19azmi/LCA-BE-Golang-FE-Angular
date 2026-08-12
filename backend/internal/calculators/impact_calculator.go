package calculators

import (
	"lca-backend/internal/models"
)

// ImpactResult holds the calculated impact
type ImpactResult struct {
	ProjectID     uint    `json:"project_id"`
	TotalEmission float64 `json:"total_emission"`
	Unit          string  `json:"unit"` // e.g., kgCO2e
}

// CalculateTotalImpact computes the sum of (Quantity * EmissionFactor.Value)
func CalculateTotalImpact(project *models.LCIProject) *ImpactResult {
	var total float64 = 0

	for _, item := range project.Items {
		if item.EmissionFactor != nil {
			total += item.Quantity * item.EmissionFactor.Value
		}
	}

	return &ImpactResult{
		ProjectID:     project.ID,
		TotalEmission: total,
		Unit:          "kg CO2e",
	}
}
