#!/usr/bin/env bash
set -Eeuo pipefail

readonly script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
readonly repository_root="$(cd -- "${script_dir}/../../.." && pwd)"
readonly container_name="poliredi-mvp3-policy-${UID}-$$"
readonly volume_name="poliredi-mvp3-policy-${UID}-$$"
readonly postgres_image="docker.io/library/postgres:16-alpine"

runtime_dir="$(mktemp -d "${TMPDIR:-/tmp}/poliredi-mvp3-policy-init.XXXXXX")"
readonly frontend_runtime_dir="${runtime_dir}/frontend"
owner_password=""
app_password=""

# mktemp crea el directorio con modo 0700. El proceso postgres del contenedor
# necesita atravesarlo para leer los scripts montados como solo lectura. Los
# archivos no contienen secretos y se mantienen en 0644; las contrasenas se
# entregan exclusivamente mediante variables de entorno.
chmod 0755 "${runtime_dir}"

require_command() {
    if ! command -v "$1" >/dev/null 2>&1; then
        printf 'Falta el comando requerido: %s\n' "$1" >&2
        exit 1
    fi
}

generate_secret() {
    if command -v openssl >/dev/null 2>&1; then
        openssl rand -hex 24
        return
    fi

    od -An -N24 -tx1 /dev/urandom | tr -d ' \n'
}

container_exists() {
    podman container exists "${container_name}" 2>/dev/null
}

cleanup() {
    local exit_code=$?

    trap - EXIT INT TERM

    if ((exit_code != 0)) && container_exists; then
        printf '\n=== Logs PostgreSQL efimero ===\n' >&2
        podman logs "${container_name}" >&2 || true
    fi

    podman rm --force "${container_name}" >/dev/null 2>&1 || true
    podman volume rm "${volume_name}" >/dev/null 2>&1 || true

    if [[ -n "${runtime_dir}" && -d "${runtime_dir}" ]]; then
        rm -rf -- "${runtime_dir}"
    fi

    exit "${exit_code}"
}

install_init_file() {
    local source_path=$1
    local target_name=$2

    install -m 0644 \
        "${repository_root}/${source_path}" \
        "${runtime_dir}/${target_name}"
}

wait_until_healthy() {
    local attempt health state

    for attempt in $(seq 1 90); do
        health="$(
            podman inspect \
                --format '{{if .State.Health}}{{.State.Health.Status}}{{end}}' \
                "${container_name}" 2>/dev/null || true
        )"

        if [[ "${health}" == "healthy" ]]; then
            return
        fi

        state="$(
            podman inspect \
                --format '{{.State.Status}}' \
                "${container_name}" 2>/dev/null || true
        )"

        if [[ "${state}" == "exited" || "${state}" == "stopped" ]]; then
            printf 'PostgreSQL efimero termino antes de quedar saludable.\n' >&2
            return 1
        fi

        sleep 2
    done

    printf 'PostgreSQL efimero no quedo saludable dentro del plazo.\n' >&2
    return 1
}

wait_until_initialized() {
    local attempt state initialization_log query_result

    for attempt in $(seq 1 90); do
        initialization_log="$(podman logs "${container_name}" 2>&1 || true)"

        if [[ "${initialization_log}" == *'PostgreSQL init process complete; ready for start up.'* ]]; then
            query_result="$(
                podman exec "${container_name}" \
                    psql \
                        --username=poliredi_owner \
                        --dbname=poliredi \
                        --no-psqlrc \
                        --tuples-only \
                        --no-align \
                        --command='SELECT 1' \
                    2>/dev/null || true
            )"

            if [[ "${query_result}" == "1" ]]; then
                return
            fi
        fi

        state="$(
            podman inspect \
                --format '{{.State.Status}}' \
                "${container_name}" 2>/dev/null || true
        )"

        if [[ "${state}" == "exited" || "${state}" == "stopped" ]]; then
            printf 'PostgreSQL efimero termino durante la inicializacion.\n' >&2
            return 1
        fi

        sleep 2
    done

    printf 'PostgreSQL efimero no completo las migraciones dentro del plazo.\n' >&2
    return 1
}

