//go:build integration

package adminexecutor

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	e2bTenant = "11111111-1111-4111-8111-111111111111"
	e2bOID    = "22222222-2222-4222-8222-222222222222"
	e2bActor  = "sec006-e2b-actor@example.invalid"
	e2bTarget = "sec006-e2b-target@example.invalid"
)

func e2bRequireDenied(t *testing.T, err error) {
	t.Helper()

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) ||
		pgErr.Code != "42501" {
		t.Fatalf(
			"esperado SQLSTATE 42501, obtenido %v",
			err,
		)
	}
}

func e2bCheckURL(
	t *testing.T,
	raw, expectedUser string,
) *url.URL {
	t.Helper()

	u, err := url.Parse(raw)
	if err != nil ||
		u.Scheme != "postgres" ||
		u.Hostname() != "127.0.0.1" ||
		u.Port() == "" ||
		u.User == nil ||
		u.User.Username() != expectedUser ||
		u.Path != "/poliredi" {
		t.Fatal("conexion no corresponde a PostgreSQL efimero")
	}

	return u
}

func TestSEC006ExecutorRealPostgresIntegration(t *testing.T) {
	if os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_SEC006_EPHEMERAL") != "1" ||
		os.Getenv("POLIREDI_SEC006_EXECUTOR_EPHEMERAL") != "1" {
		t.Skip("requiere PostgreSQL efimero SEC-006")
	}

	t.Setenv("DEV_AUTH_ENABLED", "false")

	appURL := os.Getenv("DATABASE_URL")
	executorURL := os.Getenv(
		"SEC006_EXECUTOR_DATABASE_URL",
	)

	appParsed := e2bCheckURL(
		t, appURL, "poliredi_app",
	)
	executorParsed := e2bCheckURL(
		t, executorURL,
		"poliredi_admin_executor_login",
	)

	if appParsed.Port() != executorParsed.Port() {
		t.Fatal("conexiones apuntan a bases diferentes")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 30*time.Second,
	)
	defer cancel()

	appDB, err := sql.Open("pgx", appURL)
	if err != nil {
		t.Fatal(err)
	}
	defer appDB.Close()

	executorDB, err := sql.Open("pgx", executorURL)
	if err != nil {
		t.Fatal(err)
	}
	defer executorDB.Close()

	if err := appDB.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	if err := executorDB.PingContext(ctx); err != nil {
		t.Fatal(err)
	}

	var appSession, executorSession string

	if err := appDB.QueryRowContext(
		ctx, "SELECT session_user",
	).Scan(&appSession); err != nil {
		t.Fatal(err)
	}

	if err := executorDB.QueryRowContext(
		ctx, "SELECT session_user",
	).Scan(&executorSession); err != nil {
		t.Fatal(err)
	}

	if appSession != "poliredi_app" ||
		executorSession != "poliredi_admin_executor_login" {
		t.Fatalf(
			"separacion fallida: app=%s executor=%s",
			appSession, executorSession,
		)
	}

	t.Run("login_sin_privilegios_heredados", func(t *testing.T) {
		var email string
		err := executorDB.QueryRowContext(
			ctx,
			"SELECT email FROM public.users LIMIT 1",
		).Scan(&email)
		e2bRequireDenied(t, err)
	})

	var actorID, targetID int

	if err := appDB.QueryRowContext(
		ctx,
		"SELECT id FROM public.users WHERE email=$1",
		e2bActor,
	).Scan(&actorID); err != nil {
		t.Fatal(err)
	}

	if err := appDB.QueryRowContext(
		ctx,
		"SELECT id FROM public.users WHERE email=$1",
		e2bTarget,
	).Scan(&targetID); err != nil {
		t.Fatal(err)
	}

	t.Run("runtime_sin_escritura_privilegiada", func(t *testing.T) {
		_, err := appDB.ExecContext(
			ctx,
			"UPDATE public.users SET is_admin=true WHERE id=$1",
			targetID,
		)
		e2bRequireDenied(t, err)

		_, err = appDB.ExecContext(
			ctx,
			"UPDATE public.users SET is_blocked=true WHERE id=$1",
			targetID,
		)
		e2bRequireDenied(t, err)

		_, err = appDB.ExecContext(
			ctx,
			"SET ROLE poliredi_admin_operator",
		)
		e2bRequireDenied(t, err)

		var auditID int64
		err = appDB.QueryRowContext(
			ctx,
			`SELECT public.sec006_change_admin_role(
				$1, $2, true, 'Intento no autorizado'
			)`,
			actorID, targetID,
		).Scan(&auditID)
		e2bRequireDenied(t, err)
	})

	t.Run("pool_publico_rechazado", func(t *testing.T) {
		directory, err := NewPostgresDirectory(appDB)
		if err != nil {
			t.Fatal(err)
		}

		_, err = directory.FindByIdentity(
			ctx, e2bTenant, e2bOID,
		)
		if !errors.Is(err, ErrUnavailable) {
			t.Fatalf(
				"pool publico pudo consultar como ejecutor: %v",
				err,
			)
		}

		operator, err := NewPostgresOperator(appDB)
		if err != nil {
			t.Fatal(err)
		}

		_, err = operator.ChangeRole(
			ctx, actorID, targetID, true,
			"Cambio de rol no autorizado",
		)
		if !errors.Is(err, ErrUnavailable) {
			t.Fatalf(
				"pool publico pudo activar operador: %v",
				err,
			)
		}

		_, err = operator.ChangeAccess(
			ctx, actorID, targetID, true,
			"Bloqueo no autorizado",
		)
		if !errors.Is(err, ErrUnavailable) {
			t.Fatalf(
				"pool publico pudo cambiar bloqueo: %v",
				err,
			)
		}
	})

	t.Run("ejecutor_sin_rol_activado", func(t *testing.T) {
		_, err := executorDB.ExecContext(
			ctx,
			"UPDATE public.users SET is_admin=true WHERE id=$1",
			targetID,
		)
		e2bRequireDenied(t, err)

		var auditID int64

		err = executorDB.QueryRowContext(
			ctx,
			`SELECT public.sec006_change_admin_role(
                $1, $2, true, 'Intento sin rol activo'
            )`,
			actorID, targetID,
		).Scan(&auditID)

		e2bRequireDenied(t, err)

		_, err = executorDB.ExecContext(
			ctx,
			"SET ROLE poliredi_identity_operator",
		)
		e2bRequireDenied(t, err)
	})

	directory, err := NewPostgresDirectory(executorDB)
	if err != nil {
		t.Fatal(err)
	}

	operator, err := NewPostgresOperator(executorDB)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("resolucion_identidad_real", func(t *testing.T) {
		user, err := directory.FindByIdentity(
			ctx, e2bTenant, e2bOID,
		)
		if err != nil ||
			user.ID != actorID ||
			!user.IsAdmin ||
			user.IsBlocked {
			t.Fatalf(
				"identidad no resuelta: %+v %v",
				user, err,
			)
		}
	})

	privateKey, err := rsa.GenerateKey(
		rand.Reader, 2048,
	)
	if err != nil {
		t.Fatal(err)
	}

	issuer := "https://login.microsoftonline.com/" +
		e2bTenant + "/v2.0"

	verifier, err := NewEntraJWTVerifier(
		e2bTenant,
		issuer,
		testAudience,
		testAuthorizedClientID,
		func(token *jwt.Token) (any, error) {
			return &privateKey.PublicKey, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	service, err := New(
		e2bTenant, verifier, directory, operator,
	)
	if err != nil {
		t.Fatal(err)
	}

	claims := validEntraClaims()
	claims.TID = e2bTenant
	claims.OID = e2bOID
	claims.Issuer = issuer

	token := signTestEntraToken(
		t,
		privateKey,
		jwt.SigningMethodRS256,
		claims,
		true,
	)

	t.Run("cambio_rol_y_bloqueo_atomicos", func(t *testing.T) {
		roleAuditID, err := service.ChangeRole(
			ctx,
			token,
			Request{
				TargetID: targetID,
				State:    true,
				Reason:   "Promocion de integracion E2B",
			},
		)
		if err != nil || roleAuditID <= 0 {
			t.Fatalf("cambio de rol fallido: %v", err)
		}

		accessAuditID, err := service.ChangeAccess(
			ctx,
			token,
			Request{
				TargetID: targetID,
				State:    true,
				Reason:   "Bloqueo de integracion E2B",
			},
		)
		if err != nil || accessAuditID <= 0 {
			t.Fatalf("bloqueo fallido: %v", err)
		}

		var isAdmin, isBlocked bool
		err = appDB.QueryRowContext(
			ctx,
			`SELECT is_admin, is_blocked
			 FROM public.users WHERE id=$1`,
			targetID,
		).Scan(&isAdmin, &isBlocked)
		if err != nil || !isAdmin || !isBlocked {
			t.Fatalf(
				"estado final incorrecto: %v",
				err,
			)
		}

		var roleCount, accessCount int

		err = appDB.QueryRowContext(
			ctx,
			`SELECT count(*)
			 FROM public.user_role_audit
			 WHERE id=$1 AND actor_user_id=$2
			   AND target_user_id=$3
			   AND previous_is_admin=false
			   AND new_is_admin=true`,
			roleAuditID, actorID, targetID,
		).Scan(&roleCount)
		if err != nil || roleCount != 1 {
			t.Fatalf("auditoria de rol: %v", err)
		}

		err = appDB.QueryRowContext(
			ctx,
			`SELECT count(*)
			 FROM public.user_access_audit
			 WHERE id=$1 AND actor_user_id=$2
			   AND target_user_id=$3
			   AND previous_is_blocked=false
			   AND new_is_blocked=true`,
			accessAuditID, actorID, targetID,
		).Scan(&accessCount)
		if err != nil || accessCount != 1 {
			t.Fatalf("auditoria de acceso: %v", err)
		}
	})

	t.Log("SEC-006 S5D4B2E2B POSTGRESQL REAL: PASS")
}
