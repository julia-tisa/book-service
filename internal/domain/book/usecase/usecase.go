package usecase

import "book-service/internal/domain/book"

type uc struct {
	repo book.Repository
}

func NewBookUseCase(repo book.Repository) book.UseCase {
	return &uc{
		repo: repo,
	}
}
