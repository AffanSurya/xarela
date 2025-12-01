package router

import (
	"database/sql"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, db *sql.DB) {
	// Group API v1
	v1 := app.Group("/api/v1")

	v1.Get("/db-check", func (c *fiber.Ctx) error {
		err := db.Ping()

		if err != nil {
			return c.JSON(fiber.Map{
				"status": "error",
				"message": "Database connection failed",
				"error": err.Error(),
			})
		}

		return c.JSON(fiber.Map{
			"status": "success",
			"message": "Database connected successfully",
		})
	})
}