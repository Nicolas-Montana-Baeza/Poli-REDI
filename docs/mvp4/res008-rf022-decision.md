# RES-008 / RF-022 — Decisión funcional

Fecha: 2026-11-29
Decisión: opción A ratificada.

## Regla aprobada

Una reserva grupal que alcanzó `CONFIRMED` mantiene ese
estado si posteriormente pierde participantes.

La condición operacional cambia a `AT_RISK` bajo el
mínimo y vuelve a `HEALTHY` cuando lo recupera.

`CONFIRMED + AT_RISK` no se cancela automáticamente
por `MINIMUM_NOT_MET`, ni al deadline ni después.

Solo las reservas que siguen `PENDING` bajo el mínimo
se cancelan automáticamente después del deadline.

La incorporación y retirada permiten el instante exacto
del deadline y rechazan operaciones posteriores.

## Evidencia automatizada existente

- `TestConfirmedReservationDoesNotReturnToPending`
- `TestParticipantsIntegrationConfirmedToAtRisk`
- `TestExpirePendingGroupReservationsIntegration`
- `TestParticipantConfirmationWindowIncludesDeadline`

## Regresión adicional

- `TestRF022ConfirmedAtRiskRecoversHealthy`

## Alcance

El código funcional de producción no cambia.

RES-008 registró 19/19 criterios técnicos aceptados
el 25-11-2026. RF-022 deja de tener una decisión
normativa pendiente.

Esto no certifica ejecución de CI remota, pruebas
manuales completas ni aceptación institucional.
