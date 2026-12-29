package route

import (
	"github.com/gofiber/fiber/v3"
	"github.com/hanull09/go-backend-clean-architecture-fiber/api/handler"
	"github.com/hanull09/go-backend-clean-architecture-fiber/api/middleware"
	"github.com/hanull09/go-backend-clean-architecture-fiber/domain"
)

func NewProfileRouter(app fiber.Router, service domain.ProfileUseCase) {
	// protected
	protected := app.Group("protected")
	protected.Use(middleware.JwtMiddleware)
	protected.Get("/", handler.FetchProfile(service))
}
