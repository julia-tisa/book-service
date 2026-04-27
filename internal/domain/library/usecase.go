package library

import (
	"book-service/internal/entities"
	"context"

	"github.com/google/uuid"
)

type UseCase interface {
	Create(ctx context.Context, req entities.CreateLibraryRequest) (*entities.Library, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Library, error)
	GetByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]entities.Library, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
