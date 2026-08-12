package handlers

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"lca-backend/internal/services"
	"github.com/gofiber/fiber/v2"
)

type EmissionFactorHandler struct {
	efService *services.EmissionFactorService
}

func NewEmissionFactorHandler(efService *services.EmissionFactorService) *EmissionFactorHandler {
	return &EmissionFactorHandler{efService: efService}
}

type CreateEFInput struct {
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Value    float64 `json:"value"`
	Unit     string  `json:"unit"`
	Source   string  `json:"source"`
}

func (h *EmissionFactorHandler) Create(c *fiber.Ctx) error {
	var input CreateEFInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid input"})
	}

	ef, err := h.efService.Create(input.Name, input.Category, input.Unit, input.Source, input.Value)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(ef)
}

func (h *EmissionFactorHandler) GetAll(c *fiber.Ctx) error {
	efs, err := h.efService.GetAll()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(efs)
}

func (h *EmissionFactorHandler) GetByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id format"})
	}

	ef, err := h.efService.GetByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "emission factor not found"})
	}

	return c.JSON(ef)
}

func (h *EmissionFactorHandler) Update(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id format"})
	}

	var input CreateEFInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid input"})
	}

	ef, err := h.efService.Update(uint(id), input.Name, input.Category, input.Unit, input.Source, input.Value)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(ef)
}

func (h *EmissionFactorHandler) Delete(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id format"})
	}

	if err := h.efService.Delete(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *EmissionFactorHandler) ExportCSV(c *fiber.Ctx) error {
	efs, err := h.efService.GetAll()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	// Write header
	writer.Write([]string{"name", "category", "unit", "co2e_factor", "source"})

	// Write records
	for _, ef := range efs {
		writer.Write([]string{
			ef.Name,
			ef.Category,
			ef.Unit,
			fmt.Sprintf("%f", ef.Value),
			ef.Source,
		})
	}
	writer.Flush()

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=\"emission_factors.csv\"")
	return c.Send(buf.Bytes())
}

func (h *EmissionFactorHandler) ImportCSV(c *fiber.Ctx) error {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "File required"})
	}

	file, err := fileHeader.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to open file"})
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Failed to parse CSV"})
	}

	if len(records) < 2 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "CSV must contain header and at least one record"})
	}

	// Assuming header order is strict or simple index matching for MVP
	// name,category,unit,co2e_factor,source
	importedCount := 0
	for i, row := range records {
		if i == 0 {
			continue // Skip header
		}
		if len(row) < 5 {
			continue // Skip malformed rows
		}
		
		name := row[0]
		category := row[1]
		unit := row[2]
		value, err := strconv.ParseFloat(row[3], 64)
		if err != nil {
			continue // Skip invalid float
		}
		source := row[4]

		_, err = h.efService.Create(name, category, unit, source, value)
		if err == nil {
			importedCount++
		}
	}

	return c.JSON(fiber.Map{
		"message": fmt.Sprintf("Successfully imported %d records", importedCount),
	})
}
