package controllers

import (
	"github.com/gofiber/fiber/v2"
	"todo-backend/config"
	"todo-backend/models"
)

// Create a new todo
func CreateTodo(c *fiber.Ctx) error {
	todo := new(models.Todo)

	if err := c.BodyParser(todo); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if todo.Title == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Title is required"})
	}

	config.DB.Create(&todo)
	return c.JSON(todo)
}

// Get all todos
func GetTodos(c *fiber.Ctx) error {
	var todos []models.Todo
	config.DB.Find(&todos)
	return c.JSON(todos)
}

// Get one todo by ID
func GetTodoByID(c *fiber.Ctx) error {
	id := c.Params("id") // read id from URL, e.g. /todos/1
	var todo models.Todo

	// find todo in DB
	result := config.DB.First(&todo, id)
	if result.Error != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Todo not found"})
	}

	return c.JSON(todo)
}
