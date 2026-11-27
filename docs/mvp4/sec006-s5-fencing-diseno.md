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

## Resultado experimental S5-E2

**Fecha:** 2026-11-26.

**Estado:** PROTOTIPO TRANSACCIONAL VALIDADO EN LABORATORIO.

Prueba:
`TestSEC006S5EpochBarrierEphemeral`

Ejecutor:
`infra/local/quadlet/verify-sec006-s5-epoch-barrier-ephemeral.sh`

Entorno:
- PostgreSQL 16.15.
- Podman rootless.
- Dos bases de destino efimeras.
- Puerto restringido a loopback.
- Tablas de fencing e historial simuladas.

### Resultados

1. El escritor antiguo bloquea la fila de epoch
   dentro de su transaccion de DDL.
2. La perdida de coordinacion libera el advisory lock.
3. El nuevo coordinador puede adquirir ese advisory lock.
4. La actualizacion de epoch espera la liberacion
   del bloqueo transaccional antiguo.
5. Tras terminar la transaccion antigua, se instala
   epoch 2 en ambas bases.
6. Un snapshot antiguo recibe SQLSTATE 40001.
7. Los escritores cooperativos con epoch 1
   son rechazados.
8. Los escritores autorizados con epoch 2
   confirman DDL e historial correctamente.

Evidencia:

`SEC006-S5-E2-EPOCH-BARRIER-LAB-PASS`

`SEC006-S5-EPHEMERAL-ISOLATION-PASS`

Codigo de salida: 0.

### Interpretacion

El bloqueo de fila mantenido durante toda la
transaccion permite que una transferencia cooperativa
espere a los escritores antiguos antes de instalar
una nueva generacion.

Obtener el advisory lock no equivale a completar
la transferencia de control.

### Limitaciones

- Los epochs se actualizan por separado entre bases.
- No se ha probado recuperacion de promocion parcial.
- No se ha validado el protocolo ante commits inciertos.
- No se han definido privilegios productivos de fencing.
- No se garantiza que todos los escritores respeten
  la barrera mientras no existan controles efectivos.
- No se ha integrado la barrera en applyNext.
- El experimento no acredita fencing productivo global.

### Proximo experimento S5-E3

Inyectar una falla entre la promocion de la primera
y la segunda base, y verificar que el sistema no
declare autorizada una transferencia parcial.

La recuperacion debe ser idempotente, verificable
y segura frente a generaciones obsoletas.

El comando apply permanece deshabilitado.
No se autoriza desplegar migraciones persistentes.

## Resultado experimental S5-E3

**Fecha:** 2026-11-26.

**Estado:** RECUPERACION COOPERATIVA VALIDADA EN LABORATORIO.

Prueba:
`TestSEC006S5PartialTakeoverRecoveryEphemeral`

Ejecutor:
`infra/local/quadlet/verify-sec006-s5-partial-takeover-ephemeral.sh`

### Entorno

- PostgreSQL 16.15.
- Podman rootless.
- Bases de coordinacion y dos destinos efimeros.
- Puerto publicado exclusivamente en loopback.
- Tablas de control y fencing simuladas.

### Resultados

1. Se registra una transferencia en fase preparing.
2. La base A pasa a epoch 2.
3. La base B permanece en epoch 1.
4. Se termina la conexion del coordinador inicial.
5. La compuerta cooperativa rechaza autorizaciones
   mientras la transferencia sigue incompleta.
6. La recuperacion reintenta A y completa B.
7. Los reintentos no incrementan indebidamente epoch.
8. Se comprueba epoch 2 en ambas bases.
9. El coordinador activa epoch 2.
10. La compuerta cooperativa rechaza epoch 1
    y acepta epoch 2.

Evidencia:

`SEC006-S5-E3-PARTIAL-RECOVERY-LAB-PASS`

`SEC006-S5-EPHEMERAL-ISOLATION-PASS`

Codigo de salida: 0.

### Limitaciones criticas

El laboratorio utiliza una compuerta cooperativa.

Durante preparing, una base sin promocionar puede
conservar epoch 1 y admitir operaciones que omitan
la comprobacion de coordinacion global.

La funcion experimental authorized comprueba el
estado del coordinador y la fila local por separado.
Ademas, libera su transaccion antes de devolver
el resultado de autorizacion.

Por tanto, existe una ventana entre la comprobacion
de autorizacion y una eventual escritura posterior.

