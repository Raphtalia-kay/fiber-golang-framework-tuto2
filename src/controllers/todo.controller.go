package controllers

import (
	"fiber_frame_work_tuto2/src/db"
	"fiber_frame_work_tuto2/src/models"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func CreateTodo(c fiber.Ctx) error {
	userId := c.Locals("userId").(string)

	type body struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Status      string `json:"status"`
	}

	var data body

	if err := c.Bind().Body(&data); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cannot parse JSON",
		})
	}

	if data.Status != string(models.StatusCompleted) &&
		data.Status != string(models.StatusIncomplete) {
		data.Status = string(models.StatusIncomplete)
	}

	todo := bson.M{
		"_id":         bson.NewObjectID(),
		"title":       data.Title,
		"description": data.Description,
		"status":      data.Status,
		"userId":      userId,
	}

	_, err := db.DB.Collection("todos").InsertOne(c.Context(), todo)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Cannot create todo",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Todo created successfully",
		"todo":    todo,
	})
}

func GetTodos(c fiber.Ctx) error {
	userId := c.Locals("userId").(string)

	cursor, err := db.DB.Collection("todos").Find(c.Context(), bson.M{
		"userId": userId,
	})

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Cannot fetch todos",
		})
	}

	var todos []bson.M

	if err := cursor.All(c.Context(), &todos); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Cannot parse todos",
		})
	}

	return c.Status(fiber.StatusOK).JSON(
		fiber.Map{
			"todos": todos,
		},
	)
}