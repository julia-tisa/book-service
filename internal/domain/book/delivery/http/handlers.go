package http

import (
	"book-service/internal/domain/book"
	"book-service/internal/entities"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type Handler struct {
	uc book.UseCase
}

func NewHandler(uc book.UseCase) *Handler {
	return &Handler{
		uc: uc,
	}
}

func (h *Handler) Create() fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req entities.CreateBookRequest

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

func (h *Handler) GetAll() fiber.Handler {
	return func(c *fiber.Ctx) error {
		books, err := h.uc.GetAll(c.Context())
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(entities.Response{
				Code:   entities.CodeInternal,
				Msg:    err.Error(),
				Result: nil,
			})
		}

		return c.JSON(entities.Response{
			Code:   entities.CodeOK,
			Msg:    "OK",
			Result: books,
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

		bookEl, err := h.uc.GetByID(c.Context(), id)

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
			Result: bookEl,
		})

	}
}

func (h *Handler) Update() fiber.Handler {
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

		var req entities.UpdateBookRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(entities.Response{
				Code:   entities.CodeBadRequest,
				Msg:    err.Error(),
				Result: nil,
			})
		}

		bookEl, err := h.uc.Update(c.Context(), id, req)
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
			Result: bookEl,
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
