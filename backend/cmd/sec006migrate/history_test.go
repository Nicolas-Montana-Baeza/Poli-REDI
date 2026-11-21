package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPendingMigrations(t *testing.T) {
	plan, err := loadPlan(repositoryRoot())
	if err != nil {
		t.Fatal(err)
	}

	asRecord := func(m migration) appliedRecord {
		return appliedRecord{
			Number:   m.Number,
			Filename: m.Filename,
			SHA256:   m.SHA256,
		}
	}

	t.Run("ninguna_aplicada", func(t *testing.T) {
		pending, err := pendingMigrations(plan, nil)

		if err != nil || len(pending) != 10 {
			t.Fatalf(
				"pendientes=%d error=%v",
				len(pending), err,
			)
		}
	})

	t.Run("historial_parcial", func(t *testing.T) {
		history := []appliedRecord{
			asRecord(plan[0]),
			asRecord(plan[1]),
			asRecord(plan[2]),
		}

		pending, err := pendingMigrations(
			plan, history,
		)

		if err != nil ||
			len(pending) != 7 ||
			pending[0].Number != 19 {
			t.Fatalf(
				"historial parcial incorrecto: %v",
				err,
			)
		}
	})

	t.Run("completo", func(t *testing.T) {
		var history []appliedRecord

		for _, item := range plan {
			history = append(
				history, asRecord(item),
			)
		}

		pending, err := pendingMigrations(
			plan, history,
		)

		if err != nil || len(pending) != 0 {
			t.Fatalf(
				"historial completo: %v", err,
			)
		}
	})

	t.Run("version_saltada", func(t *testing.T) {
		history := []appliedRecord{
			asRecord(plan[0]),
			asRecord(plan[2]),
		}

		if _, err := pendingMigrations(
			plan, history,
		); err == nil {
			t.Fatal("acepto una version saltada")
		}
	})

	t.Run("nombre_modificado", func(t *testing.T) {
		record := asRecord(plan[0])
		record.Filename = "incorrecto.sql"

		if _, err := pendingMigrations(
			plan,
			[]appliedRecord{record},
		); err == nil {
			t.Fatal("acepto nombre incorrecto")
		}
	})

	t.Run("checksum_modificado", func(t *testing.T) {
		record := asRecord(plan[0])
		record.SHA256 = strings.Repeat("0", 64)

		if _, err := pendingMigrations(
			plan,
			[]appliedRecord{record},
		); err == nil {
			t.Fatal("acepto checksum incorrecto")
		}
	})

	t.Run("historial_duplicado", func(t *testing.T) {
		record := asRecord(plan[0])

		if _, err := pendingMigrations(
			plan,
			[]appliedRecord{record, record},
		); err == nil {
			t.Fatal("acepto historial duplicado")
		}
	})

	t.Run("version_desconocida", func(t *testing.T) {
		var history []appliedRecord

		for _, item := range plan {
			history = append(
				history, asRecord(item),
			)
		}

		history = append(
			history,
			appliedRecord{
				Number:   26,
				Filename: "desconocida.sql",
				SHA256:   strings.Repeat("0", 64),
			},
		)

		if _, err := pendingMigrations(
			plan, history,
		); err == nil {
			t.Fatal("acepto version desconocida")
		}
	})
}

func TestManagedTransactionSQL(t *testing.T) {
	cases := []struct {
		name string
		sql  string
		ok   bool
	}{
		{
			name: "valido",
			sql:  "BEGIN;\nSELECT 1;\nCOMMIT;\n",
			ok:   true,
		},
		{
			name: "comentarios_exteriores",
			sql: "-- inicio\nBEGIN;\n" +
				"SELECT 1;\nCOMMIT;\n-- fin\n",
			ok: true,
		},
		{
			name: "sin_commit",
			sql:  "BEGIN;\nSELECT 1;\n",
		},
		{
			name: "begin_duplicado",
			sql:  "BEGIN;\nBEGIN;\nCOMMIT;\n",
		},
		{
			name: "metacomando",
			sql:  "BEGIN;\n\\gset\nCOMMIT;\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body, err := sqlForManagedTransaction(
				[]byte(tc.sql),
			)

			if (err == nil) != tc.ok {
				t.Fatalf(
					"resultado incorrecto: %v", err,
				)
			}

			if tc.ok {
				if strings.Contains(
					body, "\nCOMMIT;",
				) || strings.HasPrefix(
					strings.TrimSpace(body), "BEGIN;",
				) {
					t.Fatal(
						"delimitadores exteriores presentes",
					)
				}

				if !strings.Contains(
					body, "SELECT 1;",
				) {
					t.Fatal("cuerpo SQL perdido")
				}
			}
		})
	}
}

func TestAllSEC006SQLBodies(t *testing.T) {
	plan, err := loadPlan(repositoryRoot())
	if err != nil {
		t.Fatal(err)
	}

	for _, m := range plan {
		t.Run(m.Filename, func(t *testing.T) {
			path := filepath.Join(
				repositoryRoot(),
				"database", "postgres",
				"migrations", m.Filename,
			)

			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			body, err := sqlForManagedTransaction(data)
			if err != nil {
				t.Fatal(err)
			}

			if strings.TrimSpace(body) == "" {
				t.Fatal("cuerpo SQL vacio")
			}
		})
	}
}
