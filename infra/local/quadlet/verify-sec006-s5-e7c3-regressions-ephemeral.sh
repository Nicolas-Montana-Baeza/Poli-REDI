#!/usr/bin/env bash
set -Eeuo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
image="docker.io/library/postgres:16-alpine"
marker="SEC006_E3B3C7AC_S5_EPHEMERAL_ONLY"

test "$(podman info --format '{{.Host.Security.Rootless}}')" = "true"
podman image exists "$image"

runid="$(od -An -N8 -tx1 /dev/urandom | tr -d ' \n')"
password="$(od -An -N24 -tx1 /dev/urandom | tr -d ' \n')"

container="poliredi-sec006-s5-${UID}-${runid}"
volume="poliredi-sec006-s5-${UID}-${runid}"
log="$(mktemp /tmp/sec006-s5.XXXXXX.log)"
owned=0

cleanup() {
    code=$?
    trap - EXIT

    if ((owned)); then
        podman rm --force "$container" >/dev/null 2>&1 || true
        podman volume rm "$volume" >/dev/null 2>&1 || true
    fi

    printf 'Código de salida: %s\n' "$code"
    printf 'Registro: %s\n' "$log"
    exit "$code"
}

trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

if podman container exists "$container" ||
   podman volume exists "$volume"; then
    echo "ERROR: identificador efimero ya existente"
    exit 1
fi

echo "=== S5: CREAR CLUSTER NUEVO ==="

owned=1
podman volume create "$volume" >/dev/null

podman run --detach \
    --name "$container" \
    --pull=never \
    --publish 127.0.0.1::5432 \
    --volume "$volume:/var/lib/postgresql/data:Z" \
    --env POSTGRES_USER=poliredi_owner \
    --env "POSTGRES_PASSWORD=$password" \
    --env POSTGRES_DB=sec006_s5_coord \
    "$image" >/dev/null

echo "=== S5: ESPERAR PostgreSQL 16 ==="

ready=0

for attempt in $(seq 1 90); do
    # Capturar primero la salida completa: sin grep -q en tuberia.
    messages="$(podman logs "$container" 2>&1 || true)"

    if [[ "$messages" == *"PostgreSQL init process complete; ready for start up."* ]]; then
        if podman exec "$container" \
            psql --username=poliredi_owner \
                 --dbname=sec006_s5_coord \
                 --no-psqlrc --tuples-only --no-align \
                 --command='SELECT 1' >/dev/null 2>&1; then
            ready=1
            break
        fi
    fi

    sleep 1
done

if ((ready != 1)); then
    echo "ERROR: inicializacion no confirmada"
    podman logs "$container" 2>&1 | tail -35
    exit 1
fi

psql_s5() {
    podman exec "$container" \
        psql --username=poliredi_owner \
             --dbname=sec006_s5_coord \
             --no-psqlrc --set=ON_ERROR_STOP=1 "$@"
}

version="$(psql_s5 --tuples-only --no-align -c 'SHOW server_version_num')"

[[ "$version" =~ ^16[0-9]{4}$ ]] || {
    echo "ERROR: PostgreSQL no es version 16: $version"
    exit 1
}

echo "PASS: PostgreSQL $version inicializado"

echo "=== S5: CREAR BASES EFIMERAS ==="

for db in sec006_s5_target_a sec006_s5_target_b; do
    psql_s5 -c "CREATE DATABASE $db" >/dev/null
done

for db in \
    sec006_s5_coord \
    sec006_s5_target_a \
    sec006_s5_target_b
do
    psql_s5 -c "COMMENT ON DATABASE $db IS '$marker'" >/dev/null

    actual="$(
        podman exec "$container" \
            psql --username=poliredi_owner \
                 --dbname="$db" \
                 --no-psqlrc --tuples-only --no-align \
                 --set=ON_ERROR_STOP=1 \
                 --command="
                    SELECT COALESCE(
                        shobj_description(oid, 'pg_database'), ''
                    )
                    FROM pg_database
                    WHERE datname = current_database()
                 "
    )"

    test "$actual" = "$marker"
    echo "PASS: $db identificado"
done

echo "=== S5: VERIFICAR PUERTO LOCAL ==="

mapping="$(podman port "$container" 5432/tcp)"

[[ "$mapping" =~ ^127\.0\.0\.1:[0-9]+$ ]] || {
    echo "ERROR: PostgreSQL no esta restringido a loopback"
    exit 1
}

port="${mapping##*:}"
echo "PASS: puerto $mapping"

echo "=== S5-E7C3: VALIDAR ACL DEL OBSERVADOR ==="

if (
    cd "$root/backend"

    SEC006_S5_EPHEMERAL=1 \
    SEC006_S5_URL="postgres://poliredi_owner:${password}@127.0.0.1:${port}/sec006_s5_coord?sslmode=disable" \
        timeout 120s \
        go test -tags=integration \
            ./cmd/sec006migrate \
            -run '^TestSEC006S5E7HistoryACLObserverEphemeral$' \
            -count=1 -timeout=90s -v
) >"$log" 2>&1; then
    echo "PASS: test Go finalizado"
else
    echo "ERROR: experimento S5 fallo"
    tail -70 "$log"
    exit 1
fi

echo "=== S5: COMPROBAR EVIDENCIA ==="

grep -E 'PASS:|--- PASS:|FAIL|ERROR' "$log" | tail -35 || true

