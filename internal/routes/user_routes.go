package routes

import (
	"database/sql"

	"go-user-api/internal/handler"

	"github.com/gofiber/fiber/v2"
)

func RegisterUserRoutes(app *fiber.App, dbConn *sql.DB) {
	h := handler.NewUserHandler(dbConn)

	app.Post("/users", h.CreateUser)
	// POST Addd New Users
	app.Get("/users/:id", h.GetUserByID)
	// GET All Users
	app.Get("/users", h.GetAllUsers)
	// PUT /users/:id → Update user
	app.Put("/users/:id", h.UpdateUser)

	// DELETE /users/:id → Delete user
	app.Delete("/users/:id", h.DeleteUser)

}
