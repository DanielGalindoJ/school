package db

import (
	"log"

	"github.com/danielgalindoj/school_back/cmd/logger"
	model "github.com/danielgalindoj/school_back/internal/student/domain/model"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	logger.Info("Iniciando migración de tablas...")

	err := db.AutoMigrate(
		&model.Student{},
	)
	logger.Info("Tablas migradas exitosamente.")
	if err != nil {
		log.Fatal("Error al migrar tablas: ", err)
	}
}
