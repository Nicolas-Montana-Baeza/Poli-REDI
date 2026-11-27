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

echo "=== E7C1: APLICAR MIGRACION OFICIAL 0029 ==="

sql29="${repository_root}/database/postgres/migrations/PG16_0029_infra007_audit_acl.sql"
test -f "$sql29"

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
         --dbname=poliredi \
         --no-psqlrc \
         --set=ON_ERROR_STOP=1 \
         --file=- <"$sql29"

echo "SEC006-S5-E7C1-PG16-0029-APPLIED"

assert_scalar() {
    local description="$1"
    local expected="$2"
    local query="$3"
    local actual

    actual="$(sql_scalar "$query" | tr -d '[:space:]')"

    if [[ "$actual" != "$expected" ]]; then
        printf 'FAIL: %s; esperado=%s observado=%s\n' \
            "$description" "$expected" "$actual" >&2
        exit 1
    fi

    printf 'PASS: %s\n' "$description"
}

expect_denied() {
    local role="$1"
    local description="$2"
    local statement="$3"
    local output

    case "$role" in
        poliredi_app|poliredi_admin_executor|\
        poliredi_sec006_identity_owner|\
        poliredi_sec006_admin_owner)
            ;;
        *)
            echo "ERROR: rol de prueba no permitido" >&2
            exit 1
            ;;
    esac

    if output="$(
        podman exec "${container_name}" \
            psql --username=poliredi_owner \
                 --dbname=poliredi \
                 --no-psqlrc \
                 --set=ON_ERROR_STOP=1 \
                 --set=VERBOSITY=verbose \
                 --command="SET ROLE ${role}" \
                 --command="$statement" 2>&1
    )"; then
        printf 'FAIL: operacion no autorizada aceptada: %s\n' \
            "$description" >&2
        exit 1
    fi

    if [[ "$output" != *"42501"* ]]; then
        printf 'FAIL: SQLSTATE inesperado en %s\n%s\n' \
            "$description" "$output" >&2
        exit 1
    fi

    printf 'PASS: acceso denegado (42501): %s\n' "$description"
}

echo "=== E7C1: ATRIBUTOS Y MEMBRESIAS ==="

assert_scalar \
    "poliredi_app sin privilegio CREATE sobre public" \
    t \
    "SELECT NOT has_schema_privilege(
        'poliredi_app','public','CREATE'
    )"

assert_scalar \
    "ejecutor administrativo sin LOGIN" \
    t \
    "SELECT NOT rolcanlogin
     FROM pg_roles
     WHERE rolname = 'poliredi_admin_executor'"

assert_scalar \
    "ejecutor administrativo sin SUPERUSER ni BYPASSRLS" \
    t \
    "SELECT NOT rolsuper AND NOT rolbypassrls
     FROM pg_roles
     WHERE rolname = 'poliredi_admin_executor'"

assert_scalar \
    "membresia administrativa SET TRUE e INHERIT FALSE" \
    t \
    "SELECT EXISTS (
        SELECT 1
        FROM pg_auth_members m
        JOIN pg_roles granted ON granted.oid = m.roleid
        JOIN pg_roles member ON member.oid = m.member
        WHERE granted.rolname = 'poliredi_admin_operator'
          AND member.rolname = 'poliredi_admin_executor'
          AND m.set_option
          AND NOT m.inherit_option
          AND NOT m.admin_option
    )"

echo "=== E7C1: RESTRICCIONES FINALES INFRA-007 ==="

assert_scalar \
    "poliredi_app sin UPDATE sobre user_access_audit" \
    t \
    "SELECT NOT has_table_privilege(
        'poliredi_app',
        'public.user_access_audit',
        'UPDATE'
    )"

assert_scalar \
    "poliredi_app sin DELETE sobre user_role_audit" \
    t \
    "SELECT NOT has_table_privilege(
        'poliredi_app',
        'public.user_role_audit',
        'DELETE'
    )"

assert_scalar \
    "poliredi_app sin UPDATE sobre users.is_admin" \
    t \
    "SELECT NOT has_column_privilege(
        'poliredi_app',
        'public.users',
        'is_admin',
        'UPDATE'
    )"

echo "=== E7C1: PROPIETARIOS DE FUNCIONES ==="

