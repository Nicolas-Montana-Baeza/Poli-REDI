//go:build integration

package repositories

import (
	"net/url"
	"os"
	"reflect"
	"sort"
	"testing"
	"time"

	"poli-redi-api/internal/businessclock"
	"poli-redi-api/internal/database"
)

func TestAPI002FilteredReservationsPostgresIntegration(t *testing.T) {
	if os.Getenv("POLIREDI_API002_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL efimero API-002")
	}

	// Impedir conexiones accidentales a una base institucional.
	raw := os.Getenv("DATABASE_URL")
	target, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}

	if target.Scheme != "postgres" ||
		target.Hostname() != "127.0.0.1" ||
		target.Port() == "" ||
		target.Path != "/poliredi_api002_ephemeral" ||
		target.User == nil ||
		target.User.Username() != "api002_test" {
		t.Fatal("DATABASE_URL no corresponde al entorno API-002")
	}

	if err := database.Connect(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)

	loc := businessclock.Location()

	day25 := time.Date(
		2026, 11, 25, 0, 0, 0, 0, loc,
	)
	day26 := day25.AddDate(0, 0, 1)
	day27 := day26.AddDate(0, 0, 1)

	tests := []struct {
		name   string
		from   *time.Time
		to     *time.Time
		status string
		want   []int
	}{
		{
			name: "sin filtros",
			want: []int{101, 102, 103, 104, 105, 106, 107, 108},
		},
		{
			name: "rango del 25",
			from: &day25,
			to:   &day26,
			want: []int{101, 102, 103, 104, 106, 107},
		},
		{
			name:   "rango y confirmadas",
			from:   &day25,
			to:     &day26,
			status: "CONFIRMED",
			want:   []int{101, 103},
		},
		{
			name:   "solo confirmadas",
			status: "CONFIRMED",
			want:   []int{101, 103, 105, 108},
		},
		{
			name:   "estado expirado",
			status: "EXPIRED",
			want:   []int{104},
		},
		{
			name: "rango del 26",
			from: &day26,
			to:   &day27,
			want: []int{104, 105},
		},
		{
			name: "limite inferior abierto",
			from: &day26,
			want: []int{104, 105},
		},
		{
			name: "limite superior abierto",
			to:   &day25,
			want: []int{101, 108},
		},
		{
			name:   "resultado vacio",
			from:   &day26,
			to:     &day27,
			status: "REJECTED",
			want:   []int{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			found, err := GetAllReservationsFiltered(
				tc.from,
				tc.to,
				tc.status,
			)
			if err != nil {
				t.Fatal(err)
			}

			ids := make([]int, 0, len(found))
			for _, reservation := range found {
				ids = append(ids, reservation.ID)
			}
			sort.Ints(ids)

			if !reflect.DeepEqual(ids, tc.want) {
				t.Fatalf(
					"reservas: obtenidas=%v esperadas=%v",
					ids,
					tc.want,
				)
			}
		})
	}
}
