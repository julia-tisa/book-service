package main

import (
	"book-service/internal/app"

	"go.uber.org/fx"
)

func main() {
	fx.New(app.CreateApp()).Run()
}
