package domain

import (
	"book-service/internal/domain/book"
	bookhttp "book-service/internal/domain/book/delivery/http"
	bookuc "book-service/internal/domain/book/usecase"

	"book-service/internal/domain/user"
	userhttp "book-service/internal/domain/user/delivery/http"
	useruc "book-service/internal/domain/user/usecase"

	"book-service/internal/domain/library"
	libraryhttp "book-service/internal/domain/library/delivery/http"
	libraryuc "book-service/internal/domain/library/usecase"

	"go.uber.org/fx"
)

var Module = fx.Module("domain", fx.Provide(
	//Book
	fx.Annotate(bookuc.NewBookUseCase, fx.As(new(book.UseCase))),
	bookhttp.NewHandler,

	//User
	fx.Annotate(useruc.NewUserUseCase, fx.As(new(user.UseCase))),
	userhttp.NewHandler,

	//Library
	fx.Annotate(libraryuc.NewLibraryUseCase, fx.As(new(library.UseCase))),
	libraryhttp.NewHandler,
))