Este experimento NO demuestra fencing atomico.

Tampoco demuestra:
- Recuperacion ante COMMIT de resultado incierto.
- Revocacion de transacciones que omiten la barrera.
- Seguridad frente a alteraciones no autorizadas.
- Garantias productivas entre multiples bases.
- Integracion segura con applyNext.

### Proximo experimento S5-E4

Reproducir una carrera TOCTOU entre la comprobacion
cooperativa de autorizacion y el COMMIT posterior.

Demostrar el riesgo y evaluar una barrera efectiva
que se mantenga durante toda la transaccion de
DDL e historial.

El comando apply permanece deshabilitado.
No se autoriza ningun despliegue persistente.

## Resultado experimental S5-E4

**Fecha:** 2026-11-26.

**Estado:** CARRERA TOCTOU REPRODUCIDA EN LABORATORIO.

Prueba:
`TestSEC006S5TOCTOUStaleCommitEphemeral`

Ejecutor:
`infra/local/quadlet/verify-sec006-s5-toctou-ephemeral.sh`

### Entorno

- PostgreSQL 16.15.
- Podman rootless.
- Coordinador y dos bases de destino efimeras.
- Publicacion de PostgreSQL solo en loopback.
- Tablas de control, fencing e historial simuladas.

### Secuencia observada

1. El escritor obtiene autorizacion con epoch 1.
2. La comprobacion libera el bloqueo de fila.
3. El escritor inicia una transaccion con DDL.
4. Se pierde la conexion del coordinador original.
5. Un sucesor recupera el advisory lock.
6. El sucesor instala epoch 2 en ambas bases.
7. Se activa globalmente epoch 2.
8. La transaccion antigua confirma su DDL e historial.
9. El observador comprueba que ambos persistieron.
10. Una nueva comprobacion detecta epoch 2,
    pero ya no puede revertir el COMMIT anterior.

### Evidencia

`SEC006-S5-E4-TOCTOU-REPRODUCED`

`SEC006-S5-EPHEMERAL-ISOLATION-PASS`

Codigo de salida: 0.

### Interpretacion

Una autorizacion verificada y posteriormente
separada de la transaccion de escritura deja
una ventana TOCTOU.

La verificacion posterior del epoch no invalida
retroactivamente una transaccion confirmada.

El PASS significa que el riesgo fue reproducido,
no que el mecanismo sea seguro.

### Restricciones

- No habilitar apply.
- No modificar migraciones oficiales.
- No operar sobre bases persistentes.
- No usar bloqueos sobre pg_authid en produccion.
- No declarar acreditado el fencing productivo.

### Proximo experimento S5-E5

Repetir la carrera manteniendo un bloqueo efectivo
sobre la fila de fencing durante toda la transaccion
de DDL e historial.

Verificar que el takeover no puede completarse
antes del COMMIT o ROLLBACK del escritor antiguo.

Probar ademas el rechazo de escritores obsoletos
despues de instalar la nueva generacion.

La mitigacion debe cubrir transacciones completas,
no solamente comprobaciones aisladas.

## Resultado experimental S5-E5

**Fecha:** 2026-11-26.

**Estado:** MITIGACION TOCTOU COOPERATIVA VALIDADA EN LABORATORIO.

Prueba:
`TestSEC006S5TOCTOUBarrierEphemeral`

Ejecutor:
`infra/local/quadlet/verify-sec006-s5-toctou-barrier-ephemeral.sh`

### Entorno

- PostgreSQL 16.15.
- Podman rootless.
- Coordinador y dos bases destino efimeras.
- Publicacion exclusivamente en loopback.
- Tablas de control, fencing e historial simuladas.

### Resultados

1. El escritor inicia una transaccion RepeatableRead.
2. Comprueba epoch 1 mediante SELECT FOR UPDATE.
3. Mantiene el bloqueo durante el DDL y el
   registro del historial.
4. Se pierde la conexion del coordinador inicial.
5. Un sucesor adquiere el advisory lock.
6. La transferencia queda registrada como preparing.
7. La base B puede promocionarse, pero A permanece
   bloqueada por la transaccion antigua.
8. La promocion de A recibe SQLSTATE 55P03.
9. La generacion global no se activa prematuramente.
10. El escritor antiguo confirma antes del takeover.
11. Ambas bases pasan a epoch 2.
12. Se completa la transferencia global.
13. Los escritores cooperativos con epoch 1
    son rechazados.
