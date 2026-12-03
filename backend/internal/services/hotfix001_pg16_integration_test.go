//go:build integration

package services

import (
	"context"
	"errors"
	"net/url"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"

	"poli-redi-api/internal/businessclock"
	"poli-redi-api/internal/database"
	"poli-redi-api/internal/models"
)

func TestHOTFIX001PolicyResourceExpansionPG16(t *testing.T) {
	nonce := os.Getenv("POLIREDI_HOTFIX001_NONCE")

	if os.Getenv("POLIREDI_HOTFIX001_EPHEMERAL") != "1" ||
		len(nonce) < 16 {
		t.Fatal("requiere fixture efimero HOTFIX001")
	}

	u, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil ||
		u.Scheme != "postgres" ||
		u.Hostname() != "127.0.0.1" ||
		u.Port() == "" ||
		u.Path != "/poliredi" {
		t.Fatal("conexion no autorizada")
	}

	if err := database.Connect(); err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(), 60*time.Second,
	)
	defer cancel()

	db := database.DB

	queryInt := func(query string, args ...any) int {
		t.Helper()
		var n int
		if err := db.QueryRowContext(
			ctx, query, args...,
		).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	prefix := "HOTFIX-001-" + nonce

	individual := queryInt(`
        SELECT id FROM resources
        WHERE name = $1
          AND is_active
          AND reservation_mode = 'RESERVABLE'
    `, prefix+"-individual")

	group := queryInt(`
        SELECT id FROM resources
        WHERE name = $1
          AND is_active
          AND reservation_mode = 'RESERVABLE'
    `, prefix+"-group")

	t.Log("HOTFIX-ISOLATED-FIXTURE-PASS")

	adminID := queryInt(`
        SELECT id FROM users
        WHERE lower(email) = 'admin@poliredi.local'
    `)

	originalResource := queryInt(`
        SELECT id FROM resources
        WHERE name = 'Cancha 1, Centro Deportivo'
    `)

	activityID := queryInt(`
        SELECT id FROM activities
        WHERE name = 'Fútbol'
    `)

	userA := queryInt(`
        SELECT id FROM users
        WHERE lower(email) = 'usuario@poliredi.local'
    `)

	userB := queryInt(`
        SELECT id FROM users WHERE email = $1
    `, nonce+".individual@test.local")

	userC := queryInt(`
        SELECT id FROM users WHERE email = $1
    `, nonce+".group@test.local")

	baseline, err := GetCurrentReservationPolicy()
	if err != nil {
		t.Fatal(err)
	}

	if slices.Contains(baseline.ResourceIDs, individual) ||
		slices.Contains(baseline.ResourceIDs, group) {
		t.Fatal("recursos nuevos incluidos antes de publicar")
	}

	if !slices.Contains(
		baseline.ResourceIDs, originalResource,
	) {
		t.Fatal("recurso historico ausente")
	}

	if !slices.Contains(
		baseline.AllowedDurations, 60,
	) {
		t.Fatal("fixture sin duracion de 60 minutos")
	}

	now := businessclock.Now()

	start := time.Date(
		now.Year(), now.Month(), now.Day(),
		20, 0, 0, 0, businessclock.Location(),
	).AddDate(0, 0, 1)

	makeReservation := func(
		userID, resourceID int,
	) models.Reservation {
		t.Helper()

		result, err := CreateReservation(
			models.Reservation{
				UserID:          userID,
				ResourceID:      resourceID,
				ActivityID:      &activityID,
				StartTime:       start,
				DurationMinutes: 60,
			},
		)

		if err != nil {
			t.Fatalf("crear reserva: %v", err)
		}
		return result
	}

	historical := makeReservation(
		userA, originalResource,
	)

	if historical.PolicyID != baseline.ID {
		t.Fatal("reserva original sin politica A")
	}

	snapshot := func(id int) string {
		t.Helper()
		var result string
		if err := db.QueryRowContext(ctx, `
            SELECT to_jsonb(r)::text
            FROM reservations r
            WHERE id = $1
        `, id).Scan(&result); err != nil {
			t.Fatal(err)
		}
		return result
	}

	historicalBefore := snapshot(historical.ID)

	requestFrom := func(
		p models.ReservationPolicy,
	) models.PublishReservationPolicyRequest {
		rules := append(
			[]models.PolicyGroupResource{},
			p.GroupResources...,
		)

		return models.PublishReservationPolicyRequest{
			ExpectedPolicyID:            p.ID,
			ReservableWindowDays:        p.ReservableWindowDays,
			RequestFrequencyDays:        p.RequestFrequencyDays,
			ConfirmationDeadlineMinutes: p.ConfirmationDeadlineMinutes,
			MinimumParticipants:         p.MinimumParticipants,
			OpeningMinute:               p.OpeningMinute,
			ClosingMinute:               p.ClosingMinute,
			SlotIntervalMinutes:         p.SlotIntervalMinutes,
			AllowedDurations:            append([]int{}, p.AllowedDurations...),
			ResourceIDs:                 append([]int{}, p.ResourceIDs...),
			GroupResources:              &rules,
		}
	}

	countPolicies := func() int {
		return queryInt(
			`SELECT count(*) FROM reservation_policies`,
		)
	}

	assertCurrent := func(id int) {
		t.Helper()
		p, err := GetCurrentReservationPolicy()
		if err != nil || p.ID != id {
			t.Fatalf("politica vigente incorrecta: %v", err)
		}
	}

	containsRule := func(
		p models.ReservationPolicy, id int,
	) bool {
		for _, rule := range p.GroupResources {
			if rule.ResourceID == id {
				return true
			}
		}
		return false
	}

	// B: ampliar alcance sin reglas grupales nuevas.

	reqB := requestFrom(baseline)

	reqB.ResourceIDs = append(
		reqB.ResourceIDs, individual, group,
	)

	countA := countPolicies()
	keyB := "hotfix001-b-" + nonce

	policyB, replay, err := PublishReservationPolicy(
		reqB, adminID, keyB,
	)

	if err != nil || replay ||
		policyB.ID == baseline.ID {
		t.Fatalf("publicacion B: %v", err)
	}

	expectedIDs := append(
		[]int{}, baseline.ResourceIDs...,
	)
	expectedIDs = append(expectedIDs, individual, group)
	slices.Sort(expectedIDs)

	if !slices.Equal(policyB.ResourceIDs, expectedIDs) {
		t.Fatal("alcance B incorrecto")
	}

	if !slices.Equal(
		policyB.GroupResources, baseline.GroupResources,
	) {
		t.Fatal("reglas grupales originales modificadas")
	}

	if countPolicies() != countA+1 {
		t.Fatal("cantidad de versiones incorrecta")
	}

	assertCurrent(policyB.ID)

	t.Log("HOTFIX-EXPAND-RESOURCE-SCOPE-PASS")

	if containsRule(policyB, individual) ||
		containsRule(policyB, group) {
		t.Fatal("confirmacion grupal automatica")
	}

	t.Log("HOTFIX-NO-AUTOMATIC-GROUP-PASS")

	// Idempotencia sobre la publicacion B.

	repeated, replay, err := PublishReservationPolicy(
		reqB, adminID, keyB,
	)

	if err != nil || !replay ||
		repeated.ID != policyB.ID ||
		countPolicies() != countA+1 {
		t.Fatalf("replay B incorrecto: %v", err)
	}

	t.Log("HOTFIX-IDEMPOTENCY-PASS")

	// Conflicto de version.

	_, _, err = PublishReservationPolicy(
		reqB, adminID, "hotfix001-stale-"+nonce,
	)

	if !errors.Is(err, ErrReservationPolicyStale) {
		t.Fatalf("esperaba version obsoleta: %v", err)
	}

	assertCurrent(policyB.ID)

	t.Log("HOTFIX-STALE-VERSION-PASS")

	// Una reserva real de servicio en el recurso nuevo.

	reservationB := makeReservation(userB, individual)

	if reservationB.PolicyID != policyB.ID ||
		reservationB.IsGroupReservation {
		t.Fatal("reserva individual nueva incorrecta")
	}

	snapshotB := snapshot(reservationB.ID)

	t.Log("HOTFIX-NEW-INDIVIDUAL-RESERVATION-PASS")

	// Rechazar minimo superior a capacidad.

	invalid := requestFrom(policyB)

	invalidRules := append(
		*invalid.GroupResources,
		models.PolicyGroupResource{
			ResourceID:          group,
			MinimumParticipants: 31,
		},
	)
	invalid.GroupResources = &invalidRules

	_, _, err = PublishReservationPolicy(
		invalid, adminID, "hotfix001-capacity-"+nonce,
	)

	var validation ReservationPolicyValidationError

	if !errors.As(err, &validation) {
		t.Fatalf("minimo invalido no rechazado: %v", err)
	}

	if countPolicies() != countA+1 {
		t.Fatal("rechazo creo otra version")
	}

	assertCurrent(policyB.ID)

	t.Log("HOTFIX-CAPACITY-REJECTION-PASS")

	// C: configurar explicitamente un minimo grupal.

	reqC := requestFrom(policyB)

	rulesC := append(
		*reqC.GroupResources,
		models.PolicyGroupResource{
			ResourceID:          group,
			MinimumParticipants: 12,
		},
	)

	reqC.GroupResources = &rulesC

	policyC, replay, err := PublishReservationPolicy(
		reqC, adminID, "hotfix001-c-"+nonce,
	)

	if err != nil || replay ||
		policyC.ID == policyB.ID {
		t.Fatalf("publicacion C: %v", err)
	}

	assertCurrent(policyC.ID)

	if countPolicies() != countA+2 {
		t.Fatal("cantidad de versiones incorrecta")
	}

	if !slices.Equal(
		policyC.ResourceIDs, policyB.ResourceIDs,
	) {
		t.Fatal("cambio inesperado de alcance")
	}

	found := false

	for _, rule := range policyC.GroupResources {
		if rule.ResourceID == group &&
			rule.MinimumParticipants == 12 {
			found = true
		}
	}

	if !found || containsRule(policyC, individual) {
		t.Fatal("configuracion grupal incorrecta")
	}

	t.Log("HOTFIX-EXPLICIT-GROUP-PASS")

	reservationC := makeReservation(userC, group)

	if reservationC.PolicyID != policyC.ID ||
		!reservationC.IsGroupReservation ||
		reservationC.Status != models.ReservationStatusPending {
		t.Fatal("reserva grupal nueva incorrecta")
	}

	t.Log("HOTFIX-NEW-GROUP-RESERVATION-PASS")

	// Preservacion de las filas historicas completas.

	if snapshot(historical.ID) != historicalBefore ||
		snapshot(reservationB.ID) != snapshotB {
		t.Fatal("una publicacion modifico reservas previas")
	}

	t.Log("HOTFIX-HISTORICAL-RESERVATION-SNAPSHOT-PASS")

	history, err := GetReservationPolicyHistory()
	if err != nil {
		t.Fatal(err)
	}

	for _, old := range []models.ReservationPolicy{
		baseline, policyB,
	} {
		found := false

		for _, p := range history {
			if p.ID != old.ID {
				continue
			}

			found = true

			if p.EffectiveTo == nil {
				t.Fatal("version anterior sigue vigente")
			}

			// Solo se admite el cierre de vigencia.
			p.EffectiveTo = old.EffectiveTo

			if !reflect.DeepEqual(p, old) {
				t.Fatal("politica historica modificada")
			}
		}

		if !found {
			t.Fatal("politica historica desaparecida")
		}
	}

	assertCurrent(policyC.ID)

	t.Log("HOTFIX-HISTORICAL-POLICIES-PASS")
	t.Log("HOTFIX001-PG16-INTEGRATION-PASS")
}
