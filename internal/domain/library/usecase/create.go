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

	if err := u.repo.Create(ctx, library); err != nil {
		return nil, err
	}

	return library, nil
}
