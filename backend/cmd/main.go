package main

import (
	"auth-system/database"
	"auth-system/routes"

	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {

	godotenv.Load()

	app := fiber.New()

	database.ConnectDB()

	routes.AuthRoutes(app)

	app.Listen(":" + os.Getenv("PORT"))
}
