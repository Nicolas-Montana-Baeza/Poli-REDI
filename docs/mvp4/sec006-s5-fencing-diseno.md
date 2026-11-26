# SEC-006 S5 — Diseño de coordinación y fencing global

## Estado

DISEÑO PRELIMINAR — NO IMPLEMENTADO.

No se autoriza habilitar `apply`, ejecutar migraciones
sobre bases persistentes ni utilizar bloqueos sobre
catálogos compartidos en producción.

## Evidencia de S1 a S4

- S1: advisory locks independientes por base.
- S2: coordinación centralizada experimental.
- S3: la cancelación por pérdida del coordinador
  no elimina todas las ventanas de concurrencia.
- S4: un bloqueo transaccional experimental sobre
  un catálogo compartido mantiene exclusión entre
  bases aun después de perder la coordinación.

S4 no autoriza utilizar `pg_authid` operacionalmente.

## Estado del migrador

`withMigrationLock` utiliza un advisory lock de sesión,
cuyo alcance no garantiza exclusión entre bases.

`applyNext` utiliza una transacción RepeatableRead,
bloquea el historial con NOWAIT, valida la adopción,
ejecuta el SQL, registra el historial y confirma
dentro de esa misma transacción.

La atomicidad por base está implementada.
El fencing global no está implementado.

El comando público `apply` permanece deshabilitado.

## Amenaza principal

1. El migrador A obtiene autorización global.
2. A inicia una transacción en la base destino.
3. Se pierde la conexión con el coordinador.
4. Otro migrador B obtiene la autorización.
5. A todavía conserva su transacción destino.
6. A intenta confirmar SQL e historial.

La seguridad exige impedir que un migrador obsoleto
confirme después de una transferencia válida de control.

Un heartbeat o un epoch verificado únicamente en
el proceso Go no constituye fencing suficiente.

## Decisión provisional

Mantener la aplicación de migraciones deshabilitada.

No permitir recuperación automática del coordinador.

Una eventual operación controlada requeriría
exclusión operacional, inspección independiente de
sesiones y transacciones, recuperación verificable
y autorización institucional expresa.

Estos mecanismos operacionales no se consideran
por sí solos una prueba de fencing atómico.

## Alternativa a investigar

Evaluar un mecanismo de autorización de escritura
cuya validez se compruebe de forma efectiva en
el destino antes de confirmar cambios.

Debe contemplar DDL, historial, múltiples bases,
desconexiones y commits de resultado incierto.

No asumir que una comprobación de epoch al inicio
de la transacción garantiza seguridad al final.

## Criterios de aceptación S5

- Impedir confirmaciones obsoletas después de
  una transferencia de control.
- No permitir doble ejecución incompatible.
- No introducir bloqueos de catálogos internos
  como mecanismo operacional.
- Verificar atomicidad entre SQL e historial.
- Resolver explícitamente los commits inciertos.
- Probar pérdida de coordinador antes y durante
  la ejecución de SQL y antes del COMMIT.
- Probar dos bases destino del mismo clúster.
- Garantizar recuperación sin omitir ni duplicar
  migraciones confirmadas.
- Rechazar configuraciones incompletas o inseguras.
- Mantener `apply` deshabilitado hasta aprobación.

## Próximo experimento S5

Construir una prueba negativa en PostgreSQL efímero
que reproduzca un migrador obsoleto conservando su
transacción después de perder coordinación.

La prueba debe demostrar el riesgo existente antes
de implementar una solución.

La implementación de una barrera productiva y su
acreditación serán hitos posteriores.

## Resultado experimental S5-E1

**Fecha:** 2026-11-26.

**Estado:** RIESGO REPRODUCIDO EN ENTORNO EFÍMERO.

La prueba
`TestSEC006S5StaleCoordinatorCommitEphemeral`
se ejecutó satisfactoriamente en PostgreSQL 16.15,
mediante Podman rootless.

### Evidencia

- Clúster PostgreSQL 16 independiente.
- Bases de prueba con marcadores efímeros.
- Puerto publicado exclusivamente en loopback.
- DDL iniciado antes de perder coordinación.
- Conexión del coordinador original terminada.
- Nuevo coordinador adquiere advisory lock.
- Transacción antigua ejecuta COMMIT exitosamente.
- Observador confirma DDL e historial simulados.

Resultados:

`SEC006-S5-STALE-COMMIT-REPRODUCED`

`SEC006-S5-EPHEMERAL-ISOLATION-PASS`

Código de salida: 0.

### Interpretación

La coordinación mediante una conexión separada
no impide automáticamente el COMMIT de una
transacción antigua en otra conexión.

El PASS acredita la reproducción del riesgo,
no su mitigación.

Este experimento utiliza tablas simuladas
y no ejecuta migraciones oficiales.

### Restricciones vigentes

- No habilitar el comando `apply`.
- No desplegar migraciones persistentes.
- No utilizar bloqueos sobre `pg_authid`
  como solución productiva.
- No considerar el fencing global resuelto.

### Próximo hito: S5-E2

Diseñar y validar un mecanismo que impida
la confirmación de una transacción obsoleta
después de una transferencia de control.

La prueba S5-E1 será el caso de regresión
contra el cual se evaluará la mitigación.
