# Poli-REDI - Roadmap de MVPs

## Objetivo del documento

Este documento define los MVPs incrementales de Poli-REDI, que implementa cada uno, su estado actual y los criterios para considerarlos cerrados.

Los MVPs organizan el proyecto desde una base tecnica funcional hasta una version institucional lista para entrega, validacion y despliegue.

## Principio de evolucion de requisitos

En Poli-REDI los MVPs no congelan permanentemente los requisitos de incrementos anteriores. Cada MVP funciona tambien como una instancia de validacion del dominio.

Un requisito aprobado puede refinarse cuando la implementacion, las pruebas o la observacion del caso de uso muestran una representacion mas adecuada, siempre que el cambio quede trazable.

El ciclo utilizado es:

`requisito -> implementacion -> validacion -> aprendizaje -> requisito refinado`

Una mutacion de requisito debe registrar:

- comportamiento anterior;
- motivo del refinamiento;
- comportamiento vigente;
- requisitos, casos de uso y backlog afectados;
- impacto sobre datos, API, frontend y pruebas;
- compatibilidad con incrementos posteriores.

Esto permite evolucionar el prototipo sin presentar una decision anterior como error cuando en realidad fue una hipotesis valida para un incremento previo.

### Decision de dominio 2026-08-20: reservas grupales

Durante MVP 2 se refino la regla que indicaba que una reserva confirmada debia regresar a `PENDING` si posteriormente bajaba del minimo de participantes.

La decision vigente separa dos dimensiones:

- `reservation.status`: ciclo de vida de la reserva;
- `groupCondition`: condicion operacional del grupo.

Por lo tanto:

- una reserva grupal nueva comienza `PENDING + PENDING_MINIMUM`;
- al alcanzar por primera vez el minimo cambia a `CONFIRMED + HEALTHY`;
- si posteriormente baja del minimo conserva `CONFIRMED` y cambia a `AT_RISK`;
- si recupera el minimo vuelve a `HEALTHY`;
- si llega al deadline en `PENDING` bajo el minimo, la solicitud se cancela con `MINIMUM_NOT_MET`; una reserva previamente `CONFIRMED` que queda `AT_RISK` no se cancela por ese proceso. La diferencia con la formulacion general de RF-022 queda registrada como decision pendiente.

La condicion `AT_RISK` permite que futuros incrementos de notificaciones reaccionen a riesgo, recuperacion y vencimiento sin degradar artificialmente el ciclo de vida persistido de la reserva.

## Resumen ejecutivo

| MVP | Nombre | Proposito | Estado |
| --- | --- | --- | --- |
| MVP 1 | Base tecnica funcional | Dejar frontend, backend, base de datos, autenticacion, seguridad minima y demo online operando con datos reales. | Reabierto para pulido final |
| MVP 2 | Flujo usuario completo | Permitir que un usuario normal consulte disponibilidad, solicite, confirme por participantes cuando corresponda, cancele y revise su informacion. | Avanzado; UX principal unificado |
| MVP 3 | Administracion institucional | Completar calendario institucional, bloqueos, recursos y gestion administrativa. | Cerrado tecnicamente para prototipo (2026-10-24) |
| MVP 4 | Entrega, calidad y soporte | Completar reportes, notificaciones, pruebas, documentacion y despliegue. | Cierre técnico local ratificado (2026-11-29); operación institucional pendiente |

## MVP 1 - Base tecnica funcional

### Proposito

Construir la base operativa del sistema: aplicacion web, API, base de datos real, autenticacion, seguridad minima y reglas criticas para que el sistema pueda ejecutarse localmente y en una demo online con datos persistidos.

### Implementa

