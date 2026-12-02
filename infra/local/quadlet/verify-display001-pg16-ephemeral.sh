#!/usr/bin/env bash
# DISPLAY-001: PostgreSQL 16 aislado y prueba HTTP en memoria (Fiber).
# No toca el stack, volumen, puerto ni base persistentes del servidor.
set -Eeuo pipefail

repo="${1:-$PWD}"
cd -- "$repo"
repo="$PWD"
branch="$(git branch --show-current)"
[[ "$branch" == "feature/mvp4" ||
   "$branch" == "feature/display001-calendario-interactivo" ||
   "$branch" == "feature/display001-operational" ]] || {
  echo "Rama no autorizada: $branch" >&2
  exit 1
}
git merge-base --is-ancestor 53814e4 HEAD
git diff --check
git diff --cached --quiet

for cmd in podman go openssl install mktemp seq grep; do
  command -v "$cmd" >/dev/null || { echo "Falta: $cmd" >&2; exit 1; }
done

uid="$(id -u)"
nonce="$(openssl rand -hex 16)"
owner_password="$(openssl rand -hex 24)"
app_password="$(openssl rand -hex 24)"
container_name="poliredi-display001-${uid}-$$"
volume_name="poliredi-display001-${uid}-$$"
tmp="$(mktemp -d "${TMPDIR:-/tmp}/poliredi-display001.XXXXXX")"
test_file="$repo/backend/internal/routes/display001_pg16_ephemeral_integration_test.go"

test ! -e "$test_file" || { echo "Archivo de prueba existente; no se sobrescribe: $test_file" >&2; exit 1; }
chmod 0755 "$tmp"

cleanup() {
  local code=$?
  trap - EXIT INT TERM
  if ((code != 0)) && podman container exists "$container_name" 2>/dev/null; then
    echo "=== PostgreSQL: últimas líneas del contenedor efímero ===" >&2
    podman logs "$container_name" 2>&1 | tail -n 45 >&2 || true
  fi
  if [[ -e "$test_file" ]]; then
    rm -- "$test_file"
  fi
  podman rm -f "$container_name" >/dev/null 2>&1 || true
  podman volume rm "$volume_name" >/dev/null 2>&1 || true
  rm -rf -- "$tmp"
  exit "$code"
}
trap cleanup EXIT INT TERM

install -m 0644 database/postgres/bootstrap/PG16_0000_local_role.sql "$tmp/000_local_role.sql"
for n in $(seq 1 15); do
  printf -v code '%04d' "$n"
  files=(database/postgres/migrations/PG16_${code}_*.sql)
  test "${#files[@]}" -eq 1 && test -f "${files[0]}" || {
    echo "Migración única PG16_${code} no encontrada" >&2; exit 1;
  }
  printf -v order '%03d' "$((n*10))"
  install -m 0644 "${files[0]}" "$tmp/${order}_${code}.sql"
  if ((n == 3)); then
    install -m 0644 database/postgres/seed/PG16_seed_mvp1.sql "$tmp/035_seed.sql"
  fi
done

echo '=== DISPLAY-001: crear PostgreSQL 16 efímero exclusivo ==='
podman volume create "$volume_name" >/dev/null
podman run -d \
  --name "$container_name" \
  --volume "$volume_name:/var/lib/postgresql/data" \
  --volume "$tmp:/docker-entrypoint-initdb.d:ro,Z" \
  --publish '127.0.0.1::5432' \
  --env 'POSTGRES_DB=poliredi' \
  --env 'POSTGRES_USER=poliredi_owner' \
  --env "POSTGRES_PASSWORD=$owner_password" \
  --env "POSTGRES_APP_PASSWORD=$app_password" \
  --env 'TZ=America/Santiago' \
  --env 'PGTZ=America/Santiago' \
  docker.io/library/postgres:16-alpine >/dev/null

ready=0
for _ in $(seq 1 90); do
  if podman logs "$container_name" 2>&1 | grep -F 'PostgreSQL init process complete; ready for start up.' >/dev/null; then
    if [[ "$(podman exec "$container_name" psql -U poliredi_owner -d poliredi -Atqc 'SELECT 1' 2>/dev/null || true)" == 1 ]]; then
      ready=1; break
    fi
  fi
  state="$(podman inspect -f '{{.State.Status}}' "$container_name" 2>/dev/null || true)"
  [[ "$state" != exited && "$state" != stopped ]] || { echo 'Contenedor terminó antes de inicializarse' >&2; exit 1; }
  sleep 2
done
[[ "$ready" == 1 ]] || { echo 'PostgreSQL no terminó de inicializar' >&2; exit 1; }

