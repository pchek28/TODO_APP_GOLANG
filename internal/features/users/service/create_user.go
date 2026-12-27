package users_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/pchek28/TODO_APP_GOLANG/internal/core/domain"
)

func (s *UsersService) CreateUser(
	ctx context.Context,
	userID uuid.UUID,
	user domain.User,
) (domain.User, error) {
	if err := user.Validate(); err != nil {
		return domain.User{}, fmt.Errorf("validate user domain: %w", err)
	}

	user, err := s.UsersRepository.CreateUser(ctx, userID, user)
	if err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}