14. Los escritores autorizados con epoch 2
    confirman DDL e historial.

### Evidencia

`SEC006-S5-E5-TOCTOU-BARRIER-LAB-PASS`

`SEC006-S5-EPHEMERAL-ISOLATION-PASS`

Codigo de salida: 0.

### Interpretacion

La barrera transaccional mantenida hasta COMMIT
impide completar el takeover mientras existe una
transaccion antigua cooperativa que retiene
el bloqueo de su base destino.

Esto contrasta con S5-E4, donde liberar el bloqueo
antes del DDL permitio confirmar cambios obsoletos
despues de activar una nueva generacion.

El resultado acredita la propiedad del laboratorio,
no una implementacion productiva.

### Restricciones pendientes

- El protocolo exige escritores cooperativos.
- No se han validado privilegios productivos.
- No se ha resuelto el COMMIT de resultado incierto.
- No se garantiza atomicidad entre bases.
- No se ha integrado la barrera en applyNext.
- No se han probado todas las formas de DDL.
- No se autoriza utilizar pg_authid como barrera.
- El comando apply permanece deshabilitado.

### Proximo experimento S5-E6

Inyectar perdida de respuesta durante COMMIT y
verificar la recuperacion mediante observacion
independiente del historial y del estado real.

No reintentar ciegamente una transaccion cuyo
resultado de confirmacion sea desconocido.

La recuperacion debe distinguir:
- Transaccion confirmada.
- Transaccion revertida.
- Resultado todavia no determinable.

No se autoriza despliegue persistente.

## Resultado experimental S5-E6A

**Fecha:** 2026-11-26.

**Estado:** POLITICA EXPERIMENTAL DE RECUPERACION VALIDADA.

Prueba:
`TestSEC006S5CommitResolutionEphemeral`

Ejecutor:
`infra/local/quadlet/verify-sec006-s5-commit-resolution-ephemeral.sh`

### Entorno

- PostgreSQL 16.15.
- Podman rootless.
- Cluster y bases exclusivamente efimeros.
- Puerto PostgreSQL limitado a loopback.
- DDL e historial simulados.

### Resultados

1. Una transaccion confirma correctamente.
2. La capa experimental oculta el ACK de COMMIT.
3. La observacion independiente reconoce el
   DDL y el historial confirmados.
4. La ausencia de cambios con una transaccion
   todavia abierta se clasifica indeterminate.
5. Un ROLLBACK confirmado y la ausencia de
   cambios habilitan retry_eligible.
6. La imposibilidad de observar impide reintentos.
7. La evidencia parcial o un checksum incorrecto
   impiden reintentos automaticos.

### Evidencia

`SEC006-S5-E6-RECOVERY-POLICY-LAB-PASS`

`SEC006-S5-EPHEMERAL-ISOLATION-PASS`

Codigo de salida: 0.

### Limites de la acreditacion

La perdida del ACK fue simulada artificialmente.
No se produjo una desconexion TCP durante COMMIT.

El clasificador es experimental y no esta
integrado en el migrador productivo.

La elegibilidad de reintento exige demostrar
que la transaccion original ha terminado.

La ausencia de DDL o historial en una observacion
aislada no prueba, por si sola, que la transaccion
original haya hecho ROLLBACK.

No se ha acreditado la resolucion de una
confirmacion de resultado incierto causada
por una desconexion real.

### Proximo experimento S5-E6B

Inyectar una interrupcion real de comunicacion
durante el proceso de COMMIT en un cluster
PostgreSQL exclusivamente desechable.

Observar independientemente:
- Estado final de la conexion original.
- DDL confirmado o ausente.
- Historial confirmado o ausente.
- Integridad entre DDL e historial.

No realizar reintentos automaticos cuando
el resultado sea indeterminado.

### Restricciones

El comando apply permanece deshabilitado.
No se autoriza despliegue persistente.
No se modifican migraciones oficiales.

## Resultado experimental S5-E6B

**Fecha:** 2026-11-26.

**Estado:** INTERRUPCIONES TCP VALIDADAS EN LABORATORIO.

Prueba:
`TestSEC006S5CommitTransportCutEphemeral`

Ejecutor:
`infra/local/quadlet/verify-sec006-s5-commit-transport-ephemeral.sh`

### Entorno

- PostgreSQL 16.15.
- Podman rootless.
- Bases y volumen efimeros.
- Puerto PostgreSQL restringido a loopback.
- DDL e historial simulados.
- Conexion TCP instrumentada mediante Go.