version="$(podman exec "$container_name" psql -U poliredi_owner -d poliredi -Atqc 'SHOW server_version_num')"
[[ "$version" =~ ^16[0-9]{4}$ ]] || { echo "Versión de PostgreSQL inesperada: $version" >&2; exit 1; }

echo '=== DISPLAY-001: insertar cuatro casos sintéticos en la base exclusiva ==='
podman exec -i "$container_name" psql -U poliredi_owner -d poliredi \
  --no-psqlrc --set=ON_ERROR_STOP=1 --set="nonce=$nonce" --file=- <<'SQL'
BEGIN;
SET TIME ZONE 'America/Santiago';
CREATE TABLE public.display001_ephemeral_guard (nonce text PRIMARY KEY);
INSERT INTO public.display001_ephemeral_guard VALUES (:'nonce');
GRANT SELECT ON public.display001_ephemeral_guard TO poliredi_app;

-- Caso 1: reserva con datos personales que nunca deben salir por el endpoint.
INSERT INTO reservations (policy_id, user_id, resource_id, start_time, end_time,
                          duration_minutes, reservation_mode_snapshot, status)
SELECT p.id, u.id, r.id,
       (CURRENT_DATE + time '09:00') AT TIME ZONE 'America/Santiago',
       (CURRENT_DATE + time '10:00') AT TIME ZONE 'America/Santiago',
       60, 'RESERVABLE', 'CONFIRMED'
FROM reservation_policies p
CROSS JOIN users u
CROSS JOIN resources r
WHERE p.is_published AND p.effective_from <= CURRENT_TIMESTAMP
  AND (p.effective_to IS NULL OR p.effective_to > CURRENT_TIMESTAMP)
  AND u.email = 'usuario@poliredi.local'
  AND r.name = 'Cancha 1, Centro Deportivo';

-- Caso 2: bloqueo con razón privada que no debe devolverse.
INSERT INTO availability_blocks (resource_id, created_by_user_id, block_type, reason,
                                 start_time, end_time, is_active)
SELECT r.id, u.id, 'MAINTENANCE', 'razon_privada_display001',
       (CURRENT_DATE + time '12:00') AT TIME ZONE 'America/Santiago',
       (CURRENT_DATE + time '13:00') AT TIME ZONE 'America/Santiago', true
FROM resources r CROSS JOIN users u
WHERE r.name = 'Cancha 2, Centro Deportivo'
  AND u.email = 'admin@poliredi.local';

INSERT INTO institutional_units (name, code, unit_type)
VALUES ('Unidad de prueba DISPLAY-001', 'DISPLAY001', 'SPORTS_UNIT');

-- Caso 3: clase institucional; título libre confidencial.
INSERT INTO institutional_activities
  (unit_id, resource_id, activity_type, title, status, created_by_user_id)
SELECT unit.id, r.id, 'ACADEMIC_CLASS', 'titulo_privado_display001',
       'SCHEDULED', u.id
FROM institutional_units unit CROSS JOIN resources r CROSS JOIN users u
WHERE unit.code = 'DISPLAY001'
  AND r.name = 'Cancha 1, Centro Deportivo'
  AND u.email = 'admin@poliredi.local';
INSERT INTO institutional_activity_schedules
  (activity_id, schedule_type, specific_date, start_time, end_time)
SELECT a.id, 'SINGLE', CURRENT_DATE, time '10:00', time '11:00'
FROM institutional_activities a WHERE a.title = 'titulo_privado_display001';

-- Caso 4: taller deportivo de prueba.
INSERT INTO institutional_activities
  (unit_id, resource_id, activity_type, title, status, created_by_user_id,
   requires_enrollment, capacity)
SELECT unit.id, r.id, 'WORKSHOP', 'taller_privado_display001',
       'SCHEDULED', u.id, true, 20
FROM institutional_units unit CROSS JOIN resources r CROSS JOIN users u
WHERE unit.code = 'DISPLAY001'
  AND r.name = 'Cancha 2, Centro Deportivo'
  AND u.email = 'admin@poliredi.local';
INSERT INTO institutional_activity_schedules
  (activity_id, schedule_type, specific_date, start_time, end_time)
SELECT a.id, 'SINGLE', CURRENT_DATE, time '14:00', time '15:00'
FROM institutional_activities a WHERE a.title = 'taller_privado_display001';


INSERT INTO resources
    (venue_id, name, type, reservation_mode, capacity, is_active)
SELECT id, 'T2C Instalacion vacia', 'Test', 'RESERVABLE', 20, true
FROM venues WHERE is_active ORDER BY id LIMIT 1;

