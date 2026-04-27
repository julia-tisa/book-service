package usecase

import (
	"context"

	"github.com/google/uuid"
)

func (u *uc) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := u.repo.GetByID(ctx, id)

	if err != nil {
		return err
	}

	return u.repo.Delete(ctx, id)
}
