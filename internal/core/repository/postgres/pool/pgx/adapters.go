package core_pgx_pool

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	core_postgres_pool "github.com/pchek28/TODO_APP_GOLANG/internal/core/repository/postgres/pool"
)

type pgxRows struct {
	pgx.Rows
}

type pgxRow struct {
	pgx.Row
}

func (r pgxRow) Scan(dest ...any) error {
	err := r.Row.Scan(dest...)
	if err != nil {
		return mapErrors(err)
	}

	return nil
}

type pgxCommandTag struct {
	pgconn.CommandTag
}

func mapErrors(err error) error {
	const (
		pgxViolatesForeignKeyErrorCode = "23503"
		pgxUniqueViolationKeyErrorCode = "23505"
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return core_postgres_pool.ErrNoRows
		}

		// var pgErr *pgconn.PgError
		// if errors.As(err, &pgErr) {
		// 	if pgErr.Code == pgxViolatesForeignKeyErrorCode {
		// 		return fmt.Errorf(
		// 			"%v: %w",
		// 			err,
		// 			core_postgres_pool.ErrViolatesForeignKey,
		// 		)
		// 	}
		// }
		pgErr, ok := errors.AsType[*pgconn.PgError](err)
		if ok {
			switch pgErr.Code {
			case pgxViolatesForeignKeyErrorCode:
				return fmt.Errorf("%v: %w", err, core_postgres_pool.ErrViolatesForeignKey)

			case pgxUniqueViolationKeyErrorCode:
				return fmt.Errorf("%v: %w", err, core_postgres_pool.ErrUniqueViolation)
			}
		}

		return err
	}

	return fmt.Errorf(
		"%v: %w",
		err,
		core_postgres_pool.ErrUnknown,
	)
}
