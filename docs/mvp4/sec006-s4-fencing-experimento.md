# SEC-006 S4 — Experimento de fencing entre bases

## Estado

**EXPERIMENTO LOCAL APROBADO — 2026-11-26.**

El experimento S4 amplía la investigación S1–S3,
sin modificar las conclusiones de su cierre anterior.

No constituye autorización de despliegue persistente.

## Entorno

- Podman 5.4.2 rootless.
- PostgreSQL 16.15 en contenedor y volumen efímeros.
- Publicación exclusiva en loopback.
- Tres bases con marcador efímero verificado.
- Prueba Go protegida por build tag `integration`
  y variables explícitas de aislamiento.

## Reproducción

Ejecutor:

`infra/local/quadlet/verify-sec006-s4-ephemeral.sh`

Prueba:

`TestSEC006S4SharedCatalogFencingEphemeral`

## Resultados

1. Se comprobó que las tres bases pertenecían
   al mismo clúster PostgreSQL.
2. Se identificó `pg_authid` como catálogo compartido.
3. La base A obtuvo el bloqueo transaccional.
4. La base B recibió rechazo por bloqueo incompatible.
5. Se terminó la conexión del coordinador original.
6. Un segundo coordinador adquirió el advisory lock.
7. La exclusión entre bases permaneció activa.
8. El rollback de A permitió continuar a B.
9. Se liberó el advisory lock final.

Resultado:

`SEC006-S4-SHARED-CATALOG-FENCING-PASS`

`SEC006-S4-EPHEMERAL-ISOLATION-PASS`

Código de salida: 0.

## Interpretación y límites

El experimento demuestra que un bloqueo transaccional
sobre un catálogo compartido puede mantener exclusión
entre bases después de perder la conexión coordinadora.

La prueba utiliza exclusivamente un clúster desechable.

**No se autoriza utilizar bloqueos sobre `pg_authid`
como mecanismo operativo de fencing.**

El resultado no demuestra todavía un protocolo completo
de fencing y recuperación apto para producción.

El comando público de aplicación de migraciones
permanece deshabilitado y no existe autorización
para modificar bases persistentes.

## Pendientes

- Diseñar una alternativa de fencing de producción.
- Validar recuperación y cancelación ante fallos.
- Evaluar privilegios y garantías del nuevo protocolo.
- Validar el despliegue institucional por separado.