- Backend Go/Fiber.
- Frontend Vue/Vite.
- PostgreSQL 16 como motor de persistencia vigente.
- Genealogia EV-011: PostgreSQL inicial -> Azure SQL intermedio -> PostgreSQL 16 vigente.
- Migraciones canonicas `PG16_*` bajo `database/postgres/migrations/`.
- Conexion backend mediante `pgx` y `DATABASE_URL`/variables `PG*`.
- Scripts T-SQL conservados temporalmente como legado, no como esquema vigente.
- Endpoint publico `/api/health`.
- Rutas protegidas con token Bearer.
- Autenticacion Microsoft Entra ID.
- Modo local de desarrollo controlado.
- Despliegue self-hosted con PostgreSQL, backend y Caddy/frontend en Podman Compose.
- Arranque del stack mediante systemd de usuario en Debian.
- Publicación HTTPS mediante Tailscale Funnel.
- Configuración privada fuera de Git y secretos externos de Podman.
- La demo Azure de julio se conserva como evidencia histórica de EV-011.
- CORS configurable por ambiente.
- Uso del usuario autenticado en operaciones protegidas.
- Creacion de reservas sin confiar en `userId` enviado por frontend.
- Cancelacion de reservas con permisos.
- Actividades reales desde base de datos.
- Limpieza de logs de depuracion.
- Revision de secretos y archivos `.env`.

### Backlog relacionado

- `BACK-001`
- `BACK-002`
- `BACK-003`
- `BACK-004`
- `BACK-005`
- `BACK-006`
- `BACK-007`
- `BACK-008`
- `BACK-009`
- `BACK-010`
- `BACK-011`
- `BACK-012`
- `BACK-013`
- `BACK-014`
- `BACK-015`
- `BACK-016`
- `BACK-017`
- `BACK-018`
- `BACK-019`
- `BACK-020`
- `BACK-021`
- `BACK-022`
- `BACK-023`
- `BACK-024`
- `AUTH-001`
- `AUTH-002`
- `API-003`
- `RES-001`
- `RES-002`
- `RES-009`
- `RES-010`
- `RES-011`
- `QA-001`
- `QA-002`
- `SEC-001`
- `SEC-002`
- `SEC-005`
- `DEPLOY-001`
- `DEPLOY-002`

### Requisitos relacionados

- `RF-001`
- `RF-002`
- `RF-006`
- `RF-008`
- `RNF-001`
- `RNF-002`
- `RNF-006`

### Estado actual

Reabierto para pulido final.

El MVP 1 ya esta funcional y desplegado como demo online, pero se reabre para aprovechar tiempo disponible y mejorar estabilidad, documentacion, seguridad ligera y evidencia de pruebas antes de considerarlo cerrado definitivamente.

### Pendientes de pulido final

Bloqueantes funcionales y de integridad:

- Verificar online la zona horaria de negocio ya implementada en frontend y backend (`RES-009`, en revision).
- Verificar desplegada la proteccion que impide al cliente controlar estados y transiciones (`RES-010`, en revision).
- Verificar desplegadas las reglas de duracion y horario operativo ya compartidas por API y UI (`RES-011`, en revision).
- Ampliar las pruebas backend actuales mas alla de reloj, estado, duracion y horario hacia permisos, conflictos y persistencia (`QA-001`).

Pulido visible y estabilidad transversal:

- Impedir seleccion de instalaciones no reservables antes del submit (`BACK-020`).
- Corregir header, campana y sidebar en mobile y teclado (`BACK-021`).
- Completar foco, Escape, labels y teclado en modales/calendario (`BACK-022`).
- Completar el 404 y revisar llamadas residuales de carga de usuario en vistas individuales; el bootstrap global de autenticacion y la eliminacion del flash de login ya estan implementados (`BACK-023`).
- Sanitizar respuestas de error internas (`SEC-005`).
- Validar responsive final del carrusel manual ya implementado (`BACK-018`).
- Hacer reproducible la instalacion limpia de `frontend/` y retirar duplicados muertos (`BACK-024`).
- Ampliar la base de regresion frontend, actualmente con 25 pruebas verificadas localmente el 2026-08-20, hacia componentes Vue, permisos, router y navegacion (`QA-002`).
- Automatizar la construcción y actualización de la imagen backend del stack Podman.
- Mantener el plan de corte desde Google Calendar antes de mover operacion real (`OPS-001`).

### Pulidos completados durante reapertura

