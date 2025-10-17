package services

import (
	"github.com/danielgalindoj/school_back/cmd/logger"
	"github.com/danielgalindoj/school_back/config"
	studentAdapter "github.com/danielgalindoj/school_back/internal/student/adapter"
	studentRepo "github.com/danielgalindoj/school_back/internal/student/adapter/repository"
	studentUsecase "github.com/danielgalindoj/school_back/internal/student/usecases"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func Init(dbs *gorm.DB, app fiber.Router, cfg *config.Config) {

	initStudent(app, studentRepo.NewStudentRepository(dbs))
}

func initStudent(router fiber.Router, studentRepo studentRepo.StudentRepository) {
	logger.Info("Se inician servicios de estudiante...")

	studentService := studentUsecase.NewStudentService(studentRepo)
	studentHandler := studentAdapter.NewStudentHandler(studentService)

	studentGroup := router.Group("/students")

	studentGroup.Post("/", studentHandler.Save)
}