assert_scalar \
    "cinco funciones SEC-006 con propietarios y SECURITY DEFINER correctos" \
    t \
    "WITH expected(signature, expected_owner) AS (
        VALUES
        ('public.sec006_apply_historical_identity_link(integer,integer,text)',
         'poliredi_sec006_identity_owner'),
        ('public.sec006_change_admin_role(integer,integer,boolean,text)',
         'poliredi_sec006_admin_owner'),
        ('public.sec006_change_admin_access(integer,integer,boolean,text)',
         'poliredi_sec006_admin_owner'),
        ('public.sec006_change_admin_role_snapshot(integer,integer,boolean,text)',
         'poliredi_sec006_admin_owner'),
        ('public.sec006_change_admin_access_snapshot(integer,integer,boolean,text)',
         'poliredi_sec006_admin_owner')
    )
    SELECT count(*) = 5
       AND COALESCE(bool_and(
           p.oid IS NOT NULL
           AND p.prosecdef
           AND pg_get_userbyid(p.proowner) = e.expected_owner
       ), false)
    FROM expected e
    LEFT JOIN pg_proc p
      ON p.oid = to_regprocedure(e.signature)"

echo "=== E7C1: PRUEBAS NEGATIVAS EFECTIVAS ==="

expect_denied \
    poliredi_app \
    "aplicacion no ejecuta DDL en public" \
    'CREATE TABLE public.sec006_e7c_illicit_app(id integer)'

expect_denied \
    poliredi_admin_executor \
    "ejecutor no modifica users.is_blocked directamente" \
    'UPDATE public.users SET is_blocked = is_blocked WHERE false'

expect_denied \
    poliredi_sec006_identity_owner \
    "propietario de identidad no crea tablas" \
    'CREATE TABLE public.sec006_e7c_illicit_identity(id integer)'

expect_denied \
    poliredi_sec006_admin_owner \
    "propietario administrativo no crea tablas" \
    'CREATE TABLE public.sec006_e7c_illicit_admin(id integer)'

echo "=== E7C1: CAPACIDAD DEL PRINCIPAL MIGRADOR ==="

assert_scalar \
    "poliredi_owner es superusuario en este laboratorio" \
    t \
    "SELECT rolsuper
     FROM pg_roles
     WHERE rolname = 'poliredi_owner'"

echo "=== E7C1: HISTORIAL SEC-006 ==="

history_exists="$(
    sql_scalar "
        SELECT to_regclass(
            'public.sec006_schema_migrations'
        ) IS NOT NULL
    " | tr -d '[:space:]'
)"

case "$history_exists" in
    f)
        echo "SEC006-S5-E7C1-HISTORY-NOT-PROVISIONED"
        echo "PENDIENTE: validar ACL del historial real"
        ;;
    t)
        assert_scalar \
            "poliredi_app sin INSERT en historial SEC-006" \
            t \
            "SELECT NOT has_table_privilege(
                'poliredi_app',
                'public.sec006_schema_migrations',
                'INSERT'
            )"

        assert_scalar \
            "ejecutor administrativo sin INSERT en historial" \
            t \
            "SELECT NOT has_table_privilege(
                'poliredi_admin_executor',
                'public.sec006_schema_migrations',
                'INSERT'
            )"

        echo "SEC006-S5-E7C1-HISTORY-ACL-PASS"
        ;;
    *)
        echo "ERROR: estado inesperado del historial" >&2
        exit 1
        ;;
esac

echo "SEC006-S5-E7C1-EFFECTIVE-ACL-LAB-PASS"

echo "=== E7C2: COMPROBAR HISTORIAL AUSENTE ==="

assert_scalar \
    "historial SEC-006 todavia no provisionado" \
    f \
    "SELECT to_regclass(
        'public.sec006_schema_migrations'
    ) IS NOT NULL"

echo "=== E7C2: PROBAR DEFAULT ACL EN TABLA NUEVA ==="

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
         --dbname=poliredi \
         --no-psqlrc \
         --set=ON_ERROR_STOP=1 \
         --file=- <<'SQL'
BEGIN;

CREATE TABLE public.sec006_e7c2_default_probe (
    id integer PRIMARY KEY
);

COMMIT;
SQL

assert_scalar \
    "tabla nueva pertenece a poliredi_owner" \
    t \
    "SELECT pg_get_userbyid(relowner) = 'poliredi_owner'
     FROM pg_class
     WHERE oid = 'public.sec006_e7c2_default_probe'::regclass"

