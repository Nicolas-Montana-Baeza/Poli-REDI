package main

import (
	"context"
	"testing"
)

func canonicalSEC006HistoryFixture() (
	map[string]sec006HistoryColumn,
	[]sec006HistoryConstraint,
) {
	columns := map[string]sec006HistoryColumn{
		"version": {
			DataType: "integer",
			NotNull:  true,
		},
		"filename": {
			DataType: "text",
			NotNull:  true,
		},
		"sha256": {
			DataType: "character(64)",
			NotNull:  true,
		},
		"applied_at": {
			DataType:   "timestamp with time zone",
			NotNull:    true,
			DefaultSQL: "now()",
		},
	}

	definitions := []string{
		"PRIMARY KEY (version)",
		"UNIQUE (filename)",
		"CHECK (version >= 16 AND version <= 25)",
		"CHECK (sha256 ~ '^[0-9a-f]{64}$'::text)",
	}

	var constraints []sec006HistoryConstraint

	for _, definition := range definitions {
		constraints = append(
			constraints,
			sec006HistoryConstraint{
				Definition: definition,
				Validated:  true,
			},
		)
	}

	return columns, constraints
}

func TestSEC006HistoryContract(t *testing.T) {
	columns, constraints := canonicalSEC006HistoryFixture()

	if err := validateSEC006HistoryContract(
		columns, constraints,
	); err != nil {
		t.Fatalf("contrato canonico rechazado: %v", err)
	}

	cases := []struct {
		name   string
		change func(
			map[string]sec006HistoryColumn,
			*[]sec006HistoryConstraint,
		)
	}{
		{
			name: "columna_extra",
			change: func(
				c map[string]sec006HistoryColumn,
				_ *[]sec006HistoryConstraint,
			) {
				c["extra_column"] = sec006HistoryColumn{
					DataType: "text",
				}
			},
		},
		{
			name: "default_ausente",
			change: func(
				c map[string]sec006HistoryColumn,
				_ *[]sec006HistoryConstraint,
			) {
				v := c["applied_at"]
				v.DefaultSQL = ""
				c["applied_at"] = v
			},
		},
		{
			name: "tipo_incorrecto",
			change: func(
				c map[string]sec006HistoryColumn,
				_ *[]sec006HistoryConstraint,
			) {
				v := c["sha256"]
				v.DataType = "text"
				c["sha256"] = v
			},
		},
		{
			name: "not_null_ausente",
			change: func(
				c map[string]sec006HistoryColumn,
				_ *[]sec006HistoryConstraint,
			) {
				v := c["filename"]
				v.NotNull = false
				c["filename"] = v
			},
		},
		{
			name: "check_ausente",
			change: func(
				_ map[string]sec006HistoryColumn,
				cs *[]sec006HistoryConstraint,
			) {
				*cs = (*cs)[:3]
			},
		},
		{
			name: "check_alterado",
			change: func(
				_ map[string]sec006HistoryColumn,
				cs *[]sec006HistoryConstraint,
			) {
				(*cs)[2].Definition =
					"CHECK (version >= 1)"
			},
		},
		{
			name: "restriccion_no_validada",
			change: func(
				_ map[string]sec006HistoryColumn,
				cs *[]sec006HistoryConstraint,
			) {
				(*cs)[3].Validated = false
			},
		},
		{
			name: "restriccion_diferible",
			change: func(
				_ map[string]sec006HistoryColumn,
				cs *[]sec006HistoryConstraint,
			) {
				(*cs)[1].Deferrable = true
			},
		},
	}

	for _, scenario := range cases {
		t.Run(scenario.name, func(t *testing.T) {
			c, cs := canonicalSEC006HistoryFixture()

			scenario.change(c, &cs)

			if err := validateSEC006HistoryContract(
				c, cs,
			); err == nil {
				t.Fatal("historial inseguro aceptado")
			}
		})
	}
}

func TestSEC006HistoryContractFailsClosed(t *testing.T) {
	err := verifySEC006HistoryContractTx(
		context.Background(),
		nil,
		0,
	)

	if err == nil {
		t.Fatal("transaccion inexistente aceptada")
	}
}
