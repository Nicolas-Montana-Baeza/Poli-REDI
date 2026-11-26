#!/usr/bin/env bash
set -Eeuo pipefail

readonly script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
readonly repository_root="$(cd -- "${script_dir}/../../.." && pwd)"
readonly container_name="poliredi-rep002-race-${UID}-$$"
readonly volume_name="poliredi-rep002-race-${UID}-$$"
readonly postgres_image="docker.io/library/postgres:16-alpine"

runtime_dir="$(mktemp -d "${TMPDIR:-/tmp}/poliredi-rep002-race-init.XXXXXX")"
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
        podman logs "${container_name}" 2>&1 | tail -n 45 >&2 || true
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




echo "=== REP-002: MIGRACIONES PG16 0019-0028 ==="

sql_scalar() {
    podman exec "${container_name}" \
        psql --username=poliredi_owner \
             --dbname=poliredi \
             --no-psqlrc --tuples-only --no-align \
             --set=ON_ERROR_STOP=1 \
             --command="$1"
}

version="$(sql_scalar "SHOW server_version_num")"

if [[ ! "$version" =~ ^16[0-9]{4}$ ]]; then
    echo "ERROR: PostgreSQL no es version 16" >&2
    exit 1
fi

for number in {19..28}; do
    printf -v code "%04d" "$number"

    files=(
        "${repository_root}/database/postgres/migrations/PG16_${code}_"*.sql
    )

    if (( ${#files[@]} != 1 )) || [[ ! -f "${files[0]}" ]]; then
        echo "ERROR: migracion PG16_${code} ausente o ambigua" >&2
        exit 1
    fi

    echo "Aplicando: $(basename "${files[0]}")"

    podman exec -i "${container_name}" \
        psql --username=poliredi_owner \
             --dbname=poliredi \
             --no-psqlrc --set=ON_ERROR_STOP=1 \
             --file=- \
        <"${files[0]}"
done

echo "=== REP-002: GUARDA Y USUARIO DE PRUEBA ==="

nonce="$(generate_secret)"
test_password="$(generate_secret)"

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
         --dbname=poliredi \
         --no-psqlrc \
         --set=ON_ERROR_STOP=1 \
         --set="test_nonce=${nonce}" \
         --set="test_password=${test_password}" \
         --file=- <<'SQL'
BEGIN;

DO $guard$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_catalog.pg_roles
        WHERE rolname = 'postgres'
    ) THEN
        RAISE EXCEPTION 'REP002: usuario postgres preexistente';
    END IF;
END
$guard$;

CREATE ROLE postgres LOGIN SUPERUSER PASSWORD :'test_password';

CREATE TABLE public.rep002_ephemeral_test_guard (
    nonce text PRIMARY KEY
);

INSERT INTO public.rep002_ephemeral_test_guard(nonce)
VALUES (:'test_nonce');

COMMIT;
SQL

verified="$(sql_scalar \
    'SELECT nonce FROM public.rep002_ephemeral_test_guard')"

if [[ "${verified}" != "${nonce}" ]]; then
    echo "ERROR: guarda efimera no verificada" >&2
    exit 1
fi

trigger_count="$(sql_scalar "
    SELECT count(*)
    FROM pg_catalog.pg_trigger
    WHERE tgname = 'trg_rep002_lock_actor_before_insert'
      AND NOT tgisinternal
")"

if [[ "${trigger_count}" != "1" ]]; then
    echo "ERROR: falta trigger de bloqueo REP-002" >&2
    exit 1
fi

echo "=== REP-002: REVOCACION CONCURRENTE ==="

(
    cd "${repository_root}/backend"

    POLIREDI_REP002_EPHEMERAL=1 \
    REP002_RACE_GUARD="${nonce}" \
    REP002_RACE_DSN="postgres://postgres:${test_password}@127.0.0.1:${host_port}/poliredi?sslmode=disable" \
        go test -tags=integration \
            ./internal/adminexecutor \
            -run '^TestREP002ConcurrentRevocationRejected$' \
            -count=1 -timeout=120s -v
)

echo "=== REP-002: EFECTOS SECUNDARIOS ==="

infractions="$(sql_scalar "
    SELECT count(*) FROM public.user_infractions
    WHERE actor_user_id = 94001
")"

audits="$(sql_scalar "
    SELECT count(*) FROM public.user_infraction_audit
    WHERE actor_user_id = 94001
")"

notifications="$(sql_scalar "
    SELECT count(*) FROM public.notifications
    WHERE user_id = 94002
      AND type = 'INFRACTION_REGISTERED'
")"

printf 'Infracciones indebidas: %s\n' "${infractions}"
printf 'Auditorias indebidas: %s\n' "${audits}"
printf 'Notificaciones indebidas: %s\n' "${notifications}"

if [[ "${infractions}" != "0" ||
      "${audits}" != "0" ||
      "${notifications}" != "0" ]]; then
    echo "ERROR: se persistieron efectos indebidos" >&2
    exit 1
fi

echo "REP002-CONCURRENT-REVOCATION-PG16-PASS"
echo "REP002-ATOMIC-SIDE-EFFECTS-PASS"
