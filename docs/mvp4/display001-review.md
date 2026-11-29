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

## Iteración interactiva — 2026-11-28

**Rama:** `feature/display001-calendario-interactivo`.
**Base:** `93e27bb`. No constituye autorización de producción.

### Evidencia local

- [x] Reutilización de `ScheduleGrid`, `ResourceTimeline` y `ReservationBlock` con modo público de solo consulta.
- [x] Navegación ±7 días, filtros, detalle de ocupaciones y acceso al login.
- [x] Modo televisión con recorrido por instalaciones y tramos horarios; prueba de bloques que atraviesan tramos.
- [x] Vue: 119 pruebas de componentes y 44 unitarias PASS; Vite build PASS.
- [x] Go: `go test ./...`, `go vet ./...` PASS.
- [x] PostgreSQL 16 efímero: HTTP, privacidad, lectura sin escrituras, navegación de fechas y rechazo fuera de rango PASS.
- [x] Limpieza de contenedor, volumen y prueba temporal PASS.
- [x] Aceptación visual informal por el solicitante.

### Pendiente para operación

- [ ] Validación visual documentada de resoluciones y accesibilidad.
- [ ] Resolver caducidad de reservas `PENDING` sin escrituras públicas.
- [ ] Aprobación institucional de exposición pública.
- [ ] CI remoto y validación del despliegue de destino.
- [ ] Garantizar catálogo de instalaciones sin ocupaciones registradas.

La prueba PostgreSQL se ejecutó con un verificador temporal adaptado
al worktree aislado. SEC-006 no fue modificado.


## Confirmación visual posterior a la recuperación — 2026-11-29

La versión interactiva original fue recuperada sobre MVP4
y superó las regresiones conjuntas de Go, Vue y PostgreSQL 16.

El solicitante confirmó que la interfaz se ve correctamente
en distintas resoluciones y aprobó su presentación visual.

La confirmación es informal: no se registran aquí medidas
exactas de pantalla ni una certificación de accesibilidad.

No autoriza exposición pública institucional ni despliegue.
