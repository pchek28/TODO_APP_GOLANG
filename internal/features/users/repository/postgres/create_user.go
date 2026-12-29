package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/pchek28/TODO_APP_GOLANG/internal/core/domain"
	core_errors "github.com/pchek28/TODO_APP_GOLANG/internal/core/errors"
	core_postgres_pool "github.com/pchek28/TODO_APP_GOLANG/internal/core/repository/postgres/pool"
)

func (r *UsersRepository) CreateUser(
	ctx context.Context,
	userID uuid.UUID,
	user domain.User,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeOut())
	defer cancel()

	query := `
	INSERT INTO todoapp.users (id, full_name, phone_number)
	VALUES ($1, $2, $3)
	RETURNING id, version, full_name, phone_number;
	`

	row := r.pool.QueryRow(ctx, query, userID, user.FullName, user.PhoneNumber)

	var userModel UserModel
	err := row.Scan(
		&userModel.ID,
		&userModel.Version,
		&userModel.FullName,
		&userModel.PhoneNumber,
	)
	if errors.Is(err, core_postgres_pool.ErrUniqueViolation) {
		return domain.User{}, fmt.Errorf("profile already exists or phone is taken: %w", core_errors.ErrConflict)
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("scan error: %w", err)
	}

	userDomain := UserDomainFromModel(userModel)

	return userDomain, nil
}
