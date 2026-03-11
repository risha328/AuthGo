package controllers

import (
	"context"
	"time"

	"auth-system/database"
	"auth-system/models"
	"auth-system/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *fiber.Ctx) error {

	collection := database.DB.Collection("users")

	user := new(models.User)

	if err := c.BodyParser(user); err != nil {
		return err
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(user.Password), 14)

	user.Password = string(hashedPassword)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection.InsertOne(ctx, user)

	return c.JSON(fiber.Map{
		"message": "User registered successfully",
	})
}
func Login(c *fiber.Ctx) error {

	collection := database.DB.Collection("users")

	type LoginInput struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	input := new(LoginInput)

	c.BodyParser(input)

	var user models.User

	collection.FindOne(context.Background(), bson.M{
		"email": input.Email,
	}).Decode(&user)

	err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(input.Password),
	)

	if err != nil {
		return c.Status(401).JSON(fiber.Map{
			"error": "Invalid credentials",
		})
	}

	token, _ := utils.GenerateToken(user.ID.Hex())

	return c.JSON(fiber.Map{
		"token": token,
		"user":  user,
	})
}
func Profile(c *fiber.Ctx) error {

	return c.JSON(fiber.Map{
		"message": "This is protected route",
	})
}
