package repositories

import (
	"book-service/internal/repositories/postgres"

	"go.uber.org/fx"
)

var Module = fx.Module("repositories", postgres.Module)