- Separacion entre estado real y categoria temporal de reserva (`BACK-009`).
- Unificacion de tarjetas/listado de Mis Reservas e Historial (`BACK-010`).
- Unificacion de estados, filtros y vacios en vistas de reservas (`BACK-011`).
- Creacion del checklist manual de demo tecnica MVP 1 (`BACK-005`).
- Validacion de usuario del checklist de demo tecnica MVP 1 (`BACK-005`).
- Normalizacion de mensajes visibles y errores frecuentes (`BACK-006`).
- Rechazo backend de cancelacion de reservas finalizadas (`BACK-014`).
- Validacion de usuario del checklist productivo de modo desarrollo (`SEC-004`).
- Creacion de seed temporal separado para pruebas de hoy sin modificar `seed.sql` (`BACK-019`).
- Validacion de usuario del seed temporal de pruebas (`BACK-019`).
- Actualizacion de la guia operativa de despliegue y redeploy (`BACK-004`).
- Creacion de la base global de sistema visual (`BACK-007`).
- Aplicacion inicial del sistema visual en pantallas principales (`BACK-008`).
- Alineacion del formulario con datos realmente persistidos (`BACK-012`).
- Retiro de controles sin accion en disponibilidad (`BACK-013`).
- Unificacion del estado visual del modal (`BACK-015`).
- Sincronizacion del mini calendario (`BACK-016`).
- Seleccion de instalacion operable con teclado (`BACK-017`).
- Verificacion 2026-07-14 de build frontend, autorizacion basica y flujo Historial -> Detalle.
- Verificacion local 2026-07-20 de pruebas backend, 9 pruebas frontend de tiempo/agenda y build de produccion.
- Unificacion 2026-08-20 de Reservas e Historial en `ReservationsView.vue`.
- Retiro de `HistoryView.vue` y del modal de detalle duplicado de Disponibilidad.
- Reutilizacion de `ReservationForm.vue` para creacion y detalle.
- Confirmacion destructiva inline para cancelacion de reservas, sin `window.confirm`.
- Carrusel de recursos manual con navegacion a Disponibilidad filtrada.
- Filtros de recurso y disponibilidad incorporados a Disponibilidad.
- Bootstrap global de autenticacion con pantalla intermedia para entrada y cierre de sesion.
- Eliminacion del flash de Login durante la resolucion de sesion.
- Verificacion local 2026-08-20 de build frontend y 25 pruebas automatizadas.

### Criterio de cierre

El MVP 1 se considera cerrado definitivamente cuando backend, frontend y PostgreSQL funcionan juntos en un ambiente reproducible e integrado; la autenticacion protege rutas internas; las reservas usan usuario, estado, horario y zona temporal controlados por servidor; CORS permite solo origenes configurados; no existen secretos ni errores internos expuestos; existen pruebas reales para reglas criticas; y el flujo visible es coherente y operable en mobile, escritorio y teclado. La demo Azure SQL de julio se conserva como evidencia historica y no define el motor vigente.

## MVP 2 - Flujo usuario completo

### Proposito

Entregar una experiencia usable para el usuario normal, desde login hasta reserva, historial y configuracion de cuenta.

### Implementa

- Login y proteccion de rutas.
- Registro y validacion de RUT.
- Bloqueo de reserva para usuarios normales sin RUT.
- Modal obligatorio cuando falta RUT.
- Vista de disponibilidad con datos reales.
- Reservas visibles por dia seleccionado.
- Formulario de reserva con validaciones visibles.
- Seleccion de actividad desde catalogo aprobado.
- Mis Reservas.
- Detalle de reserva.
- Cancelacion de reserva propia.
- Historial de reservas integrado en el mismo modulo de Reservas mediante tabs controlados por URL.
- Filtros de historial por estado y fecha.
- Modal compartido de creacion y detalle mediante `ReservationForm.vue`.
- Confirmacion inline antes de cancelar una reserva.
- Filtros de disponibilidad por recurso y por existencia de bloques disponibles.
- Carrusel manual de recursos con navegacion contextual a Disponibilidad.
- Pantalla intermedia reutilizable para inicializacion y cierre de sesion.
- Talleres deportivos con inscripcion.
- Catalogo de recursos con datos reales.
- Filtros basicos de recursos en frontend.
- Imagenes configurables de recursos en catalogo y dashboard.
- Dashboard con datos reales.
- Configuracion de cuenta.
- Cierre de sesion redirigido a `/login`.
- Notificaciones basicas visibles.

