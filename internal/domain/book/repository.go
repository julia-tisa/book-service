package book

import (
	"book-service/internal/entities"
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, book *entities.Book) error
	GetAll(ctx context.Context) ([]entities.Book, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Book, error)
	Update(ctx context.Context, book *entities.Book) error
	Delete(ctx context.Context, id uuid.UUID) error
}