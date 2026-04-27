package usecase

import (
	"book-service/internal/entities"
	"context"
	"errors"

	"github.com/google/uuid"
)

func (u *uc) GetByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]entities.Library, error) {
	_, err := u.userRepo.GetByID(ctx, ownerID)
	if err != nil {
		return nil, errors.New("owner not found")
	}

	libraries, err := u.repo.GetByOwnerID(ctx, ownerID)

	if err != nil {
		return nil, err
	}
	return libraries, nil
}
