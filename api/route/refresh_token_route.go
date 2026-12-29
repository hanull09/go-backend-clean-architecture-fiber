package route

import (
	"github.com/gofiber/fiber/v3"
	"github.com/hanull09/go-backend-clean-architecture-fiber/api/handler"
	"github.com/hanull09/go-backend-clean-architecture-fiber/domain"
)

func NewRefreshTokenRouter(app fiber.Router, service domain.AuthUseCase) {
	app.Post("/", handler.RefreshToken(service))
}
