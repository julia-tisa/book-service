package usecase

import (
	"book-service/internal/entities"
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (u *uc) Create(ctx context.Context, req entities.CreateUserRequest) (*entities.User, error) {
	email := strings.TrimSpace(strings.ToLower(req.Email))
	name := strings.TrimSpace(req.Name)

	if email == "" {
		return nil, errors.New("email is required")
	}

	_, err := mail.ParseAddress(email)
	if err != nil {
		return nil, errors.New("invalid email")
	}

	parts := strings.Split(email, "@")
	if len(parts) != 2 || !strings.Contains(parts[1], ".") {
		return nil, errors.New("invalid email")
	}

	if name == "" {
		return nil, errors.New("name is required")
	}

	id := uuid.New()
	now := time.Now()

	user := &entities.User{
		ID:        id,
		Email:     email,
		Name:      name,
		CreatedAt: now,
	}

	if err := u.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}
