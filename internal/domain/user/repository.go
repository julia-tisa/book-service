package user

import (
	"book-service/internal/entities"
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, user *entities.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error)
	GetByEmail(ctx context.Context, email string) (*entities.User, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