### Backlog relacionado

- `AUTH-003`
- `AUTH-004`
- `RES-003`
- `RES-005`
- `RES-006`
- `RES-007`
- `RES-008`
- `RES-012`
- `UI-001`
- `UI-002`
- `UI-003`
- `UI-004`
- `UI-005`
- `UI-006`
- `UX-001`
- `UX-002`
- `UX-003`
- `API-002`
- `API-004`
- `API-006`

### Requisitos relacionados

- `RF-003`
- `RF-004`
- `RF-005`
- `RF-006`
- `RF-007`
- `RF-008`
- `RF-009`
- `RF-010`
- `RF-011`
- `RF-019`
- `RF-020`
- `RF-021`
- `RF-022`
- `HU-001`
- `HU-002`
- `HU-003`
- `HU-004`
- `HU-005`
- `HU-006`
- `HU-007`
- `HU-008`
- `HU-014`
- `HU-015`
- `CU-001`
- `CU-002`
- `CU-003`
- `CU-004`
- `CU-005`
- `CU-007`
- `CU-008`
- `CU-009`

### Estado actual

Avanzado funcionalmente. El flujo de usuario, las reservas grupales, la disponibilidad, la participacion autenticada y el historial cuentan con implementacion y pruebas. El cierre formal de MVP2 conserva verificaciones manuales y de ambiente objetivo descritas en `docs/15-checklist-cierre-mvp2.md`.

Actualizacion 2026-08-20:

- Reservas activas e historial comparten una misma vista.
- Inicio, Disponibilidad y Reservas reutilizan el patron de detalle.
- La cancelacion exige confirmacion inline.
- El carrusel de inicio es manual.
- Disponibilidad permite filtrar recursos.
- Las transiciones de autenticacion evitan mostrar Login mientras la sesion aun se esta resolviendo.
- Evidencia historica de 2026-08-20: 25 pruebas frontend correctas. El cierre MVP3 del 2026-10-24 registra 43 pruebas de utilidades y 73 de componentes Vue.

Incluye tambien una primera version funcional de talleres deportivos: listado de talleres activos, busqueda, cupos, estado de inscripcion e inscripcion protegida por RUT. La disponibilidad ya consume un endpoint sanitizado y muestra talleres como ocupacion recurrente; los recursos `OPEN_USE` operan como uso libre con intensidad de uso. El catalogo y dashboard ya pueden mostrar imagenes configuradas para recursos.

### Pendientes para cierre completo

Las capacidades principales de MVP2 estan implementadas. Los puntos
que permanecen abiertos corresponden principalmente a evidencia,
regresion y decisiones de alcance:

- Conciliar el checklist manual de reservas grupales, incluyendo la
  liberacion del horario tras `MINIMUM_NOT_MET`.
- Completar las comprobaciones integradas y en el ambiente objetivo
  exigidas por `docs/15-checklist-cierre-mvp2.md`.
- Revalidar los filtros administrativos de reservas (`API-002`) y
  su comportamiento con grandes volumenes.
- Registrar como capacidades implementadas los rangos de
  disponibilidad, bloqueos y detalle individual por ID
  (`API-004`, `API-006`), sin confundirlos con tareas nuevas.
- Resolver formalmente la discrepancia de RF-022: las reservas
  `CONFIRMED + AT_RISK` no se cancelan automaticamente al deadline,
  mientras que las `PENDING` bajo el minimo si se cancelan.
- Conservar para saneamiento transversal de MVP4 los ajustes
  pendientes de accesibilidad, responsive, pruebas y seguridad.

Los criterios anteriores de MVP2 permanecen como antecedente
de evolucion, pero no como funcionalidades totalmente ausentes.

