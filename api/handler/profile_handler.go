package handler

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/hanull09/go-backend-clean-architecture-fiber/domain"
)

func FetchProfile(service domain.ProfileUseCase) fiber.Handler {
	return func(c fiber.Ctx) error {
		ctx := c.RequestCtx()
		userID := c.Locals("id").(*domain.ID)

		profile, err := service.GetProfileByID(ctx, userID)
		if err != nil {
			return respondError(c, err)
		}

		return c.Status(http.StatusOK).JSON(profile)
	}
}
