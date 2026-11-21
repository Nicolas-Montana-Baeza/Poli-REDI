//go:build integration

package repositories

import (
	"context"
	"errors"
	"net/url"
	"os"
	"sync"
	"testing"

	"poli-redi-api/internal/database"
)

func TestSEC006HistoricalLinkPostgresIntegration(t *testing.T) {
	if os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_SEC006_EPHEMERAL") != "1" ||
		os.Getenv("POLIREDI_SEC006_S5C_FIXTURE") != "1" {
		t.Skip("requiere PostgreSQL efimero con fixtures S5C")
	}

	parsed, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil || parsed.Hostname() != "127.0.0.1" ||
		parsed.Port() == "" {
		t.Fatal("solo se admite PostgreSQL efimero local")
	}

	if err := database.Connect(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)

	ctx := context.Background()

	userID := func(slug string) int {
		t.Helper()
		var id int
		err := database.DB.QueryRowContext(ctx, `
			SELECT id FROM users WHERE email=$1
		`, "sec006-s5c-"+slug+"@example.invalid").Scan(&id)
		if err != nil {
			t.Fatalf("fixture %s: %v", slug, err)
		}
		return id
	}

	actor := userID("actor")
	approver := userID("approver")

	t.Run("vinculacion_valida_y_preservacion", func(t *testing.T) {
		target := userID("ok")

		before, err := getUserByID(ctx, target)
		if err != nil {
			t.Fatal(err)
		}

		linked, err := LinkHistoricalEntraIdentity(
			actor, target, "SEC006-S5C-ok",
		)
		if err != nil {
			t.Fatal(err)
		}

		if linked.ID != before.ID ||
			linked.Email != before.Email ||
			linked.RUT != before.RUT ||
			linked.IsAdmin != before.IsAdmin ||
			linked.IsBlocked != before.IsBlocked ||
			linked.TenantID != "a1234567-1234-1234-1234-123456789abc" ||
			linked.OID != "f0000000-0000-4000-8000-000000000001" {
			t.Fatalf("cuenta historica alterada: %+v", linked)
		}

		var auditCount int
		err = database.DB.QueryRowContext(ctx, `
			SELECT count(*)
			FROM user_identity_link_audit
			WHERE target_user_id=$1
			  AND actor_user_id=$2
			  AND approved_by_user_id=$3
			  AND approval_reference=$4
		`, target, actor, approver, "SEC006-S5C-ok").Scan(
			&auditCount,
		)
		if err != nil || auditCount != 1 {
			t.Fatalf("auditoria incorrecta: %d %v", auditCount, err)
		}
	})

	t.Run("administrador_historico_preservado", func(t *testing.T) {
		target := userID("admin-target")

		user, err := LinkHistoricalEntraIdentity(
			actor, target, "SEC006-S5C-admin-target",
		)
		if err != nil {
			t.Fatal(err)
		}
		if user.ID != target || !user.IsAdmin {
			t.Fatalf("rol administrativo perdido: %+v", user)
		}
	})

	rejections := []struct {
		name   string
		actor  string
		target string
		ref    string
		want   error
	}{
		{
			"ejecutor_no_administrador",
			"outsider", "unauthorized",
			"SEC006-S5C-unauthorized",
			ErrSEC006LinkUnauthorized,
		},
		{
			"aprobador_bloqueado",
			"actor", "blocked-approver-target",
			"SEC006-S5C-blocked-approver-target",
			ErrSEC006LinkUnauthorized,
		},
		{
			"aprobador_no_administrador",
			"actor", "nonadmin-approver-target",
			"SEC006-S5C-nonadmin-approver-target",
			ErrSEC006LinkUnauthorized,
		},
		{
			"aprobacion_vencida",
			"actor", "expired",
			"SEC006-S5C-expired",
			ErrSEC006LinkApprovalInvalid,
		},
		{
			"aprobacion_inexistente",
			"actor", "unrelated",
			"SEC006-S5C-INEXISTENTE",
			ErrSEC006LinkApprovalInvalid,
		},
		{
			"destino_no_coincide",
			"actor", "unrelated",
			"SEC006-S5C-mismatch",
			ErrSEC006LinkApprovalInvalid,
		},
		{
			"identidad_ya_vinculada",
			"actor", "linked",
			"SEC006-S5C-linked",
			ErrSEC006LinkConflict,
		},
		{
			"identidad_ocupada",
			"actor", "occupied",
			"SEC006-S5C-occupied",
			ErrSEC006LinkConflict,
		},
		{
			"ejecutor_igual_aprobador",
			"approver", "self-approval",
			"SEC006-S5C-self-approval",
			ErrSEC006LinkApprovalInvalid,
		},
	}

	for _, tc := range rejections {
		t.Run(tc.name, func(t *testing.T) {
			user, err := LinkHistoricalEntraIdentity(
				userID(tc.actor),
				userID(tc.target),
				tc.ref,
			)
			if user != nil || !errors.Is(err, tc.want) {
				t.Fatalf(
					"rechazo inesperado: user=%v err=%v",
					user, err,
				)
			}
		})
	}

	t.Run("rollback_si_falla_auditoria", func(t *testing.T) {
		target := userID("rollback")

		linked, err := LinkHistoricalEntraIdentity(
			actor, target, "SEC006-S5C-rollback",
		)
		if linked != nil ||
			!errors.Is(err, ErrSEC006LinkConflict) {
			t.Fatalf("se esperaba conflicto: %v", err)
		}

		stored, err := getUserByID(ctx, target)
		if err != nil {
			t.Fatal(err)
		}
		if stored.OID != "" || stored.TenantID != "" {
			t.Fatalf("rollback incompleto: %+v", stored)
		}

		var count int
		err = database.DB.QueryRowContext(ctx, `
			SELECT count(*) FROM user_identity_link_audit
			WHERE target_user_id=$1
		`, target).Scan(&count)
		if err != nil || count != 1 {
			t.Fatalf("auditoria alterada: %d %v", count, err)
		}
	})

	t.Run("concurrencia", func(t *testing.T) {
		target := userID("race")
		const workers = 2

		var wg sync.WaitGroup
		results := make([]error, workers)
		ids := make([]int, workers)

		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()

				user, err := LinkHistoricalEntraIdentity(
					actor, target, "SEC006-S5C-race",
				)
				results[index] = err
				if err == nil && user != nil {
					ids[index] = user.ID
				}
			}(i)
		}
		wg.Wait()

		successes, conflicts := 0, 0

		for i, err := range results {
			switch {
			case err == nil && ids[i] == target:
				successes++
			case errors.Is(err, ErrSEC006LinkConflict):
				conflicts++
			default:
				t.Fatalf(
					"worker %d: id=%d err=%v",
					i, ids[i], err,
				)
			}
		}

		if successes != 1 || conflicts != 1 {
			t.Fatalf(
				"concurrencia: exitos=%d conflictos=%d",
				successes, conflicts,
			)
		}

		var count int
		err := database.DB.QueryRowContext(ctx, `
			SELECT count(*) FROM user_identity_link_audit
			WHERE target_user_id=$1
		`, target).Scan(&count)
		if err != nil || count != 1 {
			t.Fatalf("auditorias duplicadas: %d %v", count, err)
		}
	})
}