### Criterio de cierre

El MVP 2 se considera cerrado cuando un usuario normal puede autenticarse, completar su perfil, consultar disponibilidad, cumplir la ventana y frecuencia, crear una solicitud con estado acorde al recurso, reunir mediante cuentas y mantener 10 participantes dentro del plazo, observar el bloqueo `PENDING` y su cancelacion al vencer, cancelar una reserva propia, revisar reservas/historial/recursos, inscribirse en talleres y operar sin errores visibles en los flujos principales.

## MVP 3 - Administracion institucional

### Proposito

Convertir Poli-REDI en una herramienta administrable por la institucion, con calendario completo, bloqueos, gestion de recursos y control de usuarios.

### Implementa

- Panel administrador base.
- Accesos administrativos solo para administradores.
- Menu administrativo oculto para usuarios normales.
- Listado de usuarios reales.
- Resumen administrativo de recursos y reservas.
- Reportes iniciales visibles para administradores.
- Cancelacion administrativa de reservas.
- Administracion de imagen, modo, capacidad y estado de recursos existentes.
- Administracion integral de sedes y recursos (EV-012),
  cerrada funcional y visualmente el 2026-10-16
  en el entorno de pruebas.
- Notificaciones internas asociadas a eventos de reservas.
- Administración prospectiva de políticas de reserva versionadas,
  incluida la configuración grupal por recurso.

### Backlog relacionado

- `ADMIN-001`
- `ADMIN-002`
- `ADMIN-003`
- `ADMIN-004`
- `ADMIN-005`
- `ADMIN-006`
- `NOTIF-001`
- `RES-004`
- `API-001`
- `API-005`
- `REP-001`
- `REP-003`

### Requisitos relacionados

- `RF-005`
- `RF-007`
- `RF-012`
- `RF-013`
- `RF-014`
- `RF-015`
- `RF-016`
- `RF-017`
- `RF-018`
- `RF-023`
- `RF-024`
- `RF-025`
- `RF-026`
- `HU-009`
- `HU-010`
- `HU-011`
- `HU-012`
- `HU-013`
- `HU-016`
- `HU-017`
- `HU-018`
- `HU-019`
- `CU-006`
- `CU-010`
- `CU-011`

### Estado actual

CERRADO TECNICAMENTE para el alcance del prototipo MVP3 (2026-10-24). La validacion institucional y la preparacion para produccion quedan fuera de este cierre.

### Avances cerrados y validados

- Integracion de bloqueos administrativos con el calendario
  validada mediante pruebas PostgreSQL 16 (2026-10-20).
- `ADMIN-004` cerrado el 2026-10-20:
  creacion, consulta y desactivacion de bloqueos,
  validacion backend/frontend y pruebas funcionales.
- `ADMIN-003` cerrado el 2026-10-16 para el alcance MVP3.
  Incluye administracion de sedes y recursos, filtros,
  integridad historica y validacion funcional y visual.
  No incluye eliminacion fisica ni traslado de recursos
  existentes entre sedes.
- Filtros backend de recursos por sede, tipo y estado
  implementados y validados como parte de `ADMIN-003` (`API-001`).

### Estado de modulos y seguimiento posterior

- `ADMIN-006` cerrado para MVP3: administracion versionada,
  configuracion grupal, historial y UX/UI aprobados.
  Refactorizacion arquitectonica diferida a `ARCH-V2-001`.
- `ADMIN-005` cerrado para el alcance del prototipo:
  programacion institucional, conflictos, resoluciones y
  notificaciones verificadas mediante pruebas y Funnel.
  Ratificacion institucional de EV-010 fuera del cierre tecnico.
- `ADMIN-002` cerrado: gestion de accesos, roles y auditoria.
- `API-005` implementado: autorizacion administrativa centralizada.
- Completar reportes desde vistas SQL e infracciones si corresponde (`REP-001`).
- `REP-003` cerrado: reservas vigentes, duraciones exactas y reportes habilitados en MVP3.

### Evidencia de avance 2026-10-20

