package usecase

import (
	"book-service/internal/entities"
	"context"

	"github.com/google/uuid"
)

func (u *uc) GetByID(ctx context.Context, id uuid.UUID) (*entities.Book, error) {
	book, err := u.repo.GetByID(ctx, id)

	if err != nil {
		return nil, err
	}
	return book, nil
}
