package adminexecutor

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound = errors.New("usuario administrativo inexistente")
	ErrConflict = errors.New("conflicto administrativo")
)

// Solo se aceptan códigos SQLSTATE explícitamente conocidos.
// No se exponen mensajes ni detalles de PostgreSQL.
func classifyAtomicAdminDBError(err error) error {
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return ErrUnavailable
	}

	switch pgErr.Code {
	case "P0720", "P0730":
		return ErrInvalidRequest

	case "P0721", "P0731":
		return ErrForbidden

	case "P0722", "P0732":
		return ErrNotFound

	case "P0723", "P0724", "P0725",
		"P0733", "P0735", "40001", "40P01":
		return ErrConflict

	default:
		return ErrUnavailable
	}
}

// Las implementaciones simuladas o externas nunca pueden
// introducir mensajes de error arbitrarios en el contrato.
func sanitizeAtomicError(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, ErrInvalidRequest):
		return ErrInvalidRequest
	case errors.Is(err, ErrUnauthenticated):
		return ErrUnauthenticated
	case errors.Is(err, ErrForbidden):
		return ErrForbidden
	case errors.Is(err, ErrNotFound):
		return ErrNotFound
	case errors.Is(err, ErrConflict):
		return ErrConflict
	default:
		return ErrUnavailable
	}
}
