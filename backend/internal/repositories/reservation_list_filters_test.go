package repositories

import (
	"strings"
	"testing"
	"time"
)

func TestAPI002BuildReservationListQuery(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	t.Run("compatible sin filtros", func(t *testing.T) {
		query, args := buildReservationListQuery(nil, nil, "")
		if len(args) != 0 ||
			!strings.Contains(query, "ORDER BY r.start_time ASC") ||
			strings.Contains(query, " WHERE ") {
			t.Fatalf("consulta inesperada: %s, %v", query, args)
		}
	})

	t.Run("rango y estado parametrizados", func(t *testing.T) {
		query, args := buildReservationListQuery(
			&from, &to, "CONFIRMED",
		)
		for _, clause := range []string{
			"r.end_time > $1",
			"r.start_time < $2",
			"r.status = $3",
		} {
			if !strings.Contains(query, clause) {
				t.Fatalf("falta %q: %s", clause, query)
			}
		}
		if len(args) != 3 || args[0] != from ||
			args[1] != to || args[2] != "CONFIRMED" {
			t.Fatalf("argumentos inesperados: %v", args)
		}
	})

	t.Run("estado nunca interpolado", func(t *testing.T) {
		payload := "CONFIRMED' OR TRUE"
		query, args := buildReservationListQuery(
			nil, nil, payload,
		)
		if strings.Contains(query, payload) ||
			!strings.Contains(query, "r.status = $1") ||
			len(args) != 1 || args[0] != payload {
			t.Fatal("el estado debe viajar como parámetro SQL")
		}
	})
}
