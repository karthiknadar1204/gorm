package routes

import (
	"todo-backend/controllers"

	"github.com/gofiber/fiber/v2"
)

func SetupTodoRoutes(app *fiber.App) {
	// /todos → list all todos
	app.Get("/todos", controllers.GetTodos)

	// /todos/:id → get single todo
	app.Get("/todos/:id", controllers.GetTodoByID)

	// /todos (POST) → create new todo
	app.Post("/todos", controllers.CreateTodo)
}
