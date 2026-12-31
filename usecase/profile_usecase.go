package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/hanull09/go-backend-clean-architecture-fiber/domain"
)

type profileUseCase struct {
	userRepository domain.UserRepository
	contextTimeout time.Duration
}

func NewProfileUseCase(userRepository domain.UserRepository, timeout time.Duration) domain.ProfileUseCase {
	return &profileUseCase{
		userRepository: userRepository,
		contextTimeout: timeout,
	}
}

func (pu *profileUseCase) GetProfileByID(c context.Context, userID *domain.ID) (*domain.Profile, error) {
	ctx, cancel := context.WithTimeout(c, pu.contextTimeout)
	defer cancel()

	user, err := pu.userRepository.FindByID(ctx, userID)
	if err != nil {
		if _, ok := errors.AsType[domain.Error](err); ok {
			return nil, err
		}
		return nil, domain.NewInternalServerError(err)
	}

	return &domain.Profile{Name: user.Name, Email: user.Email}, nil
}
