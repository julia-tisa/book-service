package library

import (
	"book-service/internal/entities"
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	GetTxContext(ctx context.Context) (func(), func() error, context.Context, error)

	Create(ctx context.Context, library *entities.Library) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Library, error)
	GetByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]entities.Library, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
