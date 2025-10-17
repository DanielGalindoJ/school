package db

import (
	"fmt"
	"log"

	"github.com/danielgalindoj/school_back/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewDb(dbConfig config.ConfigDb) *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		dbConfig.DbHost,
		dbConfig.DbUser,
		dbConfig.DbPassword,
		dbConfig.DbName,
		"5432",
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Error conectando a la base de datos: ", err)
	}
	// Migramos las tablas
	Migrate(db)

	return db
}