- ADMIN-003: cierre funcional y visual documentado en backlog.
- ADMIN-004: cierre tecnico y funcional registrado en
  `docs/mvp3/cierre-4d-bloqueos.md`.
- ADMIN-005: seis pruebas institucionales PostgreSQL 16 aprobadas.
- El verificador aislado completo aprobo 17/17 pruebas.
- Las tres vistas institucionales aprobaron 18/18 pruebas Vue.
- La regresion manual integral sigue como seguimiento del prototipo.
- EV-010 adopta resolucion administrativa explicita para el prototipo.
  La ratificacion institucional definitiva permanece pendiente.
- Estado historico al 2026-10-20: MVP3 permanecia abierto.
  Posteriormente fue cerrado tecnicamente para el prototipo el
  2026-10-24, segun `docs/mvp3/cierre-mvp3-prototipo.md`.

Documento de auditoria:
`docs/mvp3/admin005-auditoria-20261020.md`

### Validacion integral del prototipo - 2026-10-24

- Backend MVP3, PostgreSQL 16 y Caddy operativos.
- Autenticacion de desarrollo deshabilitada.
- Rutas administrativas protegidas.
- Regresion funcional de los modulos administrativos confirmada por el responsable.
- 43 pruebas de utilidades frontend aprobadas.
- 73 pruebas de componentes Vue aprobadas.
- Build de produccion frontend aprobado.
- Publicacion GitHub verificada en feature/mvp3.

Seguimientos fuera del cierre tecnico:
- REP-001: ampliacion analitica e infracciones.
- REP-002: modulo de infracciones.
- NOTIF-001: evidencia especifica del ciclo completo de eventos, si aun no se ha registrado.
- EV-010: ratificacion institucional.
- Regresion y endurecimiento para produccion institucional.

### Criterio de cierre

El MVP 3 se considera cerrado cuando un administrador puede controlar disponibilidad institucional, resolver conflictos entre actividades, mantener el inventario oficial y sus politicas de reserva, administrar usuarios y visualizar informacion operacional sin
modificar datos directamente en base de datos. El cierre de ADMIN-003
incluye crear y mantener sedes y recursos desde la interfaz,
respetando permisos e integridad historica.

<!-- EV-012 2026-10-13 -->

### Decision de alcance MVP3 - EV-012

La administracion integral de sedes y recursos pasa de capacidad
pendiente a criterio funcional obligatorio para cerrar ADMIN-003.
La decision fue aprobada el 2026-10-13; por si sola no representaba
 evidencia de implementacion. Posteriormente `ADMIN-003` fue cerrado
 para el alcance MVP3, con pruebas y validacion funcional.
 Quedaron fuera los traslados de recursos entre sedes y el DELETE fisico.

## MVP 4 - Entrega, calidad y soporte

### Proposito

Completar los elementos de soporte necesarios para entregar, defender, probar y eventualmente desplegar Poli-REDI.

### Implementa

- Reportes administrativos.
- Infracciones.
- Ampliacion y automatizacion de las pruebas ya existentes de backend, frontend, PostgreSQL, seguridad e integracion.
- README actualizado.
- Arquitectura documentada.
- Flujo de reservas documentado.
- Requisitos, historias de usuario y casos de uso.
- Roadmap de MVPs.
- Guia de documentacion tecnica y legibilidad.
- Estrategia de despliegue.
- Preparacion backend para produccion.
- Mantenimiento y validacion de la demo vigente con PostgreSQL 16, Podman Compose, Caddy y Tailscale Funnel. La demo Azure es un antecedente historico EV-011.

### Backlog relacionado

- `REP-001`
- `REP-002`
- `DOC-001`
- `DOC-002`
- `DOC-003`
- `DOC-004`
- `DOC-005`
- `DOC-006`
- `DEPLOY-001`
- `DEPLOY-002`
- `SEC-002`
- `SEC-003`
- `SEC-004`

### Requisitos relacionados

- `RF-018`
- `RNF-003`
- `RNF-004`
- `RNF-005`
- `RNF-006`
- `RNF-007`

### Estado actual

