# RES-012 - Evidencia de frecuencia semanal

## Estado

- Rama: `feature/mvp4`.
- Evidencia comprobada: 14 de 17 criterios.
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

## Alcance pendiente

- Cobertura real del límite temporal por día de creación.
- Verificar nueva solicitud desde la siguiente fecha permitida.
- Validación restante contra el contrato de servicio.

No se considera RES-012 cerrado con estas evidencias.
