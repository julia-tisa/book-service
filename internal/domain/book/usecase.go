package book

import (
	"book-service/internal/entities"
	"context"

	"github.com/google/uuid"
)

type UseCase interface {
	Create(ctx context.Context, req entities.CreateBookRequest) (*entities.Book, error)
	GetAll(ctx context.Context) ([]entities.Book, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Book, error)
	Update(ctx context.Context, id uuid.UUID, req entities.UpdateBookRequest) (*entities.Book, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
