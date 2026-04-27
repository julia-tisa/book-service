package app

import (
	"book-service/config"
	"book-service/internal/domain"
	"book-service/internal/infrastructure"
	"book-service/internal/repositories"

	"go.uber.org/fx"
)

func CreateApp() fx.Option {
	return fx.Options(
		fx.Provide(
			config.NewConfig,
			// context.Background, gpt ругается говорит это лишнее и у fx background по умолчанию
		),
		repositories.Module,
		infrastructure.Module,
		domain.Module,
	)
}