trap cleanup EXIT INT TERM

for command_name in podman go node npm install mktemp mkdir seq tar; do
    require_command "${command_name}"
done

if [[ "$(podman info --format '{{.Host.CgroupsVersion}}')" != "v2" ]]; then
    printf 'La verificacion requiere Podman rootless con cgroup v2.\n' >&2
    exit 1
fi

owner_password="$(generate_secret)"
app_password="$(generate_secret)"

install_init_file \
    'database/postgres/bootstrap/PG16_0000_local_role.sql' \
    '000_local_role.sql'
install_init_file \
    'database/postgres/migrations/PG16_0001_mvp1_baseline.sql' \
    '010_mvp1_baseline.sql'
install_init_file \
    'database/postgres/migrations/PG16_0002_mvp1_indexes.sql' \
    '020_mvp1_indexes.sql'
install_init_file \
    'database/postgres/migrations/PG16_0003_mvp1_invariants.sql' \
    '030_mvp1_invariants.sql'
install_init_file \
    'database/postgres/seed/PG16_seed_mvp1.sql' \
    '040_mvp1_seed.sql'
install_init_file \
    'database/postgres/migrations/PG16_0004_mvp2_group_participants.sql' \
    '050_mvp2_group_participants.sql'
install_init_file \
    'database/postgres/migrations/PG16_0005_mvp2_institutional_scheduling.sql' \
    '060_mvp2_institutional_scheduling.sql'
install_init_file \
    'database/postgres/migrations/PG16_0006_mvp2_institutional_availability.sql' \
    '070_mvp2_institutional_availability.sql'
install_init_file \
    'database/postgres/migrations/PG16_0007_mvp2_schedule_exceptions.sql' \
    '080_mvp2_schedule_exceptions.sql'
install_init_file \
    'database/postgres/migrations/PG16_0008_mvp2_schedule_exception_availability.sql' \
    '090_mvp2_schedule_exception_availability.sql'
install_init_file \
    'database/postgres/migrations/PG16_0009_full_notifications.sql' \
    '100_full_notifications.sql'
install_init_file \
    'database/postgres/migrations/PG16_0010_mvp2_group_resource_rules.sql' \
    '110_mvp2_group_resource_rules.sql'
install_init_file \
    'database/postgres/migrations/PG16_0011_mvp3_reservation_venue_guard.sql' \
    '120_mvp3_reservation_venue_guard.sql'
install_init_file \
    'database/postgres/migrations/PG16_0012_mvp3_availability_block_overlap.sql' \
    '130_mvp3_availability_block_overlap.sql'
install_init_file \
    'database/postgres/migrations/PG16_0013_mvp3_occurrence_revisions.sql' \
    '140_mvp3_occurrence_revisions.sql'
install_init_file \
    'database/postgres/migrations/PG16_0014_mvp3_user_access_audit.sql' \
    '150_mvp3_user_access_audit.sql'
install_init_file \
    'database/postgres/migrations/PG16_0015_mvp3_user_role_audit.sql' \
    '160_mvp3_user_role_audit.sql'

install_init_file \
    'database/postgres/migrations/PG16_0016_sec006_identity_link_audit.sql' \
    '170_sec006_identity_link_audit.sql'

install_init_file \
    'database/postgres/migrations/PG16_0017_sec006_link_approvals.sql' \
    '180_sec006_link_approvals.sql'

install_init_file \
    'database/postgres/migrations/PG16_0018_sec006_identity_write_guard.sql' \
    '190_sec006_identity_write_guard.sql'

printf '=== Creando PostgreSQL 16 efimero ===\n'
podman volume create "${volume_name}" >/dev/null

