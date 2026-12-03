# Requisitos de rollback MVP4

Estado: procedimiento preliminar, no ejecutado.

## Criterios de aborto

- Fallo de migracion o restauracion.
- Inconsistencia de datos.
- Perdida de privilegios o aislamiento SEC006.
- Fallo de autenticacion u OBO.
- Exposicion indebida de datos personales.
- Degradacion operacional no aceptable.

## Rollback antes de aceptar nuevas escrituras

1. Detener housekeeping del candidato.
2. Suspender el acceso al candidato.
3. Conservar los registros del incidente.
4. Restablecer la ruta hacia el entorno anterior.
5. Verificar API, frontend y base original.
6. Confirmar autenticacion y continuidad operacional.

## Rollback despues de aceptar nuevas escrituras

No redirigir automaticamente hacia una base anterior
desactualizada.

Se requiere:

- Detener nuevas escrituras.
- Respaldar el estado candidato.
- Identificar las operaciones posteriores al corte.
- Evaluar compatibilidad y reconciliacion de datos.
- Aprobar el procedimiento de recuperacion.
- Validar integridad antes de reabrir el servicio.

La restauracion y persistencia probadas en RC
no certifican por si solas un rollback productivo.

No eliminar volumenes ni respaldos durante el proceso.