for privilege in SELECT INSERT UPDATE DELETE; do
    assert_scalar \
        "default ACL concede ${privilege} a poliredi_app" \
        t \
        "SELECT has_table_privilege(
            'poliredi_app',
            'public.sec006_e7c2_default_probe',
            '${privilege}'
        )"
done

echo "SEC006-S5-E7C2-DEFAULT-ACL-RISK-REPRODUCED"

echo "=== E7C2: PROBAR INSERT REAL CON ROL APP ==="

podman exec "${container_name}" \
    psql --username=poliredi_owner \
         --dbname=poliredi \
         --no-psqlrc \
         --set=ON_ERROR_STOP=1 \
         --command='BEGIN' \
         --command='SET LOCAL ROLE poliredi_app' \
         --command='INSERT INTO public.sec006_e7c2_default_probe (id) VALUES (1)' \
         --command='ROLLBACK'

assert_scalar \
    "prueba INSERT revertida sin dejar registros" \
    t \
    "SELECT count(*) = 0
     FROM public.sec006_e7c2_default_probe"

echo "SEC006-S5-E7C2-APP-INSERT-PROBE-PASS"

echo "=== E7C2: CREAR HISTORIAL CON ACL PROTEGIDA ==="

# Solo laboratorio efimero.
# CREATE y REVOKE permanecen en la misma transaccion.
# Nunca se confirma el historial con permisos DML
# predeterminados concedidos a poliredi_app.

podman exec -i "${container_name}" \
    psql --username=poliredi_owner \
         --dbname=poliredi \
         --no-psqlrc \
         --set=ON_ERROR_STOP=1 \
         --file=- <<'SQL'
BEGIN;

CREATE TABLE public.sec006_schema_migrations (
    version integer PRIMARY KEY,
    filename text NOT NULL,
    sha256 char(64) NOT NULL,
    applied_at timestamptz NOT NULL DEFAULT now()
);

REVOKE ALL PRIVILEGES
ON TABLE public.sec006_schema_migrations
FROM PUBLIC;

REVOKE ALL PRIVILEGES
ON TABLE public.sec006_schema_migrations
FROM poliredi_app;

COMMIT;
SQL

echo "SEC006-S5-E7C2-ATOMIC-HISTORY-BOOTSTRAP-LAB-PASS"

echo "=== E7C2: COMPROBAR PROPIETARIO ==="

assert_scalar \
    "historial pertenece a poliredi_owner" \
    t \
    "SELECT pg_get_userbyid(relowner) = 'poliredi_owner'
     FROM pg_class
     WHERE oid = 'public.sec006_schema_migrations'::regclass"

echo "=== E7C2: VALIDAR ACL EFECTIVAS ==="

for role in \
    poliredi_app \
    poliredi_admin_executor \
    poliredi_sec006_identity_owner \
    poliredi_sec006_admin_owner
do
    assert_scalar \
        "${role} sin privilegios sobre historial" \
        t \
        "SELECT NOT has_table_privilege(
            '${role}',
            'public.sec006_schema_migrations',
            'SELECT, INSERT, UPDATE, DELETE, TRUNCATE, REFERENCES, TRIGGER'
        )"
done

echo "SEC006-S5-E7C2-HISTORY-ACL-PASS"

echo "=== E7C2: PRUEBAS NEGATIVAS ==="

expect_denied \
    poliredi_app \
    "app no inserta historial" \
    "INSERT INTO public.sec006_schema_migrations
     (version, filename, sha256)
     VALUES (991, 'probe.sql', repeat('a', 64))"

expect_denied \
    poliredi_app \
    "app no modifica historial" \
    "UPDATE public.sec006_schema_migrations
     SET filename = 'alterado.sql'
     WHERE false"

expect_denied \
    poliredi_app \
    "app no elimina historial" \
    "DELETE FROM public.sec006_schema_migrations
     WHERE false"

expect_denied \
    poliredi_admin_executor \
    "ejecutor administrativo no inserta historial" \
    "INSERT INTO public.sec006_schema_migrations
     (version, filename, sha256)
     VALUES (992, 'executor.sql', repeat('b', 64))"

assert_scalar \
    "historial sin registros introducidos por pruebas" \
    t \
    "SELECT count(*) = 0
     FROM public.sec006_schema_migrations"

echo "SEC006-S5-E7C2-NEGATIVE-DML-PASS"

echo "=== E7C2: RESULTADO ==="

echo "SEC006-S5-E7C2-HISTORY-ACL-LAB-PASS"