podman run --detach \
    --name "${container_name}" \
    --volume "${volume_name}:/var/lib/postgresql/data" \
    --volume "${runtime_dir}:/docker-entrypoint-initdb.d:ro,Z" \
    --publish '127.0.0.1::5432' \
    --env 'POSTGRES_DB=poliredi' \
    --env 'POSTGRES_USER=poliredi_owner' \
    --env "POSTGRES_PASSWORD=${owner_password}" \
    --env "POSTGRES_APP_PASSWORD=${app_password}" \
    --env 'TZ=America/Santiago' \
    --env 'PGTZ=America/Santiago' \
    --health-cmd \
        'pg_isready --username=poliredi_owner --dbname=poliredi' \
    --health-interval 2s \
    --health-timeout 5s \
    --health-retries 60 \
    --health-start-period 5s \
    "${postgres_image}" >/dev/null

wait_until_healthy
wait_until_initialized

port_mapping="$(podman port "${container_name}" 5432/tcp | tail -n 1)"
host_port="${port_mapping##*:}"

if [[ ! "${host_port}" =~ ^[0-9]+$ ]]; then
    printf 'No se pudo determinar el puerto efimero de PostgreSQL.\n' >&2
    exit 1
fi

readonly database_url="postgres://poliredi_app:${app_password}@127.0.0.1:${host_port}/poliredi?sslmode=disable"


printf '=== Verificando esquema PostgreSQL MVP2 de base ===\n'
podman exec -i "${container_name}" \
    psql \
        --username=poliredi_owner \
        --dbname=poliredi \
        --no-psqlrc \
        --set=ON_ERROR_STOP=1 \
        --file=- \
    <"${repository_root}/database/postgres/check/PG16_verify_mvp2.sql"

printf '=== SEC-006 S5A: verificando auditoria ===\n'

podman exec -i "${container_name}" \
    psql \
        --username=poliredi_owner \
        --dbname=poliredi \
        --no-psqlrc \
        --set=ON_ERROR_STOP=1 \
        --file=- \
    <"${repository_root}/database/postgres/check/PG16_verify_sec006_identity_audit.sql"

printf '=== SEC-006 S5B: verificando aprobaciones ===\n'

podman exec -i "${container_name}" \
    psql \
        --username=poliredi_owner \
        --dbname=poliredi \
        --no-psqlrc \
        --set=ON_ERROR_STOP=1 \
        --file=- \
    <"${repository_root}/database/postgres/check/PG16_verify_sec006_link_approvals.sql"

printf '=== SEC-006 S5D1: permisos de identidad ===\n'
podman exec -i "${container_name}" \
    psql \
        --username=poliredi_owner \
        --dbname=poliredi \
        --no-psqlrc \
        --set=ON_ERROR_STOP=1 \
        --file=- \
    <"${repository_root}/database/postgres/check/PG16_verify_sec006_identity_guard.sql"

printf '=== Integracion de politicas grupales 3C ===\n'
(
    cd "${repository_root}/backend"

    POLIREDI_3C_ISOLATED=1 \
    DATABASE_URL="${database_url}" \
    APP_TIMEZONE='America/Santiago' \
    MVP_SCOPE='mvp3' \
        go test \
            -tags=integration \
            ./internal/services \
            -run '^(TestPublishPolicyGroupResourcesPostgresIntegration|TestConcurrentPolicyPublishPostgresIntegration)$' \
            -count=1 \
            -v
)


echo "=== Integracion de sedes 3D.2C ==="
(
    cd "${repository_root}/backend"

    POLIREDI_3C_ISOLATED=1 \
    DATABASE_URL="${database_url}" \
        go test \
            -tags integration \
            -run '^Test(VenueAdministration|ResourceCreation|ResourceConfiguration|ResourceFilters|ReservationVenueGuard|ReservationHistory|ReservationVenueConcurrency)PostgresIntegration$' \
            -count=1 \
            -v ./internal/repositories
) || exit 1