Cierre técnico local ratificado el 2026-11-29,
sobre el commit `b0dd022`.

Regresiones Go, Vue y PostgreSQL 16 efímero PASS.
Validación en destino y autorización institucional
pendientes.

### Pendientes para cierre completo

**Nota de vigencia — 2026-11-29:** el listado
siguiente conserva el diagnóstico anterior.
No representa por sí solo los bloqueantes actuales
del cierre técnico local.

Los avances posteriores de REP-001, REP-002,
SEC-006, RF-022, BACK-021 y BACK-022
se consolidan en el acta final.

**Documentacion y trazabilidad:**

- Sincronizar requisitos, backlog, roadmap, arquitectura y flujo
  de reservas con el cierre tecnico MVP3.
- Actualizar README y documentacion de PostgreSQL, incluyendo
  las migraciones MVP3.
- Revisar los diagramas existentes en lugar de tratarlos
  automaticamente como no implementados.
- Actualizar la guia de despliegue para las imagenes y scopes MVP3.

**Calidad y seguridad:**

- Ampliar las pruebas automatizadas y definir CI reproducible.
- Corregir exposicion de errores internos HTTP (`SEC-005`).
- Registrar y atender la deuda de vinculacion de identidad
  institucional por correo (`SEC-006`).
- Revisar permisos efectivos PostgreSQL, especialmente auditorias.
- Completar accesibilidad, responsive y navegacion por teclado
  (`BACK-021`, `BACK-022`).
- Revalidar el cierre de seguridad de logs (`SEC-003`), sin
  asumir que una tarea historica sigue necesariamente abierta.

**Funcionalidad y operacion:**

- Completar el modulo de infracciones (`REP-002`) y la analitica
  pendiente (`REP-001`).
- Consolidar la evidencia de notificaciones (`NOTIF-001`).
- Estandarizar despliegues de backend con verificaciones y rollback,
  evitando la recreacion accidental de PostgreSQL.
- Resolver la discrepancia normativa RF-022.
- Formalizar institucionalmente EV-010 cuando corresponda.
- Ejecutar el corte Google Calendar (`OPS-001`) solamente cuando
  se planifique el paso a operacion institucional real.
- Diferenciar el cierre del prototipo de los controles adicionales
  exigibles para produccion institucional.

La refactorizacion integral `ARCH-V2-001` permanece diferida a V2.

### Criterio de cierre

El MVP4 se considerara cerrado para la entrega del prototipo cuando exista trazabilidad consistente entre requisitos, codigo y pruebas; documentacion vigente de arquitectura, instalacion y despliegue; riesgos tecnicos priorizados y tratados segun su criticidad; evidencia reproducible de validacion; y cumplimiento del alcance de reportes e infracciones acordado para el incremento. El cierre del prototipo no acredita por si solo la puesta en produccion institucional.

### Corte de seguimiento MVP4 — 2026-11-27

- REP-001: cinco criterios satisfechos; cierre funcional local.
- REP-002: cierre técnico local, con integración PostgreSQL
  y regresión frontend; habilitación operativa no autorizada.
- BACK-021 y BACK-022: validación funcional del prototipo.
- SEC-006: fase experimental congelada en `9ec0a3a`;
  migrador `apply` deshabilitado.
- QA: pruebas Go y `go vet` aprobadas; frontend 44 pruebas
  unitarias y 115 de componentes aprobadas; build PASS.
- CI: workflow versionado en `65be4c3`, publicado en GitHub.
  La ejecución remota `45925722135` no inició sus jobs
  por un bloqueo de facturación de la cuenta.
- Instalación y despliegue: guías existentes reconciliadas.
  No se acredita una instalación completa de MVP4, una
  restauración productiva ni un corte institucional.

El estado del incremento permanece en precierre técnico.
No se reabren automáticamente los módulos validados.
EV-010 y OPS-001 requieren decisiones institucionales.

Referencia: `docs/mvp4/cierre-tecnico-mvp4.md`.

### Ratificación final — 2026-11-29

<!-- MVP4-CIERRE-FINAL-20261129 -->

