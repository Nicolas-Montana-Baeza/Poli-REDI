# QA-001 — Regresión backend de reservas

Fecha: 2026-11-29
Rama: `feature/qa001-regresion-reservas`
Base: `93e27bb`

## Alcance validado localmente

1. Entradas inválidas de creación y cancelación.
2. Validación de estado inicial del servidor.
3. Conflictos de horario y persistencia.
4. Usuarios inexistentes, bloqueados y sin RUT.
5. Recursos inexistentes, inactivos, informativos
   y solo administrativos.
6. Cruce con bloqueos administrativos.
7. Actividades institucionales programadas.
8. Autorización y estados de cancelación.
9. Frecuencia y concurrencia sobre PostgreSQL 16.
10. Restricciones HTTP de administración.

## Ejecuciones

- `go test ./... -count=1`: PASS.
- `go vet ./...`: PASS.
- `TestAdminRoutesHTTPAuthorization`: PASS.
- `verify-res012-ephemeral.sh frequency`: PASS.
- `verify-res012-ephemeral.sh concurrency`: PASS.
- `verify-res012-ephemeral.sh qa001-cancel`: PASS.
- `verify-res012-ephemeral.sh qa001-create`: PASS.
- `verify-res012-ephemeral.sh qa001-rules`: PASS.
- `TestInstitutionalAvailabilityIntegration`: PASS.

## Límites

Las pruebas PostgreSQL se ejecutaron únicamente
sobre contenedores y volúmenes efímeros.

Las pruebas unitarias normales no sustituyen las
pruebas etiquetadas con `integration`.

No se realizó despliegue, validación de producción
institucional ni verificación en Azure SQL.

La CI remota no queda certificada debido al
problema de billing previamente identificado.

El cierre transversal de QA-001 sigue condicionado
a la recuperación y validación de CI.
