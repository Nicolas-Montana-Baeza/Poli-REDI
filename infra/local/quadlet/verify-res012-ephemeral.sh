#!/usr/bin/env bash
set -Eeuo pipefail

case "${1:-}" in
    frequency|concurrency|historical|http|boundary|qa001-cancel|qa001-create|qa001-rules) ;;
    *)
        echo "Uso: $0 {frequency|concurrency|historical|http|boundary}" >&2
        exit 2
        ;;
esac

case_name="$1"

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



echo "=== RES-012: PostgreSQL 16 exclusivo ==="

sql_scalar() {
    podman exec "${container_name}" \
        psql --username=poliredi_owner \
             --dbname=poliredi \
             --no-psqlrc \
             --set=ON_ERROR_STOP=1 \
             --tuples-only --no-align \
             --command="$1"
}

version="$(sql_scalar "SELECT current_setting('server_version_num')::integer")"

if ((version < 160000 || version >= 170000)); then
    echo "ERROR: PostgreSQL no es version 16" >&2
    exit 1
fi

nonce="$(generate_secret)"
test -n "${nonce}"

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
         --dbname=poliredi \
         --no-psqlrc \
         --set=ON_ERROR_STOP=1 \
         --set="nonce=${nonce}" \
         --file=- <<'SQL'
BEGIN;

CREATE TABLE public.res012_ephemeral_test_guard (
    nonce text PRIMARY KEY
);

INSERT INTO public.res012_ephemeral_test_guard(nonce)
VALUES (:'nonce');

GRANT SELECT ON public.res012_ephemeral_test_guard
TO poliredi_app;

INSERT INTO public.users
    (email, full_name, rut, is_admin, is_blocked)
SELECT v.email, v.full_name, NULL, true, false
FROM (VALUES
    ('res012-frequency-a@example.invalid', 'RES012 Frecuencia A'),
    ('res012-frequency-b@example.invalid', 'RES012 Frecuencia B'),
    ('res012-race@example.invalid', 'RES012 Concurrencia'),
    ('res012-history@example.invalid', 'RES012 Historia'),
    ('res012-http@example.invalid', 'RES012 HTTP')
) AS v(email, full_name)
WHERE NOT EXISTS (
    SELECT 1 FROM public.users u WHERE u.email = v.email
);

COMMIT;
SQL

test "$(sql_scalar \
    'SELECT nonce FROM public.res012_ephemeral_test_guard')" = "${nonce}"

group_resource() {
    sql_scalar "
        WITH current_policy AS (
            SELECT id
            FROM public.reservation_policies
            WHERE is_published = true
              AND effective_from <= CURRENT_TIMESTAMP
              AND (effective_to IS NULL
                   OR effective_to > CURRENT_TIMESTAMP)
            ORDER BY effective_from DESC, id DESC
            LIMIT 1
        )
        SELECT g.resource_id
        FROM current_policy p
        JOIN public.reservation_policy_group_resources g
          ON g.policy_id = p.id
        JOIN public.reservation_policy_resources pr
          ON pr.policy_id = p.id
         AND pr.resource_id = g.resource_id
        JOIN public.resources r
          ON r.id = g.resource_id
        WHERE r.reservation_mode = 'RESERVABLE'
          AND r.is_active = true
          AND g.minimum_participants >= 2
        ORDER BY g.resource_id
        LIMIT 1
    "
}

resource_id="$(group_resource)"

if [[ -z "${resource_id}" ]]; then
    echo "=== Preparando politica grupal con prueba existente ==="
    (
        cd "${repository_root}/backend"
        POLIREDI_3C_ISOLATED=1 \
        DATABASE_URL="${database_url}" \
        APP_TIMEZONE=America/Santiago \
        MVP_SCOPE=mvp3 \
            go test -tags=integration ./internal/services \
                -run '^TestPublishPolicyGroupResourcesPostgresIntegration$' \
                -count=1 -v
    )
    resource_id="$(group_resource)"
fi

if [[ -z "${resource_id}" ]]; then
    echo "ERROR: no hay recurso grupal elegible en la politica vigente" >&2
    exit 1
fi

user_a="$(sql_scalar \
    "SELECT id FROM public.users WHERE email='res012-frequency-a@example.invalid'")"
user_b="$(sql_scalar \
    "SELECT id FROM public.users WHERE email='res012-frequency-b@example.invalid'")"
race_user="$(sql_scalar \
    "SELECT id FROM public.users WHERE email='res012-race@example.invalid'")"

for value in "${resource_id}" "${user_a}" "${user_b}" "${race_user}"; do
    if [[ ! "${value}" =~ ^[0-9]+$ ]] || ((value <= 0)); then
        echo "ERROR: fixture RES-012 invalido" >&2
        exit 1
    fi
done

if [[ "${case_name}" == "qa001-rules" ]]; then
    podman exec "${container_name}"         psql --username=poliredi_owner              --dbname=poliredi              --no-psqlrc --set=ON_ERROR_STOP=1              --command="
                INSERT INTO users (
                    email, full_name, rut, is_admin, is_blocked
                )
                VALUES (
                    'qa001.sinrut@example.invalid',
                    'QA001 Sin RUT',
                    NULL, false, false
                );
             "
fi

case "${case_name}" in
    frequency)
        package="./internal/services"
        test_name="TestRES012FrequencyPostgresIntegration"
        ;;
    concurrency)
        package="./internal/services"
        test_name="TestRES012ConcurrentFrequencyPostgresIntegration"
        ;;
    boundary)
        package="./internal/services"
        test_name="TestRES012FrequencyDayBoundaryPostgresIntegration"
        ;;
    historical)
        package="./internal/services"
        test_name="TestRES012HistoricalFrequencyPostgresIntegration"
        ;;
    qa001-cancel)
        package="./internal/services"
        test_name="TestQA001CancelAuthorizationPostgresIntegration"
        ;;
    qa001-create)
        package="./internal/services"
        test_name="TestQA001CreateGuardsPostgresIntegration"
        ;;
    qa001-rules)
        package="./internal/services"
        test_name="TestQA001EligibilityPostgresIntegration"
        ;;
    http)
        package="./internal/handlers"
        test_name="TestRES012AuthenticatedHTTPPostgresIntegration"
        ;;
esac

echo "=== Ejecutando ${test_name} ==="

(
    cd "${repository_root}/backend"

    POLIREDI_3C_ISOLATED=1 \
    POLIREDI_RES012_EPHEMERAL=1 \
    RES012_EPHEMERAL_GUARD="${nonce}" \
    RES012_USER_A_ID="${user_a}" \
    RES012_USER_B_ID="${user_b}" \
    RES012_RACE_USER_ID="${race_user}" \
    RES012_RACE_RESOURCE_ID="${resource_id}" \
    DATABASE_URL="${database_url}" \
    APP_TIMEZONE=America/Santiago \
    MVP_SCOPE=mvp3 \
        go test -tags=integration \
            "${package}" \
            -run "^${test_name}$" \
            -count=1 -timeout=120s -v
)

if [[ "${case_name}" == "qa001-rules" ]]; then
    echo "=== QA-001: disponibilidad institucional ==="
    (
        cd "${repository_root}/backend"
        POLIREDI_3C_ISOLATED=1         POLIREDI_INTEGRATION=1         DATABASE_URL="${database_url}"         APP_TIMEZONE=America/Santiago         MVP_SCOPE=mvp3             go test ./internal/services                 -run '^TestInstitutionalAvailabilityIntegration$'                 -count=1 -timeout=120s -v
    )
fi

echo "RES012-PG16-${case_name}-PASS"
