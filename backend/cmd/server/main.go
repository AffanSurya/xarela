package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/zerotwo/xarela/backend/internal/database"
	"github.com/zerotwo/xarela/backend/internal/router"
)

func main()  {
	// Load env
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	app := fiber.New()

	// Connect to DB
	db := database.ConnectPostgres()

	// Setup Routes
	router.SetupRoutes(app, db)

	// Run Server
	log.Println("Server running on port 8080")
	app.Listen(":8080")
}