package infrastructure

import (
	"book-service/internal/infrastructure/http"
	"book-service/internal/infrastructure/postgres"

	"go.uber.org/fx"
)

var Module = fx.Module("infrastructure", http.Module, postgres.Module)