printf '\n=== Integracion bloqueos administrativos 4A ===\n'
(
    cd "${repository_root}/backend"
    POLIREDI_3C_ISOLATED=1 \
    DATABASE_URL="${database_url}" \
    MVP_SCOPE='mvp3' \
        go test -tags=integration ./internal/repositories \
        -run '^TestAdminAvailabilityBlocksPostgresIntegration$' \
        -count=1 -v
)

printf '\n=== Integracion calendario de bloqueos 4B ===\n'
(
    cd "${repository_root}/backend"
    POLIREDI_3C_ISOLATED=1 \
    DATABASE_URL="${database_url}" \
    APP_TIMEZONE='America/Santiago' \
    MVP_SCOPE='mvp3' \
        go test -tags=integration ./internal/services \
        -run '^TestAdminBlockCalendarIntegration$' \
        -count=1 -v
)


printf '\n=== SEC-006 S3: identidad estable PostgreSQL 16 ===\n'
(
    cd "${repository_root}/backend"

    POLIREDI_3C_ISOLATED=1 \
    POLIREDI_SEC006_EPHEMERAL=1 \
    DATABASE_URL="${database_url}" \
        go test \
            -tags=integration \
            ./internal/repositories \
            -run '^TestSEC006EntraIdentityPostgresIntegration$' \
            -count=1 -v
)


printf '\n=== SEC-006 S5C: fixtures del propietario ===\n'

podman exec -i "${container_name}" \
    psql \
        --username=poliredi_owner \
        --dbname=poliredi \
        --no-psqlrc \
        --set=ON_ERROR_STOP=1 \
        --file=- \
    <"${repository_root}/database/postgres/check/PG16_seed_sec006_s5c.sql"

printf '\n=== SEC-006 S5C: vinculacion transaccional ===\n'

(
    cd "${repository_root}/backend"

    POLIREDI_3C_ISOLATED=1 \
    POLIREDI_SEC006_EPHEMERAL=1 \
    POLIREDI_SEC006_S5C_FIXTURE=1 \
    DATABASE_URL="${database_url}" \
        go test \
            -tags=integration \
            ./internal/repositories \
            -run '^TestSEC006HistoricalLinkPostgresIntegration$' \
            -count=1 -v
)


printf '\n=== SEC-006 S5D2: separacion de roles ===\n'

podman exec -i "${container_name}" \
    psql \
        --username=poliredi_owner \
        --dbname=poliredi \
        --no-psqlrc \
        --set=ON_ERROR_STOP=1 \
        --file=- \
    <"${repository_root}/database/postgres/migrations/PG16_0019_sec006_operator_role.sql"

podman exec -i "${container_name}" \
    psql \
        --username=poliredi_owner \
        --dbname=poliredi \
        --no-psqlrc \
        --set=ON_ERROR_STOP=1 \
        --file=- \
    <"${repository_root}/database/postgres/check/PG16_verify_sec006_operator_role.sql"


printf '\n=== SEC-006 S5D3: privilegios de altas ===\n'

podman exec -i "${container_name}" \
    psql \
        --username=poliredi_owner \
        --dbname=poliredi \
        --no-psqlrc \
        --set=ON_ERROR_STOP=1 \
        --file=- \
    <"${repository_root}/database/postgres/migrations/PG16_0020_sec006_user_insert_privileges.sql"

podman exec -i "${container_name}" \
    psql \
        --username=poliredi_owner \
        --dbname=poliredi \
        --no-psqlrc \
        --set=ON_ERROR_STOP=1 \
        --file=- \
    <"${repository_root}/database/postgres/check/PG16_verify_sec006_user_insert_privileges.sql"


printf '\n=== SEC-006 S5D4A: restricciones UPDATE ===\n'

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
    --dbname=poliredi --no-psqlrc \
    --set=ON_ERROR_STOP=1 --file=- \
    <"${repository_root}/database/postgres/migrations/PG16_0021_sec006_user_update_privileges.sql"

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
    --dbname=poliredi --no-psqlrc \
    --set=ON_ERROR_STOP=1 --file=- \
    <"${repository_root}/database/postgres/check/PG16_verify_sec006_user_update_privileges.sql"

