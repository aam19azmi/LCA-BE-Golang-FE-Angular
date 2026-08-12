package routes

import (
	"lca-backend/internal/config"
	"lca-backend/internal/handlers"
	"lca-backend/internal/middlewares"
	"lca-backend/internal/repositories"
	"lca-backend/internal/services"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	// Setup dependencies
	userRepo := repositories.NewUserRepository(config.DB)
	authService := services.NewAuthService(userRepo)
	authHandler := handlers.NewAuthHandler(authService)

	efRepo := repositories.NewEmissionFactorRepository(config.DB)
	efService := services.NewEmissionFactorService(efRepo)
	efHandler := handlers.NewEmissionFactorHandler(efService)

	lciRepo := repositories.NewLCIRepository(config.DB)
	lciService := services.NewLCIService(lciRepo)
	lciHandler := handlers.NewLCIHandler(lciService)

	api := app.Group("/api")

	// Auth routes
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)

	// Protected routes
	protected := api.Group("/", middlewares.Protected())
	
	users := protected.Group("/users")
	users.Get("/me", authHandler.GetMe)

	ef := protected.Group("/emission-factors")
	ef.Post("/", middlewares.AdminOnly(), efHandler.Create) // Ensure create is also admin only!
	ef.Get("/export/csv", efHandler.ExportCSV)
	ef.Post("/import/csv", middlewares.AdminOnly(), efHandler.ImportCSV)
	ef.Get("/", efHandler.GetAll)
	ef.Get("/:id", efHandler.GetByID)
	ef.Put("/:id", middlewares.AdminOnly(), efHandler.Update)
	ef.Delete("/:id", middlewares.AdminOnly(), efHandler.Delete)

	lci := protected.Group("/projects")
	lci.Post("/", lciHandler.CreateProject)
	lci.Get("/", lciHandler.GetMyProjects)
	lci.Put("/:id", lciHandler.UpdateProject)
	lci.Delete("/:id", lciHandler.DeleteProject)
	lci.Post("/:id/items", lciHandler.AddItem)
	lci.Put("/:id/items/:itemId", lciHandler.UpdateItem)
	lci.Delete("/:id/items/:itemId", lciHandler.DeleteItem)
	lci.Get("/:id/calculate", lciHandler.CalculateImpact)
}