for expected in \
    'S5-E7C3 PASS: cluster efimero verificado' \
    'S5-E7C3 PASS: estructura valida sin ACL externas' \
    'S5-E7C3 PASS: GRANT INSERT externo rechazado' \
    'S5-E7C3 PASS: GRANT UPDATE de columna rechazado' \
    'S5-E7C3 PASS: GRANT SELECT a PUBLIC rechazado' \
    'S5-E7C3 PASS: ACL revocada restaura observacion' \
    '--- PASS: TestSEC006S5E7HistoryACLObserverEphemeral'
do
    grep -Fq -- "$expected" "$log" || {
        echo "ERROR: evidencia ausente: $expected"
        exit 1
    }
done

echo "SEC006-S5-E7C3-OBSERVER-ACL-LAB-PASS"

echo "=== E7C3-R7: CREAR BASES DE REGRESION ==="

create_regression_database() {
    local db="$1"
    local expected_marker="$2"
    local actual

    case "$db:$expected_marker" in
        sec006_adoption_probe:SEC006_E3B3C7U_EPHEMERAL_ONLY|\
        sec006_snapshot_probe:SEC006_E3B3C7X_EPHEMERAL_ONLY|\
        sec006_adapter_probe:SEC006_E3B3C7Q_EPHEMERAL_ONLY)
            ;;
        *)
            echo "ERROR: contrato de base desconocido" >&2
            return 1
            ;;
    esac

    psql_s5 -c "CREATE DATABASE $db" >/dev/null
    psql_s5 -c \
        "COMMENT ON DATABASE $db IS '$expected_marker'" \
        >/dev/null

    actual="$(
        psql_s5 --tuples-only --no-align \
            -c "SELECT COALESCE(
                    shobj_description(oid, 'pg_database'), ''
                )
                FROM pg_database
                WHERE datname = '$db'"
    )"

    if [[ "$actual" != "$expected_marker" ]]; then
        echo "ERROR: marcador incorrecto para $db" >&2
        return 1
    fi

    echo "PASS: base aislada $db"
}

create_regression_database \
    sec006_adoption_probe \
    SEC006_E3B3C7U_EPHEMERAL_ONLY

create_regression_database \
    sec006_snapshot_probe \
    SEC006_E3B3C7X_EPHEMERAL_ONLY

create_regression_database \
    sec006_adapter_probe \
    SEC006_E3B3C7Q_EPHEMERAL_ONLY

echo "=== E7C3-R7: REGRESIONES POSTGRESQL REALES ==="

run_regression() {
    local label="$1"
    local db="$2"
    local flag="$3"
    local url_variable="$4"
    local test_name="$5"
    local url output
    local -a extra_env=()

    if [[ "$test_name" == "TestSEC006MigratorAdapterEphemeral" ]]; then
        extra_env=(POLIREDI_SEC006_EPHEMERAL=1)
    fi

    url="postgres://poliredi_owner:${password}@127.0.0.1:${port}/${db}?sslmode=disable"

    echo "=== REGRESION: $label ==="

    if ! output="$(
        cd "${root}/backend"
        env \
            "${extra_env[@]}" \
            "${flag}=1" \
            "${url_variable}=${url}" \
            go test -tags=integration \
                ./cmd/sec006migrate \
                -run "^${test_name}$" \
                -count=1 -v 2>&1
    )"; then
        printf '%s\n' "$output"
        echo "FAIL: $label" >&2
        return 1
    fi

    printf '%s\n' "$output"

    if [[ "$output" != *"--- PASS: ${test_name}"* ]]; then
        echo "ERROR: prueba ausente o no ejecutada: $test_name" >&2
        return 1
    fi

    echo "PASS: $label"
}

run_regression \
    "adopcion historica" \
    sec006_adoption_probe \
    SEC006_ADOPTION_EPHEMERAL \
    SEC006_ADOPTION_TEST_URL \
    TestSEC006AdoptionObservationEphemeral

run_regression \
    "snapshot historico" \
    sec006_snapshot_probe \
    SEC006_SNAPSHOT_EPHEMERAL \
    SEC006_SNAPSHOT_TEST_URL \
    TestSEC006SnapshotStabilityEphemeral

echo "=== E7C3-R8: PREPARAR ROL API EFIMERO ==="

# Este rol solo existe dentro del cluster descartable.
# NOLOGIN: no se necesitan credenciales de aplicacion.
# El test cambia de rol desde la sesion propietaria.

existing_role="$(
    psql_s5 --tuples-only --no-align         -c "SELECT EXISTS (
            SELECT 1 FROM pg_roles
            WHERE rolname = 'poliredi_app'
        )"
)"

if [[ "$existing_role" != "f" ]]; then
    echo "ERROR: rol API ya existe en el laboratorio" >&2
    exit 1
fi

psql_s5 -c '
    CREATE ROLE poliredi_app
        NOLOGIN NOINHERIT
        NOSUPERUSER NOCREATEDB NOCREATEROLE
        NOREPLICATION NOBYPASSRLS
' >/dev/null

echo "PASS: rol API sintetico preparado"

run_regression \
    "adaptador historico" \
    sec006_adapter_probe \
    SEC006_ADAPTER_EPHEMERAL \
    SEC006_ADAPTER_TEST_URL \
    TestSEC006MigratorAdapterEphemeral

echo "SEC006-S5-E7C3-HISTORICAL-REGRESSIONS-PASS"

echo "SEC006-S5-EPHEMERAL-ISOLATION-PASS"