INSERT INTO resources
    (venue_id, name, type, reservation_mode, capacity, is_active)
SELECT id, 'T2C Administrativa', 'Test', 'ADMIN_ONLY', 20, true
FROM venues WHERE is_active ORDER BY id LIMIT 1;

INSERT INTO resources
    (venue_id, name, type, reservation_mode, capacity, is_active)
SELECT id, 'T2C Inactiva', 'Test', 'RESERVABLE', 20, false
FROM venues WHERE is_active ORDER BY id LIMIT 1;

INSERT INTO venues (name, is_active)
VALUES ('T2C Sede inactiva', false);

INSERT INTO resources
    (venue_id, name, type, reservation_mode, capacity, is_active)
SELECT id, 'T2C Recurso sede inactiva', 'Test',
       'RESERVABLE', 20, true
FROM venues WHERE name = 'T2C Sede inactiva';

INSERT INTO users (email, full_name, rut, is_blocked)
VALUES (
    'display001-turbo@poliredi.local',
    'Usuario sintetico T2C',
    '22222222-2',
    false
);

INSERT INTO reservation_policy_resources (policy_id, resource_id)
SELECT p.id, r.id
FROM reservation_policies p CROSS JOIN resources r
WHERE p.is_published
  AND p.effective_from <= CURRENT_TIMESTAMP
  AND (p.effective_to IS NULL OR p.effective_to > CURRENT_TIMESTAMP)
  AND r.name = 'T2C Instalacion vacia';

INSERT INTO reservation_policy_group_resources
    (policy_id, resource_id, minimum_participants)
SELECT pr.policy_id, pr.resource_id, 2
FROM reservation_policy_resources pr
JOIN resources r ON r.id = pr.resource_id
WHERE r.name = 'T2C Instalacion vacia';

INSERT INTO reservations (
    policy_id, user_id, resource_id,
    start_time, duration_minutes, status,
    join_code_hash, group_capacity_snapshot,
    group_minimum_participants_snapshot
)
SELECT pr.policy_id, u.id, r.id,
       (CURRENT_DATE + 1 + time '15:00')
           AT TIME ZONE 'America/Santiago',
       60, 'PENDING', repeat('a', 64), 20, 2
FROM reservation_policy_resources pr
JOIN resources r ON r.id = pr.resource_id
CROSS JOIN users u
WHERE r.name = 'T2C Instalacion vacia'
  AND u.email = 'display001-turbo@poliredi.local';

INSERT INTO participants (
    reservation_id, user_id, status, is_owner, confirmed_at
)
SELECT id, user_id, 'CONFIRMED', true, CURRENT_TIMESTAMP
FROM reservations
WHERE join_code_hash = repeat('a', 64);

COMMIT;
SQL

# En esta base efímera, el backend solo puede ejecutar consultas.
podman exec "$container_name" psql -U poliredi_owner -d poliredi \
  --no-psqlrc -v ON_ERROR_STOP=1 -c \
  'ALTER ROLE poliredi_app IN DATABASE poliredi SET default_transaction_read_only = on' >/dev/null

mapping="$(podman port "$container_name" 5432/tcp | tail -n 1)"
port="${mapping##*:}"
[[ "$port" =~ ^[0-9]+$ ]] || { echo "Puerto efímero inválido: $port" >&2; exit 1; }

# Test temporal, solamente para ejecutar la comprobación integrada sin dejar cambios.
cat > "$test_file" <<'GO'
//go:build integration

package routes

import (
    "encoding/json"
    "io"
    "os"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
    "time"

    "poli-redi-api/internal/database"
    "poli-redi-api/internal/repositories"
    "github.com/gofiber/fiber/v2"
)

