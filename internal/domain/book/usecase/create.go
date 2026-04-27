package usecase

import (
	"book-service/internal/entities"
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (u *uc) Create(ctx context.Context, req entities.CreateBookRequest) (*entities.Book, error) {
	if req.Title == nil || strings.TrimSpace(*req.Title) == "" {
		return nil, errors.New("title is required")
	}

	if req.Author == nil || strings.TrimSpace(*req.Author) == "" {
		return nil, errors.New("author is required")
	}

	if req.Year == nil {
		return nil, errors.New("year is required")
	}

	if *req.Year <= 0 {
		return nil, errors.New("year must be greater than 0")
	}

	now := time.Now()
	id := uuid.New()

	book := &entities.Book{
		ID:        &id,
		Title:     req.Title,
		Author:    req.Author,
		Year:      req.Year,
		CreatedAt: &now,
		UpdatedAt: &now,
	}

	if err := u.repo.Create(ctx, book); err != nil {
		return nil, err
	}

	return book, nil
}
