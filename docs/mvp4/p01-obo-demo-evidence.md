# P01 - Aceptacion OBO en DEMO

## Identificacion

- Fecha: 2026-12-03
- Ambiente: DEMO R10-TS
- Rama: feature/mvp4-security
- Base documental: e9fb6bc
- Codigo de referencia: 57b0968
- Modulo: M01
- Control: SEC-006
- Estado: PASS_WITH_INDIRECT_OBO_EVIDENCE

## Aceptacion funcional

Usuario objetivo: participante ficticio DEMO.

| Operacion | Hora local | Resultado |
|---|---|---|
| Estado inicial | 19:22:22 | Activo |
| Bloqueo | 19:22:34 | PASS |
| Desbloqueo | 19:23:12 | PASS |
| Verificacion final | 19:23:44 | Activo |

Motivos registrados:

- UMT04-OBO-BLOCK
- UMT04-OBO-UNBLOCK

Ambas operaciones aparecen en el historial de acceso.
El usuario recupera su estado inicial.
No se observan modificaciones de rol.

## P01-A - Servicios

- API R9: activa.
- AdminExecutor R9: activo.
- PostgreSQL R5: activo.
- Caddy DEMO R10-TS: activo.

No se encontraron registros especificos de OBO
mediante el filtro de journal utilizado.

## P01-B - Configuracion efectiva

Resultado inicial: 20/22 controles favorables.

- Huella API: 87a338b37290.
- Huella Executor: 3273be79f878.
- Autenticacion de desarrollo deshabilitada.
- Correspondencia de tenant y clientes Entra.
- Clientes API y Executor distintos.
- Transporte privado HTTPS configurado.
- Registro de rutas SEC-006 identificado.

Dos variables sensibles no aparecieron en Config.Env.

## P01-C - Conciliacion de secretos

| Variable | Quadlet | Presencia efectiva |
|---|---|---|
| SEC006_OBO_CLIENT_SECRET | PASS | PASS |
| SEC006_EXECUTOR_DATABASE_URL | PASS | PASS |

Ambas variables se inyectan mediante Podman Secrets.

Resultado consolidado: 22/22 controles favorables,
considerando los resultados complementarios.

No se imprimieron valores de secretos ni tokens.

## Evidencias

- CAP-20.01: estado inicial.
- CAP-20.02: bloqueo exitoso.
- CAP-20.03: desbloqueo exitoso.
- CAP-20.04: historial de acceso.
- CAP-20.05: servicios activos.
- P01-B: configuracion y rutas.
- P01-C: inyeccion de secretos.

Referencias a capturas y salidas aportadas por el operador.
Los archivos visuales deben anonimizarse antes de publicarse.

## Conclusion y alcance

Aceptacion funcional satisfactoria.

La evidencia combinada de ejecucion, configuracion,
huellas y codigo respalda indirectamente el flujo OBO.

No se obtuvo una traza directa del intercambio de tokens.

El cierre se limita al escenario evaluado en DEMO.
No certifica seguridad integral, tenant institucional,
REP-002 ni autorizacion de produccion.

No implica el cierre completo de GATE-05.
