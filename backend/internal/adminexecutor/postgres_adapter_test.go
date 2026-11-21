package adminexecutor

import (
	"context"
	"errors"
	"testing"
)

func TestPostgresAdaptersRejectMissingPool(t *testing.T) {
	directory, err := NewPostgresDirectory(nil)
	if directory != nil || !errors.Is(err, ErrUnavailable) {
		t.Fatalf("directorio sin pool aceptado: %v", err)
	}

	operator, err := NewPostgresOperator(nil)
	if operator != nil || !errors.Is(err, ErrUnavailable) {
		t.Fatalf("operador sin pool aceptado: %v", err)
	}
}

func TestPostgresAdaptersFailClosed(t *testing.T) {
	ctx := context.Background()

	var directory *PostgresDirectory
	var operator *PostgresOperator

	_, err := directory.FindByIdentity(
		ctx,
		testTenant,
		testOID,
	)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("directorio nulo aceptado: %v", err)
	}

	_, err = operator.ChangeRole(
		ctx, 7, 9, true, "Cambio autorizado",
	)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("operador nulo aceptado: %v", err)
	}

	_, err = operator.ChangeAccess(
		ctx, 7, 9, true, "Bloqueo autorizado",
	)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("operador nulo aceptado: %v", err)
	}
}

func TestPostgresAdapterRejectsInvalidRole(t *testing.T) {
	err := activateTransactionRole(
		context.Background(),
		nil,
		"poliredi_owner",
	)

	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("rol privilegiado inesperado: %v", err)
	}
}