printf '\n=== SEC-006 S5D4A: repositorios con permisos restringidos ===\n'
(
    cd "${repository_root}/backend"

    POLIREDI_3C_ISOLATED=1 \
    POLIREDI_SEC006_EPHEMERAL=1 \
    POLIREDI_SEC006_S5D4A=1 \
    DATABASE_URL="${database_url}" \
        go test -tags=integration ./internal/repositories \
            -run '^TestSEC006UserPrivilegesPostgresIntegration$' \
            -count=1 -v
)


printf '\n=== SEC-006 S5D4B1: operador administrativo ===\n'

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
    --dbname=poliredi --no-psqlrc \
    --set=ON_ERROR_STOP=1 --file=- \
    <"${repository_root}/database/postgres/migrations/PG16_0022_sec006_admin_operator.sql"

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
    --dbname=poliredi --no-psqlrc \
    --set=ON_ERROR_STOP=1 --file=- \
    <"${repository_root}/database/postgres/check/PG16_verify_sec006_admin_operator.sql"

functions_ready="$(
    podman exec "${container_name}" \
        psql --username=poliredi_owner \
        --dbname=poliredi --no-psqlrc \
        --tuples-only --no-align \
        --command="
            SELECT
                to_regprocedure(
                    'public.sec006_change_admin_role(integer,integer,boolean,text)'
                ) IS NOT NULL
                AND
                to_regprocedure(
                    'public.sec006_change_admin_access(integer,integer,boolean,text)'
                ) IS NOT NULL;
        "
)"

if [[ "${functions_ready}" != "t" ]]; then
    printf 'ERROR: funciones administrativas ausentes.\n' >&2
    exit 1
fi

echo "=== SEC-006 S5D4B1: funciones verificadas ==="

printf '\n=== SEC-006 S5D4B1: rechazos administrativos ===\n'

podman exec -i "${container_name}" \
    psql \
        --username=poliredi_owner \
        --dbname=poliredi \
        --no-psqlrc \
        --set=ON_ERROR_STOP=1 \
        --file=- \
    <"${repository_root}/database/postgres/check/PG16_verify_sec006_admin_denials.sql"


printf '\n=== SEC-006 S5D4B2E1: principal aislado ===\n'

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
    --dbname=poliredi --no-psqlrc \
    --set=ON_ERROR_STOP=1 --file=- \
    <"${repository_root}/database/postgres/migrations/PG16_0023_sec006_executor_principal.sql"

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
    --dbname=poliredi --no-psqlrc \
    --set=ON_ERROR_STOP=1 --file=- \
    <"${repository_root}/database/postgres/check/PG16_verify_sec006_executor_principal.sql"

echo "=== SEC-006 S5D4B2E1: PRINCIPAL AISLADO PASS ==="


printf '\n=== SEC-006 S5D4B2E2B: login efimero ===\n'

executor_password="$(generate_secret)"

# Password generado para el contenedor temporal.
# Solo se transmite por stdin a PostgreSQL.
podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
    --dbname=poliredi --no-psqlrc \
    --set=ON_ERROR_STOP=1 --file=- <<SQL
BEGIN;

CREATE ROLE poliredi_admin_executor_login
    LOGIN NOINHERIT
    NOSUPERUSER NOCREATEDB NOCREATEROLE
    NOREPLICATION NOBYPASSRLS
    PASSWORD '${executor_password}';

GRANT poliredi_admin_executor
TO poliredi_admin_executor_login
WITH ADMIN FALSE, INHERIT FALSE, SET TRUE;

GRANT CONNECT ON DATABASE poliredi
TO poliredi_admin_executor_login;

COMMIT;
SQL