### Escenario A: respuesta perdida

1. Se ejecutan DDL e INSERT de historial
   en una misma transaccion.
2. El cliente transmite COMMIT.
3. El interceptor recibe bytes de respuesta,
   los descarta y cierra la conexion TCP.
4. El cliente recibe un error de transporte.
5. Se verifica la terminacion del backend.
6. Un observador independiente comprueba
   DDL e historial confirmados.
7. La politica clasifica el resultado como applied.

### Escenario B: envio de COMMIT impedido

1. Se ejecutan DDL e INSERT de historial
   en una misma transaccion.
2. El interceptor cierra la conexion antes
   de transmitir el mensaje COMMIT.
3. El cliente recibe un error de transporte.
4. Se verifica la terminacion del backend.
5. Un observador independiente comprueba
   ausencia de DDL e historial.
6. La politica permite retry_eligible
   solo tras acreditar la terminacion.

### Evidencia

`SEC006-S5-E6B-TCP-CUT-LAB-PASS`

`SEC006-S5-EPHEMERAL-ISOLATION-PASS`

Codigo de salida: 0.

### Interpretacion

Un error TCP durante COMMIT no determina
por si mismo si PostgreSQL confirmo o revirtio.

La recuperacion exige observacion independiente
y evidencia de terminacion de la transaccion.

No se permite reintentar ciegamente.

### Limitaciones

El interceptor descarta los primeros bytes
recibidos despues del envio de COMMIT.

No analiza formalmente el mensaje PostgreSQL
CommandComplete ni ReadyForQuery.

El ensayo no reproduce un corte arbitrario
durante el procesamiento interno del COMMIT.

La politica de recuperacion sigue siendo
experimental y no esta integrada en applyNext.

No se acredita todavia fencing productivo
ni seguridad frente a todos los fallos de red.

### Restricciones vigentes

- apply permanece deshabilitado.
- No ejecutar migraciones sobre bases persistentes.
- No modificar migraciones oficiales.
- No autorizar despliegue productivo.

### Proximo paso

Validar los limites del protocolo TCP instrumentado
y definir la integracion segura de recuperacion,
privilegios y fencing transaccional.

## Resultado experimental S5-E7B

**Fecha:** 2026-11-26.

**Estado:** FRONTERA DE PRIVILEGIOS VALIDADA
EN LABORATORIO.

Prueba:
`TestSEC006S5E7PrivilegeBoundaryEphemeral`

Ejecutor:
`infra/local/quadlet/verify-sec006-s5-privilege-boundary-ephemeral.sh`

### Entorno

- PostgreSQL 16.15.
- Podman rootless.
- Cluster y bases exclusivamente efimeros.
- Puerto PostgreSQL limitado a loopback.
- Roles, tablas e historial sinteticos.
- Principal privilegiado: superusuario efimero.

### Resultados

1. Un rol restringido no puede crear tablas
   en un esquema sin privilegio CREATE.
2. El mismo rol no puede insertar historial
   sin privilegio INSERT.
3. Tampoco puede modificar el epoch
   sin privilegio UPDATE.
4. Una lectura SELECT simple esta permitida.
5. SELECT FOR UPDATE se rechaza si faltan
   los privilegios requeridos.
6. Una sesion mantiene el advisory lock SEC-006.
7. Otra sesion privilegiada no adquiere ese lock.
8. Esa sesion ejecuta DDL directo de todos modos.
9. El principal privilegiado tambien modifica
   el fencing fuera del protocolo cooperativo.

### Evidencia

`SEC006-S5-E7-PRIVILEGE-BOUNDARY-LAB-PASS`

`SEC006-S5-EPHEMERAL-ISOLATION-PASS`

Codigo de salida: 0.

### Hallazgo E7-003

El advisory lock es cooperativo y no equivale
a un control de acceso SQL.

Los privilegios de PostgreSQL pueden restringir
DDL, modificaciones de historial y fencing.

Un principal con privilegios suficientes puede
omitir la coordinacion implementada en Go.

### Limites

El principal privilegiado del experimento es
un superusuario del cluster descartable.

No se han medido los permisos efectivos
de poliredi_owner en una instalacion real.

No se demuestra que un rol operativo de Poli-REDI
pueda explotar esta misma ruta.

El ensayo tampoco acredita fencing global
productivo entre distintas bases.

