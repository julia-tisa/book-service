package usecase

import (
	"book-service/internal/entities"
	"context"
)

func (u *uc) GetAll(ctx context.Context) ([]entities.Book, error) {
	books, err := u.repo.GetAll(ctx)

	if err != nil {
		return nil, err
	}
	return books, nil
}
