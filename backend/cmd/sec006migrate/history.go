package main

import (
	"errors"
	"fmt"
	"strings"
)

// appliedRecord representa una fila del historial PostgreSQL.
// Esta estructura no implica que la tabla exista todavia.
type appliedRecord struct {
	Number   int
	Filename string
	SHA256   string
}

// pendingMigrations valida un historial consecutivo.
// No comprueba la linea base 0001-0015: eso requiere
// evidencia independiente antes de permitir apply.
func pendingMigrations(
	plan []migration,
	history []appliedRecord,
) ([]migration, error) {
	if len(plan) != lastMigration-firstMigration+1 {
		return nil, errors.New("plan incompleto")
	}

	for i, m := range plan {
		if m.Number != firstMigration+i {
			return nil, fmt.Errorf(
				"orden incorrecto del plan: %04d",
				m.Number,
			)
		}
	}

	if len(history) > len(plan) {
		return nil, errors.New(
			"historial contiene versiones desconocidas",
		)
	}

	for i, record := range history {
		expected := plan[i]

		if record.Number != expected.Number {
			return nil, fmt.Errorf(
				"salto o desorden del historial en %04d",
				record.Number,
			)
		}

		if record.Filename != expected.Filename {
			return nil, fmt.Errorf(
				"nombre diferente en %04d",
				record.Number,
			)
		}

		if record.SHA256 != expected.SHA256 {
			return nil, fmt.Errorf(
				"checksum diferente en %04d",
				record.Number,
			)
		}
	}

	return append(
		[]migration(nil),
		plan[len(history):]...,
	), nil
}

// sqlForManagedTransaction elimina exclusivamente los
// delimitadores transaccionales exteriores ya validados.
//
// El resultado podra ejecutarse en una transaccion iniciada
// por Go, junto con INSERT en el historial de migraciones.
//
// NO ejecuta SQL ni establece conexiones.
func sqlForManagedTransaction(
	data []byte,
) (string, error) {
	if err := validateSQL(data); err != nil {
		return "", err
	}

	lines := strings.Split(string(data), "\n")

	first := -1
	last := -1

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		if trimmed == "" ||
			strings.HasPrefix(trimmed, "--") {
			continue
		}

		if first == -1 {
			first = i
		}
		last = i
	}

	if first < 0 || last <= first {
		return "", errors.New("SQL sin cuerpo")
	}

	if !strings.EqualFold(
		strings.TrimSpace(lines[first]), "BEGIN;",
	) {
		return "", errors.New("BEGIN exterior ausente")
	}

	if !strings.EqualFold(
		strings.TrimSpace(lines[last]), "COMMIT;",
	) {
		return "", errors.New("COMMIT exterior ausente")
	}

	body := strings.Join(
		lines[first+1:last], "\n",
	)

	if strings.TrimSpace(body) == "" {
		return "", errors.New("SQL vacio")
	}

	return body + "\n", nil
}
