package handler

import (
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgtype"
	"go.uber.org/zap"

	"user-api/db/sqlc"
	"user-api/internal/models"
	"user-api/internal/repository"
	"user-api/internal/service"
)

type UserHandler struct {
	Repo *repository.UserRepository

	Logger *zap.Logger

	Validate *validator.Validate
}

func NewUserHandler(
	repo *repository.UserRepository,
	logger *zap.Logger,

) *UserHandler {

	return &UserHandler{

		Repo: repo,

		Logger: logger,

		Validate: validator.New(),
	}

}

// POST /users

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {

	var body models.User

	if err := c.BodyParser(&body); err != nil {

		return c.Status(400).JSON(
			fiber.Map{
				"error": "invalid body",
			},
		)

	}

	if err := h.Validate.Struct(body); err != nil {

		return c.Status(400).JSON(
			fiber.Map{
				"error": "validation failed",
			},
		)

	}

	params := sqlc.CreateUserParams{

		Name: body.Name,

		Dob: pgtype.Date{

			Time: body.DOB,

			Valid: true,
		},
	}

	user, err := h.Repo.CreateUser(
		c.Context(),
		params,
	)

	if err != nil {

		h.Logger.Error(
			"user create failed",
			zap.Error(err),
		)

		return c.Status(500).JSON(
			fiber.Map{
				"error": "database error",
			},
		)

	}

	return c.Status(201).JSON(user)

}

// GET /users/:id

func (h *UserHandler) GetUser(c *fiber.Ctx) error {

	id, err := strconv.Atoi(
		c.Params("id"),
	)

	if err != nil {

		return c.Status(400).JSON(
			fiber.Map{
				"error": "invalid id",
			},
		)

	}

	user, err := h.Repo.GetUser(
		c.Context(),
		int32(id),
	)

	if err != nil {

		return c.Status(404).JSON(
			fiber.Map{
				"error": "user not found",
			},
		)

	}

	result := service.ConvertUser(
		user.ID,
		user.Name,
		user.Dob.Time,
	)

	return c.JSON(result)

}

// GET /users

func (h *UserHandler) GetUsers(c *fiber.Ctx) error {

	users, err := h.Repo.GetUsers(
		c.Context(),
	)

	if err != nil {

		return c.Status(500).JSON(
			fiber.Map{
				"error": "database error",
			},
		)

	}

	response := []models.User{}

	for _, user := range users {

		response = append(
			response,
			service.ConvertUser(
				user.ID,
				user.Name,
				user.Dob.Time,
			),
		)

	}

	return c.JSON(response)

}

// PUT /users/:id

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {

	id, err := strconv.Atoi(
		c.Params("id"),
	)

	if err != nil {

		return c.Status(400).JSON(
			fiber.Map{
				"error": "invalid id",
			},
		)

	}

	var body models.User

	if err := c.BodyParser(&body); err != nil {

		return c.Status(400).JSON(
			fiber.Map{
				"error": "invalid body",
			},
		)

	}

	if err := h.Validate.Struct(body); err != nil {

		return c.Status(400).JSON(
			fiber.Map{
				"error": "validation failed",
			},
		)

	}

	params := sqlc.UpdateUserParams{

		Name: body.Name,

		Dob: pgtype.Date{

			Time: body.DOB,

			Valid: true,
		},

		ID: int32(id),
	}

	user, err := h.Repo.UpdateUser(
		c.Context(),
		params,
	)

	if err != nil {

		return c.Status(500).JSON(
			fiber.Map{
				"error": "update failed",
			},
		)

	}

	return c.JSON(user)

}

// DELETE /users/:id

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {

	id, err := strconv.Atoi(
		c.Params("id"),
	)

	if err != nil {

		return c.Status(400).JSON(
			fiber.Map{
				"error": "invalid id",
			},
		)

	}

	err = h.Repo.DeleteUser(
		c.Context(),
		int32(id),
	)

	if err != nil {

		return c.Status(500).JSON(
			fiber.Map{
				"error": "delete failed",
			},
		)

	}

	return c.SendStatus(204)

}
