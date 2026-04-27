package http

import (
	"book-service/internal/infrastructure/http/server"

	"go.uber.org/fx"
)


var Module = fx.Module("http", fx.Provide(server.NewHTTPServer), fx.Invoke(
	func(lc fx.Lifecycle, server *server.Server) {
		lc.Append(fx.Hook{
			OnStart: server.OnStart,
			OnStop: server.OnStop,
		})
	},
))