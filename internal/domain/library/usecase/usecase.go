package usecase

import (
	"book-service/internal/domain/library"
	"book-service/internal/domain/user"
)

type uc struct {
	repo     library.Repository
	userRepo user.Repository
}

func NewLibraryUseCase(repo library.Repository, userRepo user.Repository) library.UseCase {
	return &uc{
		repo:     repo,
		userRepo: userRepo,
	}
}
