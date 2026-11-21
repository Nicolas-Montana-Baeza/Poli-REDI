package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckedMigrationBody(t *testing.T) {
	plan, err := loadPlan(repositoryRoot())
	if err != nil {
		t.Fatal(err)
	}

	for _, item := range plan {
		t.Run(item.Filename, func(t *testing.T) {
			path := filepath.Join(
				repositoryRoot(),
				"database",
				"postgres",
				"migrations",
				item.Filename,
			)

			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			body, err := checkedMigrationBody(
				item, data,
			)
			if err != nil {
				t.Fatal(err)
			}

			if strings.TrimSpace(body) == "" {
				t.Fatal("cuerpo SQL vacio")
			}

			// La alteracion debe rechazarse antes
			// de establecer cualquier transaccion.
			tampered := append(
				append([]byte(nil), data...),
				[]byte("-- alteracion\n")...,
			)

			if _, err := checkedMigrationBody(
				item, tampered,
			); err == nil {
				t.Fatal("SQL alterado aceptado")
			}
		})
	}
}

func TestMigrationSessionFailsClosed(t *testing.T) {
	var session *migrationSession

	if _, err := session.readHistory(
		context.Background(),
	); err == nil {
		t.Fatal("historial sin bloqueo aceptado")
	}

	if err := session.applyNext(
		context.Background(),
		nil,
		migration{},
		nil,
	); err == nil {
		t.Fatal("aplicacion sin bloqueo aceptada")
	}

	if err := withMigrationLock(
		context.Background(),
		nil,
		func(*migrationSession) error {
			t.Fatal("callback inesperado")
			return nil
		},
	); err == nil {
		t.Fatal("conexion nil aceptada")
	}
}

func TestApplyRemainsDisabled(t *testing.T) {
	if err := run([]string{"apply"}); err == nil {
		t.Fatal("CLI apply habilitado")
	}
}
