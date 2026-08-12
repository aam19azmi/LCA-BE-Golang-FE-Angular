package config

import (
	"log"

	"lca-backend/internal/models"
	"golang.org/x/crypto/bcrypt"
)

func SeedDatabase() {
	if DB == nil {
		log.Println("Database connection is not initialized.")
		return
	}

	// 1. Seed Admin User
	var adminUser models.User
	err := DB.Where("email = ?", "admin@example.com").First(&adminUser).Error
	if err != nil {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("rahasia_banget"), 10)
		adminUser = models.User{
			Name:     "Admin User",
			Email:    "admin@example.com",
			Password: string(hashedPassword),
			Role:     models.RoleAdmin,
		}
		DB.Create(&adminUser)
		log.Println("Admin user seeded.")
	} else {
		// Ensure the admin user has the admin role
		if adminUser.Role != models.RoleAdmin {
			adminUser.Role = models.RoleAdmin
			DB.Save(&adminUser)
			log.Println("Admin user role updated to admin.")
		}
	}

	// 2. Seed Emission Factors
	factors := []models.EmissionFactor{
		{Name: "Grid Electricity", Category: "Energy", Value: 0.453, Unit: "kgCO2e/kWh", Source: "EPA 2026"},
		{Name: "Diesel Fuel", Category: "Fuel", Value: 2.68, Unit: "kgCO2e/liter", Source: "Defra 2026"},
		{Name: "Steel (Recycled)", Category: "Materials", Value: 1.25, Unit: "kgCO2e/kg", Source: "Ecoinvent 3.9"},
	}

	for i := range factors {
		var ef models.EmissionFactor
		if DB.Where("name = ?", factors[i].Name).First(&ef).Error != nil {
			DB.Create(&factors[i])
			log.Printf("Emission factor %s seeded.", factors[i].Name)
		} else {
			factors[i] = ef
		}
	}

	efGrid := factors[0]
	efDiesel := factors[1]
	efSteel := factors[2]

	// 3. Seed Projects
	projects := []models.LCIProject{
		{Name: "Factory Alpha Setup", Description: "Initial setup emissions for Alpha plant.", UserID: adminUser.ID},
		{Name: "Q3 Delivery Logistics", Description: "Fuel usage for Q3 delivery fleet.", UserID: adminUser.ID},
	}

	for i := range projects {
		var p models.LCIProject
		if DB.Where("name = ?", projects[i].Name).First(&p).Error != nil {
			DB.Create(&projects[i])
			log.Printf("Project %s seeded.", projects[i].Name)
		} else {
			p.UserID = adminUser.ID
			DB.Save(&p)
			projects[i] = p
		}
	}

	p1 := projects[0]
	p2 := projects[1]

	// 4. Seed LCIData Items
	// Only seed if they don't have items already
	var itemCount1 int64
	DB.Model(&models.LCIData{}).Where("project_id = ?", p1.ID).Count(&itemCount1)
	if itemCount1 == 0 {
		DB.Create(&models.LCIData{ProjectID: p1.ID, EmissionFactorID: efGrid.ID, Quantity: 15000})
		DB.Create(&models.LCIData{ProjectID: p1.ID, EmissionFactorID: efSteel.ID, Quantity: 2500})
		log.Println("LCI data items for Project 1 seeded.")
	}

	var itemCount2 int64
	DB.Model(&models.LCIData{}).Where("project_id = ?", p2.ID).Count(&itemCount2)
	if itemCount2 == 0 {
		DB.Create(&models.LCIData{ProjectID: p2.ID, EmissionFactorID: efDiesel.ID, Quantity: 3200})
		log.Println("LCI data items for Project 2 seeded.")
	}
}
