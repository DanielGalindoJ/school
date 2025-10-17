package main

import (
	"fmt"

	"github.com/danielgalindoj/school_back/cmd/logger"
	"github.com/danielgalindoj/school_back/cmd/middleware"
	"github.com/danielgalindoj/school_back/config"
	"github.com/danielgalindoj/school_back/internal/shared/db"
	"github.com/danielgalindoj/school_back/services"
	"github.com/gofiber/fiber/v2"
)

func main() {
	// Iniciamos la configuracion
	cfg := config.InitConfig()

	// Iniciamos servidor con fiber
	appFiber := fiber.New(fiber.Config{
		AppName: cfg.AppName,
	})

	// Añadirmos middlewares
	middleware.SetupMiddlewares(appFiber)
	logger.Info("Iniciando servidor...")

	// Iniciamos la conecion a la base de datos
	baseDeDatos := db.NewDb(cfg.ConfigDb)
	// Cerramos la sesion en caso de error con el defer
	sqlDB, err := baseDeDatos.DB()
	if err != nil {
		logger.Fatal(fmt.Errorf("error al obtener la instancia de la base de datos: %v", err))
	}
	defer sqlDB.Close()

	// Agrupammos las rutas con el nombre de la aplicacion en el inicio de cada ruta
	router := appFiber.Group("/" + cfg.AppName)

	router.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Inicio de la aplicacion " + cfg.AppName)
	})

	// Iniciamos los servicios que vamos a consumir
	services.Init(baseDeDatos, router, cfg)

	// Añadinos en escucha el puerto definido en las ENV
	logger.Fatal(appFiber.Listen(":" + cfg.Port))
}
