package http

import (
	"book-service/internal/domain/user"
	"book-service/internal/entities"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type Handler struct {
	uc user.UseCase
}

func NewHandler(uc user.UseCase) *Handler {
	return &Handler{
		uc: uc,
	}
}

func (h *Handler) Create() fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req entities.CreateUserRequest

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(entities.Response{
				Code:   entities.CodeBadRequest,
				Msg:    err.Error(),
				Result: nil,
			})
		}

		res, err := h.uc.Create(c.Context(), req)

		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(entities.Response{
				Code:   entities.CodeBadRequest,
				Msg:    err.Error(),
				Result: nil,
			})
		}

		return c.JSON(entities.Response{
			Code:   entities.CodeOK,
			Msg:    "OK",
			Result: res,
		})
	}
}

func (h *Handler) GetByID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		idParam := c.Params("id")

		id, err := uuid.Parse(idParam)

		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(entities.Response{
				Code:   entities.CodeBadRequest,
				Msg:    "invalid id",
				Result: nil,
			})
		}

		userEl, err := h.uc.GetByID(c.Context(), id)

		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(entities.Response{
				Code:   entities.CodeNotFound,
				Msg:    err.Error(),
				Result: nil,
			})
		}

		return c.JSON(entities.Response{
			Code:   entities.CodeOK,
			Msg:    "OK",
			Result: userEl,
		})

	}
}

func (h *Handler) Delete() fiber.Handler {
	return func(c *fiber.Ctx) error {
		idParam := c.Params("id")

		id, err := uuid.Parse(idParam)

		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(entities.Response{
				Code:   entities.CodeBadRequest,
				Msg:    "invalid id",
				Result: nil,
			})
		}

		err = h.uc.Delete(c.Context(), id)

		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(entities.Response{
				Code:   entities.CodeNotFound,
				Msg:    err.Error(),
				Result: nil,
			})
		}

		return c.JSON(entities.Response{
			Code:   entities.CodeOK,
			Msg:    "OK",
			Result: nil,
		})

	}
}
