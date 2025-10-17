package adapter

import (
	model "github.com/danielgalindoj/school_back/internal/student/domain/model"
	"github.com/danielgalindoj/school_back/internal/student/usecases"
	"github.com/gofiber/fiber/v2"
)

type StudentHandler struct {
	service *usecases.StudentService
}

func NewStudentHandler(service *usecases.StudentService) *StudentHandler {
	return &StudentHandler{service: service}
}

func (h *StudentHandler) Save(c *fiber.Ctx) error {
	var student model.Student
	if err := c.BodyParser(&student); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Datos inválidos, porque: " + err.Error()})
	}

	if err := h.service.Save(&student); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Error al crear, porque: " + err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(student)
}
