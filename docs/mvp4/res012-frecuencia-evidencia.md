# RES-012 - Evidencia de frecuencia semanal

## Estado

- Rama: `feature/mvp4`.
- Evidencia comprobada: 17 de 17 criterios del backlog.
- Motor vigente: PostgreSQL 16.
- Zona institucional: `America/Santiago`.
- La referencia a SQL Server/Azure SQL se reemplaza en el
  criterio de concurrencia por PostgreSQL 16.

## Pruebas aprobadas

### Límites temporales

Commit `1c1a74b`.

- `backend/internal/reservationrules/res012_weekly_boundaries_test.go`
- Ventana de siete días: martes a lunes inclusive.
- Próxima fecha desde el día de creación.
- Cambio de frecuencia de siete a diez días.
- Cruce de horario de verano.

### Frecuencia real y cancelación

Commit `8bc98b5`.

- `backend/internal/services/res012_frequency_pg16_integration_test.go`
- Creación de reserva grupal `PENDING`.
- Rechazo de segunda solicitud del mismo usuario.
- Cálculo de próxima fecha usando `created_at`.
- Independencia entre usuarios.
- Cancelación mediante el servicio real.
- Nueva solicitud después de cancelar.
- Datos preparados exclusivamente en PostgreSQL efímero.

### Concurrencia real

Commit `38ddb46`.

- `backend/internal/services/res012_concurrency_pg16_integration_test.go`
- Dos solicitudes simultáneas del mismo usuario.
- Exactamente una solicitud aceptada.
- Exactamente una reserva activa persistida.
- Transacción PostgreSQL 16 con protección concurrente.
- Se confirmó una ejecución; esto no equivale a una
  exploración exhaustiva de todos los interleavings.

## Frecuencia histórica PostgreSQL 16

Commit `f71b2f7`.

Prueba:
`backend/internal/services/res012_historical_frequency_pg16_integration_test.go`

- Reserva PENDING vinculada a la política A.
- Publicación autorizada de política B con nueva frecuencia.
- La reserva A conserva su `policy_id` y frecuencia original.
- El rechazo continúa utilizando la fecha permitida por A.
- La cancelación libera la oportunidad.
- La nueva reserva utiliza la política B.
- Ejecución real aprobada contra PostgreSQL 16 efímero.

La prueba valida el versionado histórico de frecuencia,
pero no demuestra todavía por HTTP todos los límites
de la ventana reservable.

## Contrato HTTP y PostgreSQL 16

Commits `cea0d14`, `aae1e41` y `75f563e`.

Pruebas:
- `backend/internal/handlers/res012_http_contract_test.go`
- `backend/internal/handlers/res012_authenticated_payload_test.go`
- `backend/internal/handlers/res012_http_pg16_integration_test.go`

Resultados:
- Solicitud sin autenticación: HTTP 401.
- Usuario autenticado: identidad asignada desde `localUser`.
- Creación real: HTTP 201, estado PENDING y propietario correcto.
- Rechazo de `userId` y `status` manipulados: HTTP 400.
- Segunda solicitud válida: HTTP 400 por frecuencia semanal.
- Respuesta con próxima fecha en `America/Santiago`.
- Conservación del instante reservado en el contrato HTTP.
- Integración aprobada sobre PostgreSQL 16 efímero.

Alcance: el contexto de usuario fue inyectado en Fiber.
No constituye una prueba de firma JWT ni de Entra ID.

## Evidencia adicional de límites temporales

### Contrato de servicio

Prueba: `res012_calendar_contract_test.go`.

- Ocho casos aprobados.
- Política A: ventana de 7 días.
- Política B: ventana de 10 días.
- Verificación inclusiva de los límites calendario.
- Ejecución determinista en `America/Santiago`.

Resultado: PASS (8/8).

### Frecuencia integrada PostgreSQL 16

Prueba:
`res012_frequency_boundary_pg16_integration_test.go`.

Ejecutor:
`infra/local/quadlet/verify-res012-ephemeral.sh boundary`.

- PostgreSQL 16 efímero y guarda de aislamiento.
- Política A: ventana de 14 días y frecuencia de 7.
- Rechazo el día anterior a la habilitación.
- Aceptación desde el primer día permitido.
- Conservación de `policy_id` y frecuencia histórica de A.
- Política B: ventana y frecuencia de 10 días.

Resultado: `RES012-PG16-boundary-PASS`.

La evaluación temporal de Go utiliza un reloj controlado;
PostgreSQL conserva su reloj real. No constituye una
simulación integral del avance del reloj de la base.

### Estado de acreditación

Base formal anterior: 14 de 17 criterios.

Conciliacion con `docs/07-backlog.md`, lineas 2453, 2456 y 2460:

- 2453: frecuencia desde la fecha de creacion, limites calendario
  y rechazo antes de la fecha habilitada.
- 2456: insercion PostgreSQL 16 aceptada desde el limite evaluado.
- 2460: politicas A/B con frecuencias distintas, ventana configurable
  y conservacion de `policy_id` historico.

Resultado: 17 de 17 criterios del backlog acreditados mediante
evidencia automatizada combinada.

Limitacion: la prueba integrada de frontera usa ventana de 14 dias
para aislar la frecuencia de 7 dias. La ventana de 7 dias se prueba
separadamente a nivel de servicio. No se simulo el avance simultaneo
de los relojes Go y PostgreSQL ni se reejecuto la demo manual.

Las filas pendientes de `docs/12-checklist-demo-mvp1.md`
permanecen pendientes de demostracion manual.
