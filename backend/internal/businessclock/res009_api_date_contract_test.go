package businessclock

import (
	"encoding/json"
	"testing"
	"time"
)

func TestRES009APIJSONDateContract(t *testing.T) {
	if err := Configure("America/Santiago"); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name, input, local, utc string
	}{
		{
			"verano",
			"2026-11-24T10:00",
			"2026-11-24T10:00:00-03:00",
			"2026-11-24T13:00:00Z",
		},
		{
			"invierno",
			"2026-06-21T10:00",
			"2026-06-21T10:00:00-04:00",
			"2026-06-21T14:00:00Z",
		},
		{
			"verano_desde_UTC",
			"2026-11-24T13:00:00.000Z",
			"2026-11-24T10:00:00-03:00",
			"2026-11-24T13:00:00Z",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := ParseDateTime(tc.input)
			if err != nil {
				t.Fatal(err)
			}

			if got := parsed.Format(time.RFC3339); got != tc.local {
				t.Fatalf("hora local: %q, esperado %q", got, tc.local)
			}

			if got := parsed.UTC().Format(time.RFC3339); got != tc.utc {
				t.Fatalf("instante UTC: %q, esperado %q", got, tc.utc)
			}

			response := struct {
				StartTime time.Time `json:"startTime"`
			}{StartTime: parsed}

			raw, err := json.Marshal(response)
			if err != nil {
				t.Fatal(err)
			}

			var decoded struct {
				StartTime string `json:"startTime"`
			}
			if err := json.Unmarshal(raw, &decoded); err != nil {
				t.Fatal(err)
			}

			if decoded.StartTime != tc.local {
				t.Fatalf(
					"JSON API: %q, esperado %q",
					decoded.StartTime, tc.local,
				)
			}
		})
	}
}
