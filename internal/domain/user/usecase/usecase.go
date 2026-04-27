package usecase

import "book-service/internal/domain/user"

type uc struct {
	repo user.Repository
}

func NewUserUseCase(repo user.Repository) user.UseCase {
	return &uc{
		repo: repo,
	}
}
