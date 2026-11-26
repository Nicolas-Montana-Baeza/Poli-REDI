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

echo "=== S5-E5: VALIDAR BARRERA TRANSACCIONAL ==="

if (
    cd "$root/backend"

    SEC006_S5_EPHEMERAL=1 \
    SEC006_S5_URL="postgres://poliredi_owner:${password}@127.0.0.1:${port}/sec006_s5_coord?sslmode=disable" \
        timeout 120s \
        go test -tags=integration \
            ./cmd/sec006migrate \
            -run '^TestSEC006S5TOCTOUBarrierEphemeral$' \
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
    'S5-E5 PASS: cluster efimero verificado' \
    'S5-E5 PASS: DDL e historial protegidos por FOR UPDATE' \
    'S5-E5 PASS: coordinador recuperado y preparing registrado' \
    'S5-E5 PASS: takeover bloqueado por transaccion antigua' \
    'S5-E5 PASS: epoch global no activado durante bloqueo' \
    'S5-E5 PASS: escritor antiguo termina antes de takeover' \
    'S5-E5 PASS: takeover completo tras terminar escritor' \
    'S5-E5 PASS: escritores obsoletos rechazados' \
    'S5-E5 PASS: DDL e historial autorizados confirmados' \
    '--- PASS: TestSEC006S5TOCTOUBarrierEphemeral'
do
    grep -Fq -- "$expected" "$log" || {
        echo "ERROR: evidencia ausente: $expected"
        exit 1
    }
done

echo "SEC006-S5-E5-TOCTOU-BARRIER-LAB-PASS"
echo "SEC006-S5-EPHEMERAL-ISOLATION-PASS"