### Requisitos previos a produccion

- Separar credenciales operativas y migradoras.
- Limitar el acceso al principal migrador.
- Evaluar permisos efectivos, no solo GRANT aislados.
- Impedir que la aplicacion modifique fencing
  o historial sin autorizacion.
- Mantener bloqueo transaccional durante DDL.
- Resolver COMMIT incierto antes de reintentar.
- Alinear los contratos de principal del preflight
  y de withMigrationLock.
- Documentar que la coordinacion no restringe
  por si misma a los propietarios privilegiados.

### Proximo experimento S5-E7C

Aplicar la secuencia oficial de migraciones
en un PostgreSQL exclusivamente efimero y
examinar los permisos efectivos resultantes.

Verificar mediante pruebas negativas los
roles operativos y los propietarios de funciones.

No modificar migraciones SQL oficiales.

### Restricciones vigentes

El comando apply permanece deshabilitado.
No se autoriza despliegue persistente.
No se habilita fencing productivo.

## Resultado experimental S5-E7C1

**Estado:** ACL EFECTIVAS VALIDADAS PARCIALMENTE.

Ejecutor:
`infra/local/quadlet/verify-sec006-s5-e7c-effective-acl-ephemeral.sh`

### Entorno

- PostgreSQL 16 efimero.
- Inicializacion reutilizada del laboratorio REP-002.
- Migraciones oficiales aplicadas hasta PG16_0029.
- Consultas de catalogo y pruebas negativas mediante SET ROLE.
- Ninguna migracion oficial modificada.

### Resultados confirmados

1. poliredi_app no tiene CREATE sobre public.
2. poliredi_admin_executor es NOLOGIN y no es superusuario.
3. Su membresia administrativa permite SET ROLE
   sin herencia automatica ni ADMIN OPTION.
4. INFRA-007 restringe UPDATE y DELETE en auditorias.
5. poliredi_app no puede actualizar users.is_admin.
6. Cinco funciones SEC-006 tienen propietario
   y SECURITY DEFINER esperados.
7. Cuatro operaciones no autorizadas devuelven 42501.
8. poliredi_owner es superusuario en este laboratorio.

### Evidencia

`SEC006-S5-E7C1-PG16-0029-APPLIED`

`SEC006-S5-E7C1-EFFECTIVE-ACL-LAB-PASS`

### Hallazgo E7-004

La tabla public.sec006_schema_migrations NO estaba
provisionada en este laboratorio.

Por tanto, este experimento no acredita sus ACL,
propietario, integridad ni procedimiento de bootstrap.

La migracion PG16_0001 configura privilegios
predeterminados DML para poliredi_app.

Se debe comprobar si el rol que crea el historial
posee privilegios predeterminados que concederian
INSERT, UPDATE o DELETE a la aplicacion.

Esto es un riesgo potencial pendiente de reproduccion,
no una vulnerabilidad confirmada.

### Limitaciones

- SET ROLE no sustituye autenticacion independiente.
- El superusuario del laboratorio no representa
  necesariamente los privilegios de produccion.
- No se ha validado el historial SEC-006.
- No se ha acreditado fencing productivo.
- No se ha integrado la recuperacion de COMMIT incierto.

### Proximo experimento S5-E7C2

Identificar el bootstrap autorizado del historial.
Provisionarlo exclusivamente en PostgreSQL efimero.
Comprobar propietario, ACL efectivas y privilegios
predeterminados.
Ejecutar pruebas negativas de INSERT, UPDATE y DELETE
sobre el historial.

No modificar migraciones oficiales ni habilitar apply.

## Resultado experimental S5-E7C2

**Estado:** RIESGO DEFAULT ACL REPRODUCIDO Y
MITIGACION EXPERIMENTAL VALIDADA.

Ejecutor:
`infra/local/quadlet/verify-sec006-s5-e7c-history-acl-ephemeral.sh`

### Entorno

- PostgreSQL 16 efimero.
- Migraciones oficiales hasta PG16_0029.
- Objetos de prueba y tabla de historial experimental.
- Ninguna modificacion a migraciones oficiales.

### Hallazgo E7-005

PG16_0001 configura privilegios predeterminados
de SELECT, INSERT, UPDATE y DELETE para poliredi_app.

En el entorno reproducido, una tabla nueva creada
por poliredi_owner heredo esos cuatro permisos.

La insercion efectiva bajo poliredi_app tuvo exito.

