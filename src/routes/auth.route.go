package routes

import (
	"fiber_frame_work_tuto2/src/controllers"

	"github.com/gofiber/fiber/v3"
)

func AuthRoutes(app *fiber.App) {
	auth := app.Group("/auth")

	auth.Post("/register", controllers.RegisterUser) // /auth/register
	auth.Post("/login", controllers.LoginUser)       // /auth/login
	auth.Post("/logout", controllers.LogoutUser)     // /auth/logout
}