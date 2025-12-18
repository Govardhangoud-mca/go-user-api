package handler

import (
	"database/sql"
	"strconv"
	"time"

	"go-user-api/internal/models"
	"go-user-api/internal/repository"
	"go-user-api/internal/service"

	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	service *service.UserService
}

type UpdateUserRequest struct {
	Name string `json:"name"`
	Dob  string `json:"dob"`
}


func NewUserHandler(dbConn *sql.DB) *UserHandler {
	repo := repository.NewUserRepository(dbConn)
	svc := service.NewUserService(repo)
	return &UserHandler{service: svc}
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}

	_, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "dob must be YYYY-MM-DD"})
	}

	user, err := h.service.CreateUser(c.Context(), req.Name, req.Dob)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to create user"})
	}

	return c.Status(201).JSON(user)
}

func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid user id"})
	}

	user, age, err := h.service.GetUserByID(c.Context(), int32(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "user not found"})
	}

	return c.JSON(fiber.Map{
		"id":   user.ID,
		"name": user.Name,
		"dob":  user.Dob.Format("2006-01-02"),
		"age":  age,
	})
}
//    Return use details in json formate ?
func (h *UserHandler) GetAllUsers(c *fiber.Ctx) error {
	users, err := h.service.GetAllUsers(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to fetch users"})
	}

	return c.JSON(users)
}

// update user id 
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid user id"})
	}

	var req UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}

	_, err = time.Parse("2006-01-02", req.Dob)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "dob must be YYYY-MM-DD"})
	}

	user, err := h.service.UpdateUser(
		c.Context(),
		int32(id),
		req.Name,
		req.Dob,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to update user"})
	}

	return c.JSON(user)
}
//   Delete user id : 

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid user id"})
	}

	err = h.service.DeleteUser(c.Context(), int32(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to delete user"})
	}

	return c.SendStatus(204)
}


