package usecase

import (
	"book-service/internal/entities"
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (u *uc) Create(ctx context.Context, req entities.CreateLibraryRequest) (*entities.Library, error) {
	if req.OwnerID == uuid.Nil {
		return nil, errors.New("owner_id is required")
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("name is required")
	}

	id := uuid.New()
	now := time.Now()

	library := &entities.Library{
		ID:          id,
		OwnerID:     req.OwnerID,
		Name:        name,
		Description: req.Description,
		IsPrivate:   req.IsPrivate,
		CreatedAt:   now,
	}

	rollback, commit, txCtx, err := u.repo.GetTxContext(ctx)
	if err != nil {
		return nil, err
	}
	defer rollback()

	_, err = u.userRepo.GetByID(txCtx, req.OwnerID)
	if err != nil {
		return nil, errors.New("owner not found")
	}

	if err := u.repo.Create(txCtx, library); err != nil {
		return nil, err
	}

	if err := commit(); err != nil {
		return nil, err
	}

	return library, nil
}
