# SEC-006 — Cierre de validación técnica MVP4

## Estado

**VALIDACIÓN TÉCNICA APROBADA.**

**DESPLIEGUE PERSISTENTE NO AUTORIZADO.**

Se completó la validación del migrador SEC-006 en
PostgreSQL 16.15 y PostgreSQL 17.11.

## Alcance aprobado

- Integridad de las migraciones PG16_0016–PG16_0025.
- Ejecución real de las diez migraciones en ambos motores.
- Contrato estructural estricto del historial.
- Rechazo de historiales alterados.
- Bloqueos transaccionales y rechazo NOWAIT.
- Rollback de DDL parcial ante error SQL.
- Integridad del historial tras fallos.
- Reintento transaccional exitoso.
- Pruebas experimentales de coordinación y desconexión.

## Evidencia

Se verificaron 28 registros correspondientes a:

- H1: historial estructural.
- H2: controles transaccionales y migraciones reales.
- H3: rollback atómico.
- S1: alcance de advisory locks.
- S2: coordinación centralizada.
- S3: cancelación por pérdida de coordinador.

Todos los ensayos sobre PostgreSQL se efectuaron
en bases y contenedores efímeros.

## Riesgos pendientes

1. Los advisory locks por base no garantizan exclusión
   mutua entre bases del mismo clúster.
2. La pérdida de una conexión coordinadora libera su lock.
3. Un monitor de cancelación no elimina completamente
   la ventana de concurrencia.
4. La coordinación global y el fencing seguro requieren
   diseño y validación adicionales.
5. No existe autorización de despliegue persistente.

S4 y los experimentos posteriores se dejan fuera
del alcance de este cierre.

## Restricciones

- El comando público `apply` permanece deshabilitado.
- No se autoriza alterar bases persistentes.
- No se han modificado SQL oficiales para forzar PASS.
- Este cierre no equivale a habilitación de producción.

## Decisión

Cerrar la fase de validación técnica SEC-006.

Retomar el roadmap de MVP4 y tratar la coordinación
global como requisito previo a cualquier despliegue
persistente del migrador.
