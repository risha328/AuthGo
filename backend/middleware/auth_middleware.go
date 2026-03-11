package middleware

import (
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func Protected(c *fiber.Ctx) error {

	tokenString := c.Get("Authorization")

	tokenString = strings.Replace(tokenString, "Bearer ", "", 1)

	token, _ := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(os.Getenv("JWT_SECRET")), nil
	})

	if !token.Valid {
		return c.Status(401).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	return c.Next()
}
