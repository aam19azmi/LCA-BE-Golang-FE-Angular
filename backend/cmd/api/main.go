package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
	"lca-backend/internal/config"
	"lca-backend/internal/models"
	"lca-backend/internal/routes"
)

func main() {
	// Load environment variables if .env file exists
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	// Connect to Database
	config.ConnectDB()

	// AutoMigrate Database Models
	err = config.DB.AutoMigrate(&models.User{}, &models.EmissionFactor{}, &models.LCIProject{}, &models.LCIData{})
	if err != nil {
		log.Fatal("Failed to auto migrate database schemas", err)
	}
	log.Println("Database schemas migrated successfully")

	// Seed initial data
	config.SeedDatabase()

	// Initialize Fiber app
	app := fiber.New()
	
	// Add CORS middleware
	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:4200",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	// Simple route for testing
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "success",
			"message": "LCA API is running",
		})
	})

	// Setup API Routes
	routes.SetupRoutes(app)

	// Get port from env or default to 3000
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Server listening on port %s", port)
	log.Fatal(app.Listen(":" + port))
}
