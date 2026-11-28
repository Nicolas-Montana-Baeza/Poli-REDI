# DISPLAY-001 — evidencia de validación local (2026-11-28)

**Commit funcional:** `53814e4` (`feature/mvp4`).
**Resultado:** implementación y regresiones locales PASS; no constituye autorización operativa ni despliegue productivo.

## Verificado

- [x] `go test ./... -count=1` y `go vet ./...` sin fallos.
- [x] `npm test`: 44/44; `npm run test:components`: 118/118; `npm run build`: PASS.
- [x] PostgreSQL 16.15 efímero: migraciones 0001–0015, datos ficticios de reserva, bloqueo, clase y taller.
- [x] `GET /api/public/schedule`: HTTP 200 sin credenciales, cuatro entradas y `America/Santiago`.
- [x] Proyección minimizada: sin RUT, correo, nombres, títulos libres, motivos de bloqueo ni IDs privados.
- [x] Conexión de consulta PostgreSQL con `default_transaction_read_only=on`; `Cache-Control: no-store`.
- [x] Sin flag público, el endpoint no entrega el cronograma (HTTP 401 por middleware protegido; también se admite 404).
- [x] El verificador utiliza `DEV_AUTH_ENABLED=true` solo en su proceso Go temporal; elimina contenedor, volumen y prueba temporal al salir.
- [x] Script reproducible: `infra/local/quadlet/verify-display001-pg16-ephemeral.sh`.

## Pendiente

- [ ] Revisar visualmente 1920×1080, 1366×768 y 320 px, incluidos datos extensos y errores de red.
- [ ] Definir expiración de reservas `PENDING` sin escrituras desde el endpoint público.
- [ ] Aprobar institucionalmente la exhibición de horarios y categorías antes de activar `DISPLAY001_ENABLED=true`.
- [ ] Validar operativamente el entorno de destino y obtener CI remoto independiente.

La prueba local no modifica el despliegue vigente ni certifica SEC-006, Funnel o producción.
