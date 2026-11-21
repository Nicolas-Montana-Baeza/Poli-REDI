package repositories

import (
	"errors"
	"testing"
)

func TestSEC006ApprovalReferenceValidation(t *testing.T) {
	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{"valida", "SEC006-APPROVAL-001", true},
		{"corta", "ABC", false},
		{"vacia", "", false},
		{"espacios", "SEC006 REFERENCIA", false},
		{"salto_linea", "SEC006-001\nOTRA", false},
		{"unicode", "APROBACIÓN-001", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := sec006ValidApprovalReference(tc.value)
			if got != tc.valid {
				t.Fatalf(
					"validacion inesperada: %q", tc.value,
				)
			}
		})
	}
}

func TestSEC006HistoricalLinkRejectsInvalidRequest(
	t *testing.T,
) {
	tests := []struct {
		name   string
		actor  int
		target int
		ref    string
	}{
		{
			"sin_ejecutor",
			0, 2, "SEC006-APPROVAL-001",
		},
		{
			"sin_destino",
			1, 0, "SEC006-APPROVAL-001",
		},
		{
			"mismo_usuario",
			1, 1, "SEC006-APPROVAL-001",
		},
		{
			"sin_aprobacion",
			1, 2, "",
		},
		{
			"referencia_invalida",
			1, 2, "INVALID REF",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			user, err := LinkHistoricalEntraIdentity(
				tc.actor,
				tc.target,
				tc.ref,
			)

			if user != nil ||
				!errors.Is(
					err,
					ErrSEC006LinkInvalidRequest,
				) {
				t.Fatalf(
					"rechazo inesperado: user=%v err=%v",
					user, err,
				)
			}
		})
	}
}
