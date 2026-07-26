package users_service

import (
	"context"

	"github.com/pchek28/TODO_APP-GOALNG-/internal/core/domain"
)

type UsersService struct {
	UsersRepository UsersRepository
}

type UsersRepository interface {
	CreateUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error)

	GetUsers(
		ctx context.Context,
		limit *int,
		offset *int,
	) ([]domain.User, error)

	GetUser(
		ctx context.Context,
		ID int,
	) (domain.User, error)

	DeleteUser(
		ctx context.Context,
		Id int,
	) error
}

func NewUsersService(
	usersRepository UsersRepository,
) *UsersService {
	return &UsersService{
		UsersRepository: usersRepository,
	}
}