func TestDISPLAY001EphemeralPostgresHTTP(t *testing.T) {
    if strings.TrimSpace(os.Getenv("POLIREDI_DISPLAY001_GUARD")) == "" {
        t.Fatal("Falta guarda efímera DISPLAY-001")
    }
    t.Setenv("DISPLAY001_ENABLED", "true")
    t.Setenv("MVP_SCOPE", "mvp1")
    if err := database.Connect(); err != nil { t.Fatal(err) }
    defer database.Close()

    var nonce, readOnly, version string
    if err := database.DB.QueryRow(`SELECT nonce FROM public.display001_ephemeral_guard`).Scan(&nonce); err != nil { t.Fatal(err) }
    if nonce != os.Getenv("POLIREDI_DISPLAY001_GUARD") { t.Fatal("Guarda de base efímera no coincide") }
    if err := database.DB.QueryRow(`SHOW default_transaction_read_only`).Scan(&readOnly); err != nil { t.Fatal(err) }
    if readOnly != "on" { t.Fatalf("Conexión no es de solo lectura: %s", readOnly) }
    if err := database.DB.QueryRow(`SHOW server_version_num`).Scan(&version); err != nil { t.Fatal(err) }
    if !strings.HasPrefix(version, "16") { t.Fatalf("PostgreSQL no es versión 16: %s", version) }

    app := fiber.New()
    RegisterRoutes(app)
    req := httptest.NewRequest(http.MethodGet, "/api/public/schedule", nil)
    resp, err := app.Test(req, int((10*time.Second)/time.Millisecond))
    if err != nil { t.Fatal(err) }
    defer resp.Body.Close()
    body, err := io.ReadAll(resp.Body)
    if err != nil { t.Fatal(err) }
    if resp.StatusCode != 200 { t.Fatalf("HTTP %d: %s", resp.StatusCode, body) }

    var data struct {
        Date string `json:"date"`
        TimeZone string `json:"timeZone"`
        Entries []struct {
            ResourceID int `json:"resourceId"`
            ResourceName string `json:"resourceName"`
            Kind string `json:"kind"`
            Label string `json:"label"`
            DurationMinutes int `json:"durationMinutes"`
        } `json:"entries"`
    }
    if err := json.Unmarshal(body, &data); err != nil { t.Fatal(err) }
    if data.TimeZone != "America/Santiago" || len(data.Entries) != 4 {
        t.Fatalf("Cronograma inesperado, timezone=%s, filas=%d: %s", data.TimeZone, len(data.Entries), body)
    }
    counts := map[string]int{}
    labels := map[string]int{}
    for _, row := range data.Entries {
        counts[row.Kind]++
        labels[row.Label]++
        if row.ResourceID <= 0 || row.DurationMinutes <= 0 || row.ResourceName == "" {
            t.Fatalf("Fila incompleta: %+v", row)
        }
    }
    if counts["reservation"] != 1 || counts["blocked"] != 1 || counts["institutional"] != 2 || labels["Taller deportivo"] != 1 {
        t.Fatalf("Categorías incorrectas: %+v / %+v", counts, labels)
    }
    for _, forbidden := range []string{
        "userId", "userEmail", "userRut", "userFullName", "reservationId", "availabilityKey", "joinCode", "title",
        "usuario@poliredi.local", "Usuario Prueba", "12345678-5", "razon_privada_display001", "titulo_privado_display001", "taller_privado_display001",
    } {
        if strings.Contains(string(body), forbidden) { t.Fatalf("Fuga de campo o dato %q", forbidden) }
    }
    if resp.Header.Get("Cache-Control") != "no-store" { t.Fatal("Falta Cache-Control no-store") }

    loc, err := time.LoadLocation("America/Santiago")
    if err != nil { t.Fatal(err) }

    tomorrow := time.Now().In(loc).AddDate(0, 0, 1).Format("2006-01-02")
    nextReq := httptest.NewRequest(http.MethodGet,
        "/api/public/schedule?date="+tomorrow, nil)
    nextResp, err := app.Test(nextReq, 10000)
    if err != nil { t.Fatal(err) }
    defer nextResp.Body.Close()

    nextBody, err := io.ReadAll(nextResp.Body)
    if err != nil { t.Fatal(err) }

    var nextData struct { Date string `json:"date"` }
    if nextResp.StatusCode != 200 ||
       json.Unmarshal(nextBody, &nextData) != nil ||
       nextData.Date != tomorrow {
        t.Fatalf("Fecha futura inválida: HTTP %d, %s",
            nextResp.StatusCode, nextBody)
    }

    invalidReq := httptest.NewRequest(http.MethodGet,
        "/api/public/schedule?date=1900-01-01", nil)
    invalidResp, err := app.Test(invalidReq, 10000)
    if err != nil { t.Fatal(err) }
    defer invalidResp.Body.Close()

    if invalidResp.StatusCode != 400 {
        t.Fatalf("Fecha fuera de rango: HTTP %d",
            invalidResp.StatusCode)
    }


    var catalog struct {
        Resources []struct {
            ID int `json:"resourceId"`
            Name string `json:"resourceName"`
        } `json:"resources"`
    }

    if err := json.Unmarshal(body, &catalog); err != nil {
        t.Fatal(err)
    }

    names := map[string]bool{}
    for _, resource := range catalog.Resources {
        names[resource.Name] = true
    }

    if !names["T2C Instalacion vacia"] {
        t.Fatal("No aparece instalacion sin ocupaciones")
    }

    for _, forbidden := range []string{
        "T2C Administrativa",
        "T2C Inactiva",
        "T2C Recurso sede inactiva",
    } {
        if names[forbidden] {
            t.Fatalf("Catalogo publico incorrecto: %s", forbidden)
        }
    }

    t.Log("T2C-CATALOG-PASS")

    var reservationID int
    var start, deadline time.Time

    err = database.DB.QueryRow(`
        SELECT r.id, r.start_time,
               r.start_time - make_interval(
                   mins => p.confirmation_deadline_minutes
               )
        FROM reservations r
        JOIN reservation_policies p ON p.id = r.policy_id
        WHERE r.join_code_hash = repeat('a', 64)
    `).Scan(&reservationID, &start, &deadline)

    if err != nil {
        t.Fatal(err)
    }

    cases := []struct {
        name string
        instant time.Time
        expected bool
    }{
        {"antes", deadline.Add(-time.Millisecond), true},
        {"limite exacto", deadline, true},
        {"despues", deadline.Add(time.Millisecond), false},
    }

    for _, tc := range cases {
        items, err := repositories.GetPublicActiveReservationsForAvailability(
            start.Add(-time.Hour),
            start.Add(time.Hour),
            tc.instant,
        )
        if err != nil {
            t.Fatal(err)
        }

        found := false
        for _, item := range items {
            if item.ID == reservationID {
                found = true
            }
        }

        if found != tc.expected {
            t.Fatalf("Caducidad incorrecta: %s", tc.name)
        }

        t.Logf("T2C-DEADLINE-PASS: %s", tc.name)
    }

    var status string
    err = database.DB.QueryRow(
        "SELECT status FROM reservations WHERE id = $1",
        reservationID,
    ).Scan(&status)

    if err != nil || status != "PENDING" {
        t.Fatal("La consulta altero el estado persistente")
    }

    t.Log("T2C-READONLY-PASS")
    t.Log("DISPLAY001-PG16-DATE-NAVIGATION-PASS")
    t.Log("DISPLAY001-PG16-HTTP-PRIVACY-READONLY-PASS")

    t.Setenv("DISPLAY001_ENABLED", "")
    disabled := fiber.New()
    RegisterRoutes(disabled)
    disabledResp, err := disabled.Test(httptest.NewRequest(http.MethodGet, "/api/public/schedule", nil))
    if err != nil { t.Fatal(err) }
    defer disabledResp.Body.Close()
    if disabledResp.StatusCode != http.StatusNotFound && disabledResp.StatusCode != http.StatusUnauthorized { t.Fatalf("Sin flag: HTTP %d", disabledResp.StatusCode) }
}
GO

