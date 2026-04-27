package postgres

import (
	"book-service/internal/domain/book"
	"book-service/internal/domain/library"
	"book-service/internal/domain/user"

	"go.uber.org/fx"
)

var Module = fx.Module("pg-repo", fx.Provide(
	fx.Annotate(NewBookRepository, fx.As(new(book.Repository))),
	fx.Annotate(NewUserRepository, fx.As(new(user.Repository))),
	fx.Annotate(NewLibraryRepository, fx.As(new(library.Repository))),
))
