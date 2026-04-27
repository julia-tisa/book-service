package usecase

import (
	"book-service/internal/entities"
	"context"

	"github.com/google/uuid"
)

func (u *uc) GetByID(ctx context.Context, id uuid.UUID) (*entities.Library, error) {
	library, err := u.repo.GetByID(ctx, id)

	if err != nil {
		return nil, err
	}
	return library, nil
}
