package server

import (
	bookhttp "book-service/internal/domain/book/delivery/http"
	libraryhttp "book-service/internal/domain/library/delivery/http"
	userhttp "book-service/internal/domain/user/delivery/http"
	"context"
	"log"
	"runtime/debug"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

const serviceName = "book-service"

type Server struct {
	fiber          *fiber.App
	bookHandler    *bookhttp.Handler
	userHandler    *userhttp.Handler
	libraryHandler *libraryhttp.Handler
}

func NewHTTPServer(bookHandler *bookhttp.Handler, userHandler *userhttp.Handler, libraryHandler *libraryhttp.Handler) *Server {
	return &Server{
		fiber: fiber.New(fiber.Config{
			ReadBufferSize: 32 * 1024,
			Immutable:      true,
			AppName:        serviceName,
		}),
		bookHandler:    bookHandler,
		userHandler:    userHandler,
		libraryHandler: libraryHandler,
	}
}

func (s *Server) OnStart(_ context.Context) error {
	s.fiber.Use(recover.New(recover.Config{
		EnableStackTrace: true,
		StackTraceHandler: func(c *fiber.Ctx, e interface{}) {
			log.Printf("Panic recovered: %v\n%s", e, debug.Stack())
		},
	}))
	s.fiber.Use(requestid.New())
	s.fiber.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} ${latency} - ${method} ${path}\n",
	}))
	s.fiber.Use(cors.New(cors.Config{
		AllowOriginsFunc: func(origin string) bool {
			return true
		},
		AllowMethods:     "*",
		AllowCredentials: true,
	}))

	s.MapRoutes()

	go func() {
		err := s.fiber.Listen(":8080")
		if err != nil {
			log.Fatal(err)
		}
	}()

	return nil
}

func (s *Server) OnStop(_ context.Context) error {
	return s.fiber.Shutdown()
}