Por tanto, un historial creado bajo el mismo contexto,
sin ACL explicitas, podria recibir permisos DML
incompatibles con su integridad.

### Mitigacion experimental

Se creo public.sec006_schema_migrations y se
revocaron ALL PRIVILEGES a PUBLIC y poliredi_app
dentro de una unica transaccion.

PostgreSQL confirmo conjuntamente CREATE y REVOKE.

El historial quedo bajo propiedad de poliredi_owner.

Las consultas de privilegios efectivos confirmaron
ausencia de permisos para:

- poliredi_app
- poliredi_admin_executor
- poliredi_sec006_identity_owner
- poliredi_sec006_admin_owner

Las pruebas negativas de INSERT, UPDATE y DELETE
de poliredi_app devolvieron SQLSTATE 42501.

El ejecutor administrativo tampoco pudo insertar.

El historial permanecio vacio tras las pruebas.

### Evidencia

`SEC006-S5-E7C2-DEFAULT-ACL-RISK-REPRODUCED`

`SEC006-S5-E7C2-APP-INSERT-PROBE-PASS`

`SEC006-S5-E7C2-ATOMIC-HISTORY-BOOTSTRAP-LAB-PASS`

`SEC006-S5-E7C2-HISTORY-ACL-PASS`

`SEC006-S5-E7C2-NEGATIVE-DML-PASS`

`SEC006-S5-E7C2-HISTORY-ACL-LAB-PASS`

### Limites

La mitigacion es un bootstrap de laboratorio.

No existe una migracion oficial aprobada
que provisione este historial.

No se ha demostrado su compatibilidad completa
con el preflight y el contrato de adopcion.

El principal poliredi_owner es superusuario
en este laboratorio.

El propietario o un principal privilegiado
puede seguir modificando el historial.

Los privilegios predeterminados permanecen
configurados para otras tablas nuevas.

No se ha acreditado fencing productivo.

### Proximo objetivo S5-E7C3

Definir y validar en PostgreSQL efimero
un contrato integral de bootstrap del historial.

Debe incluir:
- Identidad creadora y propietario esperado.
- Esquema y estructura exactos.
- ACL finales y privilegios predeterminados.
- Verificacion por el observador SEC-006.
- Compatibilidad con el historial de migraciones.
- Politica de credenciales de despliegue.
- Recuperacion ante COMMIT incierto.

No modificar migraciones oficiales ni habilitar apply.

## Resultado experimental S5-E7C3

**Estado:** OBSERVADOR ACL Y REGRESIONES APROBADOS
EN POSTGRESQL 16 EFIMERO.

### Hallazgo E7-006

El observador verificaba la estructura y el
propietario del historial, pero no comprobaba
explicitamente sus concesiones SQL.

Se incorporo verifySEC006HistoryACLTx para
rechazar GRANT a terceros, incluido PUBLIC,
tanto en la tabla como en sus columnas.

El error inicial SQLSTATE 22023 relacionado
con arreglos ACL vacios fue corregido.

### Pruebas de seguridad

- Historial valido sin concesiones externas: PASS.
- GRANT INSERT externo: rechazado.
- GRANT UPDATE de columna: rechazado.
- GRANT SELECT a PUBLIC: rechazado.
- Revocacion restaura la observacion: PASS.

### Regresiones historicas

- Adopcion: PASS, cinco subpruebas.
- Snapshot: PASS.
- Adaptador: PASS, seis subpruebas.
- Pruebas unitarias: PASS.
- Compilacion de integracion: PASS.
- Aislamiento PostgreSQL 16 efimero: PASS.

El fixture historico del adaptador se actualizo
a las cuatro restricciones estructurales vigentes.

El ejecutor prepara poliredi_app NOLOGIN
exclusivamente dentro del cluster descartable.

### Evidencias

`SEC006-S5-E7C3-OBSERVER-ACL-LAB-PASS`

`SEC006-S5-E7C3-HISTORICAL-REGRESSIONS-PASS`

`SEC006-S5-EPHEMERAL-ISOLATION-PASS`

Codigo de salida: 0.

### Limitaciones

La validacion ACL no sustituye el aislamiento
de credenciales privilegiadas.

El propietario puede operar fuera del protocolo
cooperativo.

No se ha autorizado bootstrap ni fencing global
para entornos persistentes.

No se ha acreditado esta regresion en PostgreSQL 17.

El comando apply permanece deshabilitado.
