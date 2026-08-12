package handlers

import (
	"strconv"
	"lca-backend/internal/services"
	"github.com/gofiber/fiber/v2"
)

type LCIHandler struct {
	lciService *services.LCIService
}

func NewLCIHandler(lciService *services.LCIService) *LCIHandler {
	return &LCIHandler{lciService: lciService}
}

type CreateProjectInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (h *LCIHandler) CreateProject(c *fiber.Ctx) error {
	var input CreateProjectInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid input"})
	}

	userID := c.Locals("user_id").(float64)

	project, err := h.lciService.CreateProject(input.Name, input.Description, uint(userID))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(project)
}

type AddItemInput struct {
	EmissionFactorID uint    `json:"emission_factor_id"`
	Quantity         float64 `json:"quantity"`
}

func (h *LCIHandler) AddItem(c *fiber.Ctx) error {
	projectIDParam := c.Params("id")
	projectID, err := strconv.Atoi(projectIDParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid project id"})
	}

	var input AddItemInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid input"})
	}

	item, err := h.lciService.AddItem(uint(projectID), input.EmissionFactorID, input.Quantity)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(item)
}

func (h *LCIHandler) GetMyProjects(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(float64)
	
	projects, err := h.lciService.GetUserProjects(uint(userID))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(projects)
}

func (h *LCIHandler) CalculateImpact(c *fiber.Ctx) error {
	projectIDParam := c.Params("id")
	projectID, err := strconv.Atoi(projectIDParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid project id"})
	}

	result, err := h.lciService.CalculateProjectImpact(uint(projectID))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "project not found or calculation failed"})
	}

	return c.JSON(result)
}

func (h *LCIHandler) UpdateProject(c *fiber.Ctx) error {
	projectIDParam := c.Params("id")
	projectID, err := strconv.Atoi(projectIDParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid project id"})
	}

	var input CreateProjectInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid input"})
	}

	project, err := h.lciService.UpdateProject(uint(projectID), input.Name, input.Description)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(project)
}

func (h *LCIHandler) DeleteProject(c *fiber.Ctx) error {
	projectIDParam := c.Params("id")
	projectID, err := strconv.Atoi(projectIDParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid project id"})
	}

	if err := h.lciService.DeleteProject(uint(projectID)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

type UpdateItemInput struct {
	Quantity float64 `json:"quantity"`
}

func (h *LCIHandler) UpdateItem(c *fiber.Ctx) error {
	itemIDParam := c.Params("itemId")
	itemID, err := strconv.Atoi(itemIDParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid item id"})
	}

	var input UpdateItemInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid input"})
	}

	item, err := h.lciService.UpdateItem(uint(itemID), input.Quantity)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(item)
}

func (h *LCIHandler) DeleteItem(c *fiber.Ctx) error {
	itemIDParam := c.Params("itemId")
	itemID, err := strconv.Atoi(itemIDParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid item id"})
	}

	if err := h.lciService.DeleteItem(uint(itemID)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
