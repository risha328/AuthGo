package routes

import (
	"auth-system/controllers"
	"auth-system/middleware"

	"github.com/gofiber/fiber/v2"
)

func AuthRoutes(app *fiber.App) {

	auth := app.Group("/auth")

	auth.Post("/register", controllers.Register)

	auth.Post("/login", controllers.Login)

	app.Get("/profile", middleware.Protected, controllers.Profile)
}
