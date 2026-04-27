package server

import "github.com/gofiber/fiber/v2"

func (s *Server) MapRoutes() {
	api := s.fiber.Group("/api")
	v1 := api.Group("/v1")

	v1.Get("/health", s.healthCheck())

	booksGroup := v1.Group("/books")

	booksGroup.Post("/create", s.bookHandler.Create())
	booksGroup.Get("/get-all", s.bookHandler.GetAll())
	booksGroup.Get("/get/:id", s.bookHandler.GetByID())
	booksGroup.Put("/update/:id", s.bookHandler.Update())
	booksGroup.Delete("/delete/:id", s.bookHandler.Delete())

	usersGroup := v1.Group("/users")

	usersGroup.Post("/create", s.userHandler.Create())
	usersGroup.Get("/get/:id", s.userHandler.GetByID())
	usersGroup.Delete("/delete/:id", s.userHandler.Delete())

	librariesGroup := v1.Group("/libraries")

	librariesGroup.Post("/create", s.libraryHandler.Create())
	librariesGroup.Get("/get/:id", s.libraryHandler.GetByID())
	librariesGroup.Get("get/owner/:id", s.libraryHandler.GetByOwnerID())
	librariesGroup.Delete("/delete/:id", s.libraryHandler.Delete())

}

func (s *Server) healthCheck() fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "book-service",
			"version": "0.0.1",
			"time":    c.Context().Time().Format("2006-01-02T15:04:05Z07:00"),
		})
	}
}
