#!/usr/bin/env bash
set -Eeuo pipefail

new="poliredi-mvp4-sec-rc"

check() {
    case "$1" in

        db)
            podman exec "$new-db" \
                pg_isready \
                -h 127.0.0.1 \
                -U poliredi_owner \
                -d poliredi
            ;;

        executor)
            podman exec "$new-executor" \
                awk '
                    $2=="0100007F:0C86" && $4=="0A" {
                        found=1
                    }
                    END {exit !found}
                ' /proc/net/tcp
            ;;

        api)
            curl -fsS --max-time 3 \
                http://127.0.0.1:18086/api/health
            ;;

        *)
            return 1
            ;;

    esac
}

for attempt in $(seq 1 60); do

    if check "$1" >/dev/null 2>&1; then
        echo "READY-PASS $1"
        exit 0
    fi

    sleep 2

done

echo "READINESS-FAILED $1" >&2
exit 1