echo '=== DISPLAY-001: ejecutar HTTP in-process contra PG16 exclusivo y read-only ==='
(
  cd "$repo/backend"
  env -u PGHOST -u PGPORT -u PGUSER -u PGPASSWORD -u PGDATABASE \
    POLIREDI_DISPLAY001_GUARD="$nonce" \
    DATABASE_URL="postgres://poliredi_app:${app_password}@127.0.0.1:${port}/poliredi?sslmode=disable" \
    APP_TIMEZONE=America/Santiago \
    MVP_SCOPE=mvp1 \
    DISPLAY001_ENABLED=true \
    DEV_AUTH_ENABLED=true \
    go test -tags=integration ./internal/routes \
      -run '^TestDISPLAY001EphemeralPostgresHTTP$' -count=1 -timeout=120s -v
)


echo '=== HOUSEKEEPING: habilitar escrituras solo en laboratorio ==='

podman exec "$container_name" psql \
  -U poliredi_owner -d poliredi \
  -v ON_ERROR_STOP=1 \
  -c 'ALTER ROLE poliredi_app IN DATABASE poliredi RESET default_transaction_read_only'

(
  cd "$repo/backend"

  POLIREDI_DISPLAY001_GUARD="$nonce" \
  DATABASE_URL="postgres://poliredi_app:${app_password}@127.0.0.1:${port}/poliredi?sslmode=disable" \
  APP_TIMEZONE=America/Santiago \
  MVP_SCOPE=mvp3 \
  go test -tags=integration ./cmd/reservationhousekeeping \
    -run '^TestHousekeepingEphemeral$' -count=1 -v
)

echo 'POLIREDI-DISPLAY001-PG16-EPHEMERAL-PRIVACY-PASS'
echo 'El contenedor, volumen y archivo de prueba temporales se eliminan al salir.'
