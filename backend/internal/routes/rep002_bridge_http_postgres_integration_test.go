//go:build integration

package routes

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	_ "github.com/jackc/pgx/v5/stdlib"

	"poli-redi-api/internal/adminbridge"
	"poli-redi-api/internal/adminexecutor"
	"poli-redi-api/internal/database"
	"poli-redi-api/internal/models"
)

func TestREP002PublicBridgePostgresHTTPEndToEnd(t *testing.T) {
	for _, name := range []string{
		"POLIREDI_3C_ISOLATED",
		"POLIREDI_SEC006_EPHEMERAL",
		"POLIREDI_SEC006_EXECUTOR_EPHEMERAL",
		"POLIREDI_REP002_EPHEMERAL",
	} {
		if os.Getenv(name) != "1" {
			t.Skip("requiere entorno PostgreSQL REP-002 aislado: " + name)
		}
	}

	t.Setenv("DEV_AUTH_ENABLED", "false")
	t.Setenv("MVP_SCOPE", "mvp3")
	t.Setenv("REP002_ADMIN_ROUTES_ENABLED", "true")

	publicURL := e3c4DSN(t, "DATABASE_URL", "poliredi_app")
	execURL := e3c4DSN(
		t,
		"SEC006_EXECUTOR_DATABASE_URL",
		"poliredi_admin_executor_login",
	)

	if publicURL.Host != execURL.Host {
		t.Fatal("la API y el ejecutor no usan la misma instancia")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 60*time.Second,
	)
	defer cancel()

	appDB, err := sql.Open("pgx", publicURL.String())
	if err != nil {
		t.Fatal(err)
	}
	defer appDB.Close()

	execDB, err := sql.Open("pgx", execURL.String())
	if err != nil {
		t.Fatal(err)
	}
	defer execDB.Close()

	if err := database.CheckSEC006BridgeStartup(
		ctx, appDB,
	); err != nil {
		t.Fatalf("runtime publico incorrecto: %v", err)
	}

	if err := execDB.PingContext(ctx); err != nil {
		t.Fatal("ejecutor PostgreSQL no disponible")
	}

	// Exigir las funciones REP-002. Nunca reportar PASS
	// si la base efimera no tiene PG16_0026/0027.
	var migrated bool

	err = execDB.QueryRowContext(ctx, `
		SELECT
			to_regprocedure(
				'public.rep002_create_infraction_snapshot(integer,integer,integer,text)'
			) IS NOT NULL
			AND to_regprocedure(
				'public.rep002_list_infractions_snapshot(integer,integer)'
			) IS NOT NULL
	`).Scan(&migrated)

	if err != nil || !migrated {
		t.Fatal("faltan migraciones REP-002 en la base efimera")
	}

	lookup := func(email string) int {
		t.Helper()

		var id int

		err := appDB.QueryRowContext(
			ctx,
			"SELECT id FROM public.users WHERE email=$1",
			email,
		).Scan(&id)

		if err != nil || id <= 0 {
			t.Fatalf("fixture ausente %q: %v", email, err)
		}

		return id
	}

	actorID := lookup("sec006-errors-actor@example.invalid")
	targetID := lookup("sec006-errors-target@example.invalid")

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	issuer := "https://login.microsoftonline.com/" +
		e3c4Tenant + "/v2.0"

	verifier, err := adminexecutor.NewEntraJWTVerifier(
		e3c4Tenant,
		issuer,
		e3c4Audience,
		e3c4Client,
		func(*jwt.Token) (any, error) {
			return &key.PublicKey, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	directory, err := adminexecutor.NewPostgresDirectory(execDB)
	if err != nil {
		t.Fatal(err)
	}

	operator, err := adminexecutor.NewPostgresOperator(execDB)
	if err != nil {
		t.Fatal(err)
	}

	service, err := adminexecutor.New(
		e3c4Tenant, verifier, directory, operator,
	)
	if err != nil {
		t.Fatal(err)
	}

	privateHandler, err :=
		adminexecutor.NewPrivateAdminHTTPHandler(service)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now()

	claims := jwt.MapClaims{
		"iss": issuer,
		"aud": e3c4Audience,
		"tid": e3c4Tenant,
		"oid": e3c4OID,
		"azp": e3c4Client,
		"scp": "PoliREDI.Admin.Execute",
		"ver": "2.0",
		"sub": "rep002-test-subject",
		"iat": now.Unix(),
		"nbf": now.Add(-time.Minute).Unix(),
		"exp": now.Add(10 * time.Minute).Unix(),
	}

	signed := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signed.Header["kid"] = "rep002-isolated-key"

	delegatedToken, err := signed.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := verifier.Verify(
		ctx, delegatedToken,
	); err != nil {
		t.Fatalf("JWT delegado rechazado: %v", err)
	}

	private := httptest.NewUnstartedServer(privateHandler)
	private.TLS = &tls.Config{MinVersion: tls.VersionTLS13}
	private.StartTLS()
	defer private.Close()

	client, err := adminbridge.NewPrivateExecutorHTTPClient(
		private.URL,
		private.Client().Transport,
	)
	if err != nil {
		t.Fatal(err)
	}

	// OAuth OBO simulado; el resto de la cadena es real.
	exchanger := &e3c4OBO{delegated: delegatedToken}

	bridge, err := adminbridge.New(exchanger, client)
	if err != nil {
		t.Fatal(err)
	}

	api := fiber.New()

	authFixture := func(c *fiber.Ctx) error {
		c.Locals(
			"localUser",
			models.LocalAuthUser{
				ID: actorID, IsAdmin: true,
			},
		)
		return c.Next()
	}

	protected := api.Group("/api", authFixture)
	registerSEC006AdminMutationRoutes(protected, bridge)

	path := "/api/admin/users/" +
		strconv.Itoa(targetID) + "/infractions"

	send := func(
		method, token, body string,
	) (int, []byte) {
		t.Helper()

		request, err := http.NewRequest(
			method,
			path,
			strings.NewReader(body),
		)
		if err != nil {
			t.Fatal(err)
		}

		if token != "" {
			request.Header.Set(
				"Authorization",
				"Bearer "+token,
			)
		}

		if method == http.MethodPost {
			request.Header.Set(
				"Content-Type",
				"application/json",
			)
		}

		response, err := api.Test(request, 10000)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()

		data, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatal(err)
		}

		return response.StatusCode, data
	}

	// 1. Crear mediante la cadena HTTP completa.
	reason := fmt.Sprintf(
		"Incumplimiento institucional REP002 %d",
		now.UnixNano(),
	)

	status, data := send(
		http.MethodPost,
		e3c4PublicToken,
		fmt.Sprintf(`{"reason":%q}`, reason),
	)

	if status != http.StatusCreated {
		t.Fatalf(
			"POST: esperado 201, recibido %d: %s",
			status, data,
		)
	}

	var created models.AdminInfraction

	if err := json.Unmarshal(data, &created); err != nil {
		t.Fatal(err)
	}

	if created.ID <= 0 ||
		created.ActorUserID != actorID ||
		created.TargetUserID != targetID ||
		created.Reason != reason {
		t.Fatal("resultado de creacion inconsistente")
	}

	t.Log("PASS: API -> OBO -> HTTPS -> JWT -> PostgreSQL")

	// 2. Consultar con el mismo administrador.
	status, data = send(
		http.MethodGet,
		e3c4PublicToken,
		"",
	)

	if status != http.StatusOK {
		t.Fatalf("GET: recibido %d: %s", status, data)
	}

	var history []models.AdminInfraction

	if err := json.Unmarshal(data, &history); err != nil {
		t.Fatal(err)
	}

	found := false
	for _, item := range history {
		if item.ID == created.ID &&
			item.TargetUserID == targetID {
			found = true
		}
	}

	if !found {
		t.Fatal("infraccion creada no aparece en historial")
	}

	t.Log("PASS: historial recuperado desde PostgreSQL")

	// 3. No aceptar operaciones sin Authorization.
	status, _ = send(
		http.MethodPost,
		"",
		fmt.Sprintf(`{"reason":%q}`, reason),
	)

	if status != http.StatusUnauthorized {
		t.Fatalf("sin token: esperado 401, recibido %d", status)
	}

	// 4. Prohibir actor arbitrario desde el navegador.
	status, _ = send(
		http.MethodPost,
		e3c4PublicToken,
		fmt.Sprintf(
			`{"reason":%q,"actor_user_id":999}`,
			reason,
		),
	)

	if status != http.StatusBadRequest {
		t.Fatalf(
			"actor inyectado: esperado 400, recibido %d",
			status,
		)
	}

	if exchanger.calls != 2 {
		t.Fatalf(
			"OBO: esperadas 2 llamadas, recibidas %d",
			exchanger.calls,
		)
	}

	t.Log("PASS: accesos invalidos rechazados")
	t.Log("REP002: INTEGRACION HTTP POSTGRESQL PASS")
}
