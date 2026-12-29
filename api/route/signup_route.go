package route

import (
	"github.com/gofiber/fiber/v3"
	"github.com/hanull09/go-backend-clean-architecture-fiber/api/handler"
	"github.com/hanull09/go-backend-clean-architecture-fiber/domain"
)

func NewSignupRouter(app fiber.Router, service domain.AuthUseCase) {
	app.Post("/", handler.Signup(service))
}