printf '\n=== SEC-006 S5D4B2E2B: fixtures ===\n'

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
    --dbname=poliredi --no-psqlrc \
    --set=ON_ERROR_STOP=1 --file=- \
    <"${repository_root}/database/postgres/check/PG16_seed_sec006_executor_integration.sql"

executor_database_url="postgres://poliredi_admin_executor_login:${executor_password}@127.0.0.1:${host_port}/poliredi?sslmode=disable"

printf '\n=== SEC-006 S5D4B2E2B: integracion Go ===\n'

(
    cd "${repository_root}/backend"

    POLIREDI_3C_ISOLATED=1 \
    POLIREDI_SEC006_EPHEMERAL=1 \
    POLIREDI_SEC006_EXECUTOR_EPHEMERAL=1 \
    DATABASE_URL="${database_url}" \
    SEC006_EXECUTOR_DATABASE_URL="${executor_database_url}" \
        go test -tags=integration \
            ./internal/adminexecutor \
            -run '^TestSEC006ExecutorRealPostgresIntegration$' \
            -count=1 -v
)

# Credencial efimera retenida hasta SEC-006 D2C2.

echo "=== SEC-006 S5D4B2E2B: POSTGRESQL REAL PASS ==="

printf '\n=== SEC-006 S5D4B2F1: barrera de arranque ===\n'

(
    cd "${repository_root}/backend"

    POLIREDI_3C_ISOLATED=1 \
    POLIREDI_SEC006_EPHEMERAL=1 \
    DATABASE_URL="${database_url}" \
        go test -tags=integration \
            ./internal/database \
            -run '^TestSEC006AdminStartupBarrierIntegration$' \
            -count=1 -v
)

echo "=== SEC-006 S5D4B2F1: BARRERA DE ARRANQUE PASS ==="


printf '\n=== SEC-006 S5D4B2F2D2B: SQL atomico ===\n'

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
    --dbname=poliredi --no-psqlrc \
    --set=ON_ERROR_STOP=1 --file=- \
    <"${repository_root}/database/postgres/migrations/PG16_0024_sec006_atomic_admin_results.sql"

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
    --dbname=poliredi --no-psqlrc \
    --set=ON_ERROR_STOP=1 --file=- \
    <"${repository_root}/database/postgres/check/PG16_verify_sec006_atomic_admin_results.sql"


printf '\n=== SEC-006 E3B3C7C: propietarios restringidos ===\n'

podman exec -i "${container_name}" \
    psql \
        --username=poliredi_owner \
        --dbname=poliredi \
        --no-psqlrc \
        --set=ON_ERROR_STOP=1 \
        --file=- \
    <"${repository_root}/database/postgres/migrations/PG16_0025_sec006_function_owners.sql"

printf '\n=== SEC-006 E3B3C7C: verificacion de propietarios ===\n'

podman exec -i "${container_name}" \
    psql \
        --username=poliredi_owner \
        --dbname=poliredi \
        --no-psqlrc \
        --set=ON_ERROR_STOP=1 \
        --file=- \
    <"${repository_root}/database/postgres/check/PG16_verify_sec006_function_owners.sql"

printf '\n=== SEC-006 E3B3C7C: identidad post-0025 ===\n'

podman exec -i "${container_name}" \
    psql \
        --username=poliredi_owner \
        --dbname=poliredi \
        --no-psqlrc \
        --set=ON_ERROR_STOP=1 \
        --file=- \
    <"${repository_root}/database/postgres/check/PG16_verify_sec006_operator_role.sql"

echo "=== SEC-006 E3B3C7C: SQL 0025 PASS ==="

echo "=== SEC-006 S5D4B2F2D2B: POSTGRESQL ATOMICO PASS ==="


printf '\n=== SEC-006 S5D4B2F2D2C2: Go atomico real ===\n'

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
    --dbname=poliredi --no-psqlrc \
    --set=ON_ERROR_STOP=1 --file=- \
    <"${repository_root}/database/postgres/check/PG16_seed_sec006_atomic_integration.sql"

