# DISPLAY-001 — Cronograma informativo de solo lectura

**Clasificación:** ampliación posterior al cierre técnico local MVP4 `d86b361`.
**Estado:** implementación y regresiones locales aprobadas, incluida integración HTTP con PostgreSQL 16 efímero; pendientes revisión visual, caducidad PENDING y autorización institucional de exposición pública.
**Ruta frontend:** `/pantalla-informativa`.
**Endpoint:** `GET /api/public/schedule`, solamente cuando `DISPLAY001_ENABLED=true` al iniciar la API.

## Alcance

- Calendario público interactivo de ocupaciones, con navegación de fechas ±7 días según `APP_TIMEZONE` (`America/Santiago`).
- Reservas particulares, actividades institucionales/talleres y bloqueos vigentes.
- Cuadrícula original de Poli-REDI, filtros de instalaciones, detalle público de ocupación, controles de escala y modo televisión con recorrido automático; actualización cada 60 s.
- Sin acciones de reserva, edición, cancelación, búsqueda de usuarios ni navegación administrativa.
- No agrega migraciones SQL ni modifica el despliegue existente.

## Seguridad

- Feature flag backend **deshabilitado por defecto**. No activarlo sin autorización institucional.
- DTO público definido explícitamente en `backend/internal/models/public_schedule.go`.
- Excluye ID y título de reserva, usuario, RUT, correo, códigos de invitación, razones privadas y detalles administrativos.
- La API pública llama a `getAvailabilityItemsReadOnly`; no ejecuta `runReservationHousekeeping` y no provoca escrituras por consulta.
- Cliente público usa `fetch`, `credentials: omit`, sin MSAL ni interceptores de autorización.
- `Cache-Control: no-store`, errores HTTP sanitizados y ningún endpoint de escritura añadido.
- Habilitar Funnel para esta ruta exige evaluación de exposición, volumen de peticiones y seguridad operativa; el flag no constituye autorización.

## Matriz de trazabilidad

| ID | Definición | Implementación | Pruebas | Estado |
| --- | --- | --- | --- | --- |
| RF-027 | Ver cronograma del día en pantalla informativa | `frontend/src/views/PublicScheduleView.vue`, `backend/internal/handlers/display001_public_schedule.go` | `PublicScheduleView.test.js` | Candidato |
| HU-020 | Consultar ocupaciones sin modificar reservas | `/pantalla-informativa` | `PublicScheduleView.test.js` | Candidato |
| CU-012 | Abrir vista pública y recibir programación | `GET /api/public/schedule` | `display001_routes_test.go` | Candidato |
| RNF-013 | Lectura pública minimizada, sin escritura | `public_schedule.go`, `display001_schedule.go` | `display001_schedule_test.go` | Candidato |
| RNF-008 | Protección de datos personales | Proyección allowlist Go | Test de JSON sin datos personales | Candidato |
| RNF-010 | Horas de negocio | `businessclock` y `reservationTime.js` | Regresiones temporales previas | Heredado |
| RNF-005 | Validación y CI | Go, Vue, build y PG16 efímero | Regresión local PASS; CI remoto pendiente | Validado local |

## Criterios de aceptación

- [x] `DISPLAY001_ENABLED` ausente, vacío o diferente de `true` no registra la ruta API.
- [x] Flag explícito habilita únicamente `GET /api/public/schedule`.
- [x] JSON público no contiene PII, títulos libres, IDs de reservas ni códigos.
- [ ] Abrir pantalla no necesita login ni bootstrap MSAL.
- [x] Muestra únicamente información pública permitida de las ocupaciones, sin datos personales.
- [ ] Se actualiza cada minuto, sin cambios de datos desde la pantalla.
- [ ] Mostrar carga, vacío, deshabilitación y fallo de red sin datos obsoletos.
- [x] `go test ./...`, `go vet ./...`, frontend unitarias/componentes/build pasan.
- [ ] Revisión visual 1920×1080 en pantalla real.
- [ ] Autorización institucional para exhibir categorías y horarios antes de activar el endpoint público.

## Límites

La lectura no ejecuta mantenimiento de expiración; si una reserva quedó pendiente de housekeeping, la ocupación puede permanecer hasta que otro flujo aplique el vencimiento. Debe resolverse mediante una tarea de mantenimiento autorizada antes de habilitar el kiosco en operación real.

No se certifica CI remoto, disponibilidad permanente ni despliegue productivo. SEC-006 permanece congelado.

## Evidencia integrada local — 2026-11-28

Verificador reproducible: `infra/local/quadlet/verify-display001-pg16-ephemeral.sh`. PostgreSQL 16 efímero, cuatro ocupaciones ficticias, HTTP público sin credenciales, minimización de datos, `Cache-Control: no-store`, conexión de solo lectura y flag deshabilitado verificados: `POLIREDI-DISPLAY001-PG16-EPHEMERAL-PRIVACY-PASS`. Pruebas Go PASS, frontend 44 unitarias + 118 componentes PASS y Vite build PASS. CI remoto y aprobación operativa pendientes.
