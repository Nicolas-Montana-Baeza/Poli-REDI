package services

import (
	"strings"
	"testing"

	"poli-redi-api/internal/models"
)

func TestUX001ReservationPolicySlotInterval(t *testing.T) {
	cases := []struct {
		interval int
		accepted bool
	}{
		{15, true},
		{30, true},
		{1, false},
		{7, false},
		{20, false},
		{45, false},
		{1440, false},
	}

	for _, tc := range cases {
		got := validReservationPolicySlotInterval(
			tc.interval,
		)

		if got != tc.accepted {
			t.Errorf(
				"intervalo=%d: obtenido=%v esperado=%v",
				tc.interval,
				got,
				tc.accepted,
			)
		}
	}
}

func TestUX001PublishRejectsUnsupportedInterval(
	t *testing.T,
) {
	request := models.PublishReservationPolicyRequest{
		ExpectedPolicyID:            1,
		ReservableWindowDays:        7,
		RequestFrequencyDays:        7,
		ConfirmationDeadlineMinutes: 60,
		MinimumParticipants:         10,
		OpeningMinute:               480,
		ClosingMinute:               1320,
		SlotIntervalMinutes:         20,
		AllowedDurations:            []int{60},
		ResourceIDs:                 []int{1},
	}

	_, _, err := PublishReservationPolicy(
		request,
		1,
		"ux001-slot-validation",
	)

	if err == nil {
		t.Fatal("publicación con intervalo 20 fue aceptada")
	}

	if !strings.Contains(
		err.Error(),
		"15 o 30 minutos",
	) {
		t.Fatalf(
			"mensaje inesperado: %v",
			err,
		)
	}
}
