package src

import (
	"fiber_frame_work_tuto2/src/db"
	"log"
	"fiber_frame_work_tuto2/src/routes"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
)

func SetupApp() *fiber.App {
	app := fiber.New()
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}	

	db.ConnectDB()
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})
	routes.AuthRoutes(app)
	routes.TodoRoutes(app)
	return app
}