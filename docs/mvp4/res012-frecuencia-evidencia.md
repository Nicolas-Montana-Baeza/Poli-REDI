# RES-012 - Evidencia de frecuencia semanal

## Estado

- Rama: `feature/mvp4`.
- Evidencia comprobada: 10 de 17 criterios.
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

## Alcance pendiente

- Prueba HTTP adversarial para demostrar que `userId` y
  `status` enviados por cliente no alteran la identidad.
- Cobertura real del límite temporal por día de creación.
- Verificar nueva solicitud desde la siguiente fecha permitida.
- Respuesta HTTP con próxima fecha institucional.
- Prueba de manipulación del cliente contra el servidor.
- Publicación autorizada de nueva frecuencia y comprobación
  de la política histórica original.
- Validación restante contra el contrato de servicio.

No se considera RES-012 cerrado con estas evidencias.
