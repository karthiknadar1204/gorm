package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"todo-backend/config"
	"todo-backend/models"
	"todo-backend/routes"
)

func main() {
	// Connect DB
	config.ConnectDatabase()

	// Auto migrate models
	config.DB.AutoMigrate(&models.Todo{})

	app := fiber.New()

	// Enable CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:3000",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	// Register routes
	routes.SetupTodoRoutes(app)

	// Run server
	port := os.Getenv("PORT")
	if port == "" {
		port = "4000"
	}
	log.Fatal(app.Listen(":" + port))
}