**Cierre técnico local MVP4 ratificado.**

Commit funcional: `b0dd022`.

Backend PASS; frontend 195/195 PASS;
PostgreSQL 16 efímero PASS.

Las condiciones productivas e institucionales
continúan pendientes.

Referencia:
`docs/mvp4/acta-cierre-final-2026-11-29.md`.

## Dependencias entre MVPs

MVP2 utiliza la base tecnica de MVP1. MVP3 amplia las capacidades administrativas sobre los flujos de reservas e infraestructura existentes. MVP4 consolida calidad, documentacion, seguridad, despliegue y funcionalidades complementarias sin reabrir automaticamente los modulos cerrados de MVP3.

## Cuatro incrementos tecnicos aprobados para politicas y solicitudes grupales

Estos incrementos no reemplazan los cuatro MVPs generales; ordenan `RES-012`, `RES-008` y `ADMIN-006` dentro de ellos:

1. **Versionado y reglas de solicitud:** politica inicial e inmutable por solicitud, ventana, frecuencia y liberacion al cancelar.
2. **Participantes y estado condicionado:** solicitante contado sin posibilidad de retiro, confirmaciones de terceros, bloqueo `PENDING` y transiciones por minimo.
3. **Plazo y vencimiento:** limite inclusivo, cancelacion bajo el minimo y resolucion antes de consultas o escrituras relevantes.
4. **Administracion:** lectura, configuracion, publicacion e historial administrativos operan con PostgreSQL y frontend; `ADMIN-006` esta cerrado para MVP3. Las correcciones excepcionales de reservas existentes permanecen diferidas.

`ADMIN-005` dispone de implementacion backend, frontend y pruebas de integracion; su alcance tecnico de prototipo fue cerrado en MVP3. `EV-010` conserva la ratificacion institucional pendiente y no condiciona el cierre tecnico ya documentado.

```mermaid
flowchart LR
  MVP1["MVP 1: Base tecnica funcional"] --> MVP2["MVP 2: Flujo usuario completo"]
  MVP2 --> MVP3["MVP 3: Administracion institucional"]
  MVP3 --> MVP4["MVP 4: Entrega, calidad y soporte"]
  MVP1 --> MVP4
```

## Estado recomendado de presentacion

### Presentable como demo funcional

El prototipo integra las funcionalidades principales de MVP1 y MVP2, junto con los modulos administrativos de MVP3 cerrados tecnicamente el 2026-10-24. Esta condicion permite presentar una demo funcional, pero no equivale a un despliegue institucional productivo.

La demo puede mostrar login Microsoft Entra ID, perfil/RUT, disponibilidad,
creación de reserva, mis reservas, cancelación, historial, dashboard y panel
admin base desde la URL pública de Tailscale Funnel.

### Presentable como sistema institucional completo

MVP 1, MVP 2 y MVP 3.

El calendario institucional, los bloqueos, la administracion de recursos y sedes y la gestion de usuarios estan implementados para el prototipo MVP3. Su operacion institucional definitiva requiere controles adicionales de seguridad, despliegue, validacion y decisiones institucionales.

### Presentable como entrega final de tesis/FIP

MVP 1, MVP 2, MVP 3 y MVP 4.

Para la entrega final quedan el cierre y consolidacion de documentacion, evidencia de calidad, seguridad prioritaria, despliegue reproducible y las funcionalidades pendientes segun el alcance aprobado de MVP4. Las pruebas y la documentacion existentes son una base ya implementada, no trabajo inexistente.

## Protocolo de mantenimiento

Este documento debe actualizarse cuando:

- Cambie el alcance de un MVP.
- Se complete una tarea que mueva el estado de un MVP.
- Se agregue una nueva funcionalidad relevante.
- Se cambie el orden recomendado de entrega.
- Se redefina lo necesario para demo, entrega institucional o entrega final.

Cada cambio debe mantenerse coherente con:

- `docs/07-backlog.md`
- `docs/08-requisitos-historias-casos-uso.md`
- Documentos tecnicos afectados dentro de `docs/`
