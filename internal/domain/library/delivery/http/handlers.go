package http

import (
	"book-service/internal/domain/library"
	"book-service/internal/entities"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type Handler struct {
	uc library.UseCase
}

func NewHandler(uc library.UseCase) *Handler {
	return &Handler{
		uc: uc,
	}
}

func (h *Handler) Create() fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req entities.CreateLibraryRequest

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

		libraryEl, err := h.uc.GetByID(c.Context(), id)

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
			Result: libraryEl,
		})

	}
}

func (h *Handler) GetByOwnerID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		idParam := c.Params("id")

		id, err := uuid.Parse(idParam)

		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(entities.Response{
				Code:   entities.CodeBadRequest,
				Msg:    "invalid owner_id",
				Result: nil,
			})
		}

		libraryEl, err := h.uc.GetByOwnerID(c.Context(), id)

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
			Result: libraryEl,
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
