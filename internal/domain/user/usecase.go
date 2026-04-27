package user

import (
	"book-service/internal/entities"
	"context"

	"github.com/google/uuid"
)

type UseCase interface {
	Create(ctx context.Context, req entities.CreateUserRequest) (*entities.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
