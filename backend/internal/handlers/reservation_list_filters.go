package handlers

import (
	"errors"
	"strings"
	"time"

	"poli-redi-api/internal/businessclock"
)

type reservationListFilters struct {
	From   *time.Time
	To     *time.Time
	Status string
}

// date representa el día completo en America/Santiago.
// from es inclusivo y to es exclusivo, igual que disponibilidad.
func parseReservationListFilters(
	dateValue, fromValue, toValue, statusValue string,
) (reservationListFilters, error) {
	result := reservationListFilters{}

	dateValue = strings.TrimSpace(dateValue)
	fromValue = strings.TrimSpace(fromValue)
	toValue = strings.TrimSpace(toValue)
	statusValue = strings.ToUpper(strings.TrimSpace(statusValue))

	switch statusValue {
	case "", "PENDING", "CONFIRMED", "CANCELLED", "REJECTED", "EXPIRED":
		result.Status = statusValue
	default:
		return result, errors.New(
			"status debe ser PENDING, CONFIRMED o CANCELLED",
		)
	}

	if dateValue != "" {
		if fromValue != "" || toValue != "" {
			return result, errors.New(
				"date no se puede combinar con from o to",
			)
		}

		day, err := time.ParseInLocation(
			"2006-01-02", dateValue, businessclock.Location(),
		)
		if err != nil {
			return result, errors.New("date debe usar YYYY-MM-DD")
		}

		until := day.AddDate(0, 0, 1)
		result.From = &day
		result.To = &until
		return result, nil
	}

	if fromValue != "" {
		from, err := parseRangeBoundary(
			fromValue, time.Time{}, businessclock.Location(),
		)
		if err != nil {
			return result, errors.New(
				"from debe usar YYYY-MM-DD o RFC3339",
			)
		}
		result.From = &from
	}

	if toValue != "" {
		to, err := parseRangeBoundary(
			toValue, time.Time{}, businessclock.Location(),
		)
		if err != nil {
			return result, errors.New(
				"to debe usar YYYY-MM-DD o RFC3339",
			)
		}
		result.To = &to
	}

	if result.From != nil && result.To != nil &&
		!result.To.After(*result.From) {
		return result, errors.New("to debe ser posterior a from")
	}

	return result, nil
}
