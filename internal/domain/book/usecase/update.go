package usecase

import (
	"book-service/internal/entities"
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (u *uc) Update(ctx context.Context, id uuid.UUID, req entities.UpdateBookRequest) (*entities.Book, error) {
	if req.Title == nil && req.Author == nil && req.Year == nil {
		return nil, errors.New("at least one field must be provided")
	}

	book, err := u.repo.GetByID(ctx, id)

	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		if strings.TrimSpace(*req.Title) == "" {
			return nil, errors.New("title must not be empty")
		}
		book.Title = req.Title
	}

	if req.Author != nil {
		if strings.TrimSpace(*req.Author) == "" {
			return nil, errors.New("author must not be empty")
		}
		book.Author = req.Author
	}

	if req.Year != nil {
		if *req.Year <= 0 {
			return nil, errors.New("year must be greater than 0")
		}
		book.Year = req.Year
	}

	now := time.Now()
	book.UpdatedAt = &now

	if err := u.repo.Update(ctx, book); err != nil {
		return nil, err
	}

	return book, nil

	// первый вариант где все поля обзательные мне не понравился, но мб так правильно
	// if req.Title == nil || strings.TrimSpace(*req.Title) == "" {
	// 	return nil, errors.New("title is required")
	// }

	// if req.Author == nil || strings.TrimSpace(*req.Author) == "" {
	// 	return nil, errors.New("author is required")
	// }

	// if req.Year == nil {
	// 	return nil, errors.New("year is required")
	// }

	// if *req.Year <= 0 {
	// 	return nil, errors.New("year must be greater than 0")
	// }

	// book.Title = req.Title
	// book.Author = req.Author
	// book.Year = req.Year

	// now := time.Now()
	// book.UpdatedAt = &now

	// if err := u.repo.Update(ctx, book); err != nil {
	// 	return nil, err
	// }

	// return book, nil
}
