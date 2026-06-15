package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/yourusername/go-users-api/internal/handler"
)

// Register wires all application routes onto the Fiber app.
func Register(app *fiber.App, h *handler.UserHandler) {
	api := app.Group("/api/v1")

	users := api.Group("/users")
	users.Post("/", h.CreateUser)
	users.Get("/", h.ListUsers)
	users.Get("/:id", h.GetUserByID)
	users.Put("/:id", h.UpdateUser)
	users.Delete("/:id", h.DeleteUser)

	// Health check
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
}