(
    cd "${repository_root}/backend"

    POLIREDI_3C_ISOLATED=1 \
    POLIREDI_SEC006_EPHEMERAL=1 \
    POLIREDI_SEC006_EXECUTOR_EPHEMERAL=1 \
    DATABASE_URL="${database_url}" \
    SEC006_EXECUTOR_DATABASE_URL="${executor_database_url}" \
        go test -tags=integration \
            ./internal/adminexecutor \
            -run '^TestSEC006AtomicPostgresIntegration$' \
            -count=1 -v
)

# Credencial efimera retenida hasta SEC-006 C3C.

echo "=== SEC-006 S5D4B2F2D2C2: POSTGRESQL GO PASS ==="


printf '\n=== SEC-006 S5D4B2F2D2C3C: HTTP PostgreSQL ===\n'

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
    --dbname=poliredi --no-psqlrc \
    --set=ON_ERROR_STOP=1 --file=- \
    <"${repository_root}/database/postgres/check/PG16_seed_sec006_private_http_integration.sql"

(
    cd "${repository_root}/backend"

    POLIREDI_3C_ISOLATED=1 \
    POLIREDI_SEC006_EPHEMERAL=1 \
    POLIREDI_SEC006_EXECUTOR_EPHEMERAL=1 \
    DATABASE_URL="${database_url}" \
    SEC006_EXECUTOR_DATABASE_URL="${executor_database_url}" \
        go test -tags=integration \
            ./internal/adminexecutor \
            -run '^TestSEC006PrivateHTTPPostgresEndToEnd$' \
            -count=1 -v
)

# Credencial efimera retenida hasta SEC-006 E2A.

echo "=== SEC-006 S5D4B2F2D2C3C: HTTP POSTGRESQL PASS ==="


printf '\n=== SEC-006 S5D4B2F2E2A: HTTPS local ===\n'

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
    --dbname=poliredi --no-psqlrc \
    --set=ON_ERROR_STOP=1 --file=- \
    <"${repository_root}/database/postgres/check/PG16_seed_sec006_tls_integration.sql"

(
    cd "${repository_root}/backend"

    POLIREDI_3C_ISOLATED=1 \
    POLIREDI_SEC006_EPHEMERAL=1 \
    POLIREDI_SEC006_EXECUTOR_EPHEMERAL=1 \
    DATABASE_URL="${database_url}" \
    SEC006_EXECUTOR_DATABASE_URL="${executor_database_url}" \
        go test -tags=integration \
            ./internal/adminexecutor \
            -run '^TestSEC006PrivateTLSPostgresEndToEnd$' \
            -count=1 -v
)

# Credencial efimera retenida hasta SEC-006 E2B.

echo "=== SEC-006 S5D4B2F2E2A: HTTPS POSTGRESQL PASS ==="


printf '\n=== SEC-006 S5D4B2F2E2B: arranque HTTPS ===\n'

(
    cd "${repository_root}/backend"

    POLIREDI_3C_ISOLATED=1 \
    POLIREDI_SEC006_EPHEMERAL=1 \
    POLIREDI_SEC006_EXECUTOR_EPHEMERAL=1 \
    DATABASE_URL="${database_url}" \
    SEC006_EXECUTOR_DATABASE_URL="${executor_database_url}" \
        go test -tags=integration \
            ./cmd/adminexecutor \
            -run '^TestSEC006ExecutorRealStartupTLS$' \
            -count=1 -v
)

# Credencial efimera retenida hasta SEC-006 E3B2B.

echo "=== SEC-006 S5D4B2F2E2B: STARTUP TLS PASS ==="



# SEC006_E3B2B_TEST_DISCOVERY_GUARD
test_file="${repository_root}/backend/internal/adminexecutor/admin_errors_integration_test.go"

if [[ ! -f "${test_file}" ]]; then
    echo "ERROR SEC-006 E3B2B: falta la prueba Go." >&2
    exit 1
fi

