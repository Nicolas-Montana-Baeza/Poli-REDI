package adminexecutor

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestSEC006AtomicDBErrorContract(t *testing.T) {
	cases := []struct {
		code     string
		expected error
		status   int
	}{
		{"P0720", ErrInvalidRequest, 400},
		{"P0730", ErrInvalidRequest, 400},
		{"P0721", ErrForbidden, 403},
		{"P0731", ErrForbidden, 403},
		{"P0722", ErrNotFound, 404},
		{"P0732", ErrNotFound, 404},
		{"P0723", ErrConflict, 409},
		{"P0724", ErrConflict, 409},
		{"P0725", ErrConflict, 409},
		{"P0733", ErrConflict, 409},
		{"P0735", ErrConflict, 409},
		{"40001", ErrConflict, 409},
		{"40P01", ErrConflict, 409},
		{"P0726", ErrUnavailable, 503},
		{"P0736", ErrUnavailable, 503},
		{"P0734", ErrUnavailable, 503},
		{"42501", ErrUnavailable, 503},
		{"XX999", ErrUnavailable, 503},
	}

	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			original := fmt.Errorf(
				"wrapped: %w",
				&pgconn.PgError{
					Code:    tc.code,
					Message: "PRIVATE_DATABASE_DETAIL",
				},
			)

			got := classifyAtomicAdminDBError(original)

			if !errors.Is(got, tc.expected) {
				t.Fatalf(
					"SQLSTATE %s: resultado %v",
					tc.code, got,
				)
			}

			if privateHTTPStatus(got) != tc.status {
				t.Fatalf(
					"SQLSTATE %s: HTTP incorrecto",
					tc.code,
				)
			}

			if got != nil &&
				got.Error() == original.Error() {
				t.Fatal("detalle privado expuesto")
			}
		})
	}
}

func TestSEC006AtomicUnknownErrorsRemainUnavailable(t *testing.T) {
	original := errors.New("PRIVATE_CONNECTION_PASSWORD")

	got := classifyAtomicAdminDBError(original)

	if !errors.Is(got, ErrUnavailable) ||
		errors.Is(got, original) {
		t.Fatalf("error interno expuesto: %v", got)
	}

	if privateHTTPStatus(got) !=
		http.StatusServiceUnavailable {
		t.Fatal("error desconocido no produjo 503")
	}

	if !errors.Is(
		sanitizeAtomicError(original),
		ErrUnavailable,
	) {
		t.Fatal("error arbitrario no saneado")
	}
}
