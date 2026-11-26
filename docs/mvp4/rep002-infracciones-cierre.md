# REP-002 — Evidencia de cierre

## Alcance

Crear y consultar infracciones administrativas,
registrar infracciones desde la interfaz, generar
notificaciones automáticamente y mantener auditoría.

## Resultados confirmados

**API HTTPS PostgreSQL:** PASS.

- Creación de infracción desde el puente administrativo.
- Recuperación del historial de infracciones.
- Rechazo de accesos no autorizados.
- Revocación concurrente: la transacción no pudo
  registrar una infracción tras el bloqueo del actor.

**Frontend:** panel administrativo validado mediante
`InfractionsPanel.test.js`, con ocho pruebas aprobadas.

## Persistencia real PostgreSQL 16

Migraciones utilizadas:

- `PG16_0026_rep002_infractions.sql`
- `PG16_0027_rep002_privileged_functions.sql`
- `PG16_0028_rep002_actor_concurrency_guard.sql`

Se comprobó la existencia del trigger
`trg_rep002_infraction_created`.

Antes de crear una infracción mediante la API:

- Infracciones: 0
- Auditorías: 0
- Notificaciones: 0

Después de ejecutar la operación:

- Infracciones: 1
- Auditorías: 1
- Notificaciones: 1

**Resultado:** `REP002-PERSISTENCE-PASS`.

Las tres escrituras quedaron confirmadas en
PostgreSQL efímero.

## Limitaciones

Las pruebas se realizaron en un entorno local
aislado PostgreSQL 16. No sustituyen las pruebas
de despliegue institucional.

El corte operacional de Google Calendar continúa
pendiente bajo OPS-001.