test_listing="$(
    cd "${repository_root}/backend"
    go test -tags=integration \
        -list '^TestSEC006AdminErrorsPostgresEndToEnd$' \
        ./internal/adminexecutor
)"

if ! grep -Fxq 'TestSEC006AdminErrorsPostgresEndToEnd' \
    <<<"${test_listing}"; then
    echo "ERROR SEC-006 E3B2B: Go no reconoce la prueba." >&2
    exit 1
fi

printf '\n=== SEC-006 S5D4B2F2E3B2B: errores SQL reales ===\n'

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
    --dbname=poliredi --no-psqlrc \
    --set=ON_ERROR_STOP=1 --file=- \
    <"${repository_root}/database/postgres/check/PG16_seed_sec006_admin_errors_integration.sql"

(
    cd "${repository_root}/backend"

    POLIREDI_3C_ISOLATED=1 \
    POLIREDI_SEC006_EPHEMERAL=1 \
    POLIREDI_SEC006_EXECUTOR_EPHEMERAL=1 \
    DATABASE_URL="${database_url}" \
    SEC006_EXECUTOR_DATABASE_URL="${executor_database_url}" \
        go test -tags=integration \
            ./internal/adminexecutor \
            -run '^TestSEC006AdminErrorsPostgresEndToEnd$' \
            -count=1 -v
)


echo "=== SEC-006 S5D4B2F2E3B3C3: permisos PostgreSQL ==="

(
    cd "${repository_root}/backend"

    listing="$(
        go test -tags=integration \
            -list '^TestSEC006BridgeStartupPostgresIntegration$' \
            ./internal/database
    )"

    if ! grep -Fxq \
        'TestSEC006BridgeStartupPostgresIntegration' \
        <<<"${listing}"; then
        echo "ERROR: prueba E3B3C3 no registrada" >&2
        exit 1
    fi

    POLIREDI_3C_ISOLATED=1 \
    POLIREDI_SEC006_EPHEMERAL=1 \
    POLIREDI_SEC006_EXECUTOR_EPHEMERAL=1 \
    DATABASE_URL="${database_url}" \
    SEC006_EXECUTOR_DATABASE_URL="${executor_database_url}" \
        go test -tags=integration \
            -run '^TestSEC006BridgeStartupPostgresIntegration$' \
            -count=1 -v \
            ./internal/database
)

echo "=== SEC-006 S5D4B2F2E3B3C3: POSTGRESQL PASS ==="


echo "=== SEC-006 S5D4B2F2E3B3C4: API publica HTTPS PostgreSQL ==="

(
    cd "${repository_root}/backend"

    listing="$(
        go test -tags=integration \
            -list '^TestSEC006PublicBridgePostgresHTTPSEndToEnd$' \
            ./internal/routes
    )"

    if ! grep -Fxq \
        'TestSEC006PublicBridgePostgresHTTPSEndToEnd' \
        <<<"${listing}"; then
        echo "ERROR: prueba E3B3C4 no registrada" >&2
        exit 1
    fi

    POLIREDI_3C_ISOLATED=1 \
    POLIREDI_SEC006_EPHEMERAL=1 \
    POLIREDI_SEC006_EXECUTOR_EPHEMERAL=1 \
    DATABASE_URL="${database_url}" \
    SEC006_EXECUTOR_DATABASE_URL="${executor_database_url}" \
        go test -tags=integration \
            -run '^TestSEC006PublicBridgePostgresHTTPSEndToEnd$' \
            -count=1 -v ./internal/routes
)

echo "=== SEC-006 S5D4B2F2E3B3C4: PUBLIC BRIDGE PASS ==="

unset executor_password executor_database_url

echo "=== SEC-006 S5D4B2F2E3B2B: SQLSTATE HTTPS PASS ==="









printf '\nCIERRE AUTOMATIZADO MVP3 POSTGRESQL 16: PASS\n'
printf 'El contenedor y volumen efimeros se eliminaran ahora.\n'
