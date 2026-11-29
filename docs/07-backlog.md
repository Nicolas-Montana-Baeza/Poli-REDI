# Poli-REDI - Backlog maestro

<!-- MVP4-CIERRE-FINAL-20261129 -->

> **Actualización vigente — 2026-11-29:**
> MVP4 tiene cierre técnico local ratificado
> sobre `b0dd022`.
> Las entradas históricas mantienen su contexto.
> Referencia:
> `docs/mvp4/acta-cierre-final-2026-11-29.md`.


> **Nota EV-011 (2026-08-20):** este backlog contiene tareas cerradas durante la etapa Azure SQL de julio de 2026. Esas entradas se conservan como evidencia historica y no deben reinterpretarse como arquitectura vigente. PostgreSQL 16 es ahora la fuente de verdad. Las tareas nuevas deben usar migraciones `PG16_*`; los restos T-SQL se consideran deuda de migracion.

## Estado vigente consolidado - 2026-10-27

Este corte se basa en la implementacion MVP3 y los documentos
de cierre del prototipo.

**Documento principal de cierre técnico:**
`docs/mvp3/cierre-mvp3-prototipo.md`. Las secciones historicas y los
criterios de aceptacion originales se conservan como
antecedentes de trazabilidad.

**Cerrado tecnicamente para MVP3:**
`ADMIN-001`, `ADMIN-002`, `ADMIN-003`, `ADMIN-004`,
`ADMIN-005`, `ADMIN-006` y `REP-003`.

**Implementado, con evidencia o verificaciones adicionales
pendientes:** `RES-008`, `RES-009`, `RES-010`, `RES-011`,
`API-004`, `API-006`, `NOTIF-001`, `QA-001`, `QA-002`.

**Pendientes prioritarios de MVP4:**
`SEC-005`, `SEC-006`, `BACK-021`, `BACK-022`,
`REP-001`, `REP-002`, `OPS-001` y `INFRA-007`,
segun el alcance y las decisiones pendientes.

El cierre MVP3 no certifica un despliegue de produccion
institucional.

**Advertencia de identificadores:** `BACK-024` aparece dos
veces en este backlog: una tarea de instalacion frontend y
otra de retiro SQL Server legacy. Se conservan ambas
entradas por trazabilidad, pendientes de desambiguacion
controlada. No usar solo `BACK-024` sin indicar su titulo.

## Objetivo
Este backlog consolida las tareas reales detectadas durante la revision inicial, la migracion a Azure SQL Database y las primeras pruebas funcionales del frontend/backend.

La idea es usar este documento como base para crear issues en GitHub Projects o para delegar tareas puntuales a Codex.

## Estado base histórico verificado

Fecha base funcional: 2026-07-14. Evidencia automatizada actualizada: 2026-08-20.

Estado registrado en ese corte histórico:

- Backend Go/Fiber ejecutando localmente.
- Frontend Vue/Vite ejecutando localmente.
- Autenticacion con Microsoft Entra ID activa.
- Azure SQL Database configurada como base de datos objetivo.
- Demo online desplegada en Azure Static Web Apps y Azure App Service.
- Backend migrado desde PostgreSQL/pgx a SQL Server/go-mssqldb.
- Datos de recursos y reservas cargan desde Azure SQL.
- Ruta `/api/health` funciona como verificacion publica.
- Rutas protegidas requieren token Bearer.
- Vista `AvailabilityView` carga datos reales.
- Reservas activas e Historial comparten actualmente `ReservationsView.vue`; el historial se selecciona mediante `?tab=history` y reutiliza el mismo flujo de detalle.
- `npm run build` pasa en frontend.
- `npm test` ejecuto 25 pruebas correctamente en la verificacion local del 2026-08-20.
- `go test ./...` finaliza correctamente y ya incluye cobertura inicial del reloj de negocio; `QA-001` sigue abierto para ampliar los casos de reservas.
- El MVP 1 permanece reabierto: zona horaria, estado y horario/duracion estan implementados y probados localmente, pero requieren verificacion integrada/online; tambien faltan cobertura, seguridad de errores y coherencia responsive/accesible.

## Convenciones sugeridas

### Columnas del tablero

```txt
Backlog -> Ready for Codex -> In Progress -> Review -> Testing -> Done
```

### Labels sugeridos

```txt
frontend
backend
database
auth
reservas
disponibilidad
admin
reportes
documentacion
testing
bug
feature
refactor
codex-ready
needs-review
blocked
```

### Prioridades

- `P0`: bloquea funcionamiento base o provoca error critico.
- `P1`: necesario para MVP funcional.
- `P2`: mejora importante, no bloquea MVP.
- `P3`: mejora deseable o deuda tecnica menor.

---

# Hito 1 - Estabilizacion tecnica

## BACK-001 - Confirmar esquema Azure SQL desde cero

Prioridad: P0
Labels: `database`, `testing`, `needs-review`
Estado sugerido: Done

### Contexto

Los scripts `database/schema.sql`, `database/seed.sql` y `database/drop.sql` fueron migrados a Azure SQL Database. Ya cargan datos en el entorno actual, pero falta validar el flujo completo en una base limpia.

### Objetivo

Verificar que una base nueva pueda crearse desde cero usando los scripts actuales.

### Criterios de aceptacion

- [x] `database/drop.sql` puede ejecutarse sin fallar aunque no existan objetos.
- [x] `database/schema.sql` crea todas las tablas, indices, triggers y vistas.
- [x] `database/seed.sql` carga datos iniciales sin errores.
- [x] El backend conecta correctamente despues de la carga.
- [x] El frontend muestra recursos y reservas.

### Resultado de implementacion

- Se valido el flujo desde una base limpia usando `drop.sql`, `schema.sql` y `seed.sql`.
- La base queda operativa y el frontend/backend cargan datos reales.
- Se confirmo que el sistema puede poblar usuarios autenticados por Entra ID que existen en Azure pero aun no existen en Poli-REDI.

### Archivos relevantes

- `database/drop.sql`
- `database/schema.sql`
- `database/seed.sql`
- `backend/internal/database/database.go`

## BACK-002 - Limpiar logs de depuracion del frontend

Prioridad: P1
Labels: `frontend`, `refactor`
Estado sugerido: Done

### Contexto

Existen `console.log` y `console.error` usados durante la prueba inicial, especialmente en autenticacion, disponibilidad y dashboard.

### Objetivo

Eliminar logs de depuracion visibles en consola o reemplazarlos por manejo de errores amigable.

### Criterios de aceptacion

- [x] No quedan `console.log` de prueba en vistas y componentes.
- [x] Los errores esperados se muestran en UI cuando corresponda.
- [x] La consola del navegador no queda saturada durante uso normal.
- [x] `npm run build` sigue pasando.

### Resultado de implementacion

- Se eliminaron `console.error` y `console.warn` de autenticacion, callback y cliente API.
- `api.js` deja pasar la solicitud sin token cuando no puede obtenerlo; las rutas protegidas mantienen el error visible desde stores/vistas.
- `AuthCallbackView.vue` redirige a una pantalla segura si el callback falla, sin saturar la consola.
- Se limpio el servicio legado `frontend/src/services/authService.js` y se corrigio su import de `msalConfig`.
- `npm run build` pasa.

### Archivos relevantes

- `frontend/src/auth/msalConfig.js`
- `frontend/src/views/AvailabilityView.vue`
- `frontend/src/views/DashboardView.vue`
- `frontend/src/components/availability/AvailabilitySection.vue`
- `frontend/src/services/*.js`
- `frontend/src/stores/*.js`

## BACK-003 - Revisar documentacion historica PostgreSQL

Prioridad: P1
Labels: `documentacion`, `database`
Estado sugerido: Done

### Contexto

La documentacion inicial aun conserva menciones historicas a PostgreSQL y migracion pendiente. Algunas son utiles como trazabilidad, otras pueden confundir.

### Objetivo

Actualizar los documentos para diferenciar claramente estado historico, estado actual y decisiones definitivas.

### Criterios de aceptacion

- [x] `docs/00-revision-inicial.md` indica que Azure SQL ya esta implementado.
- [x] `docs/01-instalacion-y-ejecucion.md` prioriza Azure SQL y deja PostgreSQL solo como antecedente.
- [x] `docs/03-base-de-datos.md` queda como fuente principal del modelo actual.
- [x] No se exponen credenciales reales.

### Resultado de implementacion

- `docs/00-revision-inicial.md` quedo marcado como documento historico.
- `docs/01-instalacion-y-ejecucion.md` fue reemplazado por una guia vigente para Azure SQL, backend Go/Fiber y frontend Vue/Vite.
- `docs/02-arquitectura.md` documenta arquitectura, autenticacion, flujo de reserva y despliegue.
- `docs/03-base-de-datos.md` queda como referencia del modelo Azure SQL actual.

## BACK-004 - Pulir MVP 1 antes de cierre definitivo

Prioridad: P1
Labels: `documentacion`, `testing`, `security`, `deploy`, `codex-ready`
Estado sugerido: Done

### Contexto

El MVP 1 ya funciona y esta desplegado como demo online, pero se reabre para una ronda final de pulido tecnico antes de considerarlo cerrado definitivamente.

La idea no es agregar nuevas funcionalidades grandes, sino fortalecer la base: ejecucion local, despliegue, configuracion, seguridad minima, documentacion y pruebas de humo.

### Objetivo

Dejar el MVP 1 lo mas estable, demostrable y defendible posible.

### Criterios de aceptacion

- [x] README y documentos de instalacion reflejan el estado real actual.
- [x] La guia local permite levantar backend y frontend sin ambiguedades.
- [x] La guia de despliegue indica variables obligatorias y valores seguros.
- [x] Existe checklist de validacion MVP 1 antes de demo.
- [x] Se ejecuta o documenta resultado de `go test ./...`.
- [x] Se ejecuta o documenta resultado de `npm run build`.
- [x] Se revisa que no haya referencias activas a PostgreSQL como tecnologia vigente.
- [x] Se revisa que no haya secretos, passwords ni tokens en documentacion versionada.

### Resultado parcial

- `docs/10-guia-redeploy.md` fue reescrita como guia operativa de despliegue y redeploy.
- La guia separa escenarios: frontend, backend, variables `VITE_*`, base de datos y seed temporal.
- Se documentaron variables obligatorias locales y online, valores seguros para `DEV_AUTH_ENABLED`, `VITE_DEV_AUTH_ENABLED` y `CORS_ALLOWED_ORIGINS`.
- Se agrego checklist antes de publicar y problemas frecuentes.
- Queda pendiente la revision final de secretos en documentacion versionada antes del cierre definitivo.

### Archivos relevantes

- `README.md`
- `docs/01-instalacion-y-ejecucion.md`
- `docs/02-arquitectura.md`
- `docs/03-base-de-datos.md`
- `docs/09-mvps-roadmap.md`
- `docs/10-guia-redeploy.md`
- `backend/.env.example`
- `frontend/.env.example`

### Cierre de seguridad documental — 25-11-2026

<!-- BACK004-SECURITY-CLOSE-20261125 -->

**Estado: DONE — 8/8 criterios aprobados.**

Evidencia:

- Se inspeccionaron 36 archivos versionados de `docs/`.
- Se identificó una URL PostgreSQL con contraseña.
- Se confirmó que la contraseña era exclusivamente
  ficticia y nunca se utilizó operativamente.
- Se reemplazó el valor por un marcador explícito.
- Corrección registrada en el commit `6a8d303`.
- El escaneo posterior no encontró coincidencias
  en los patrones de secretos comprobados.

**Alcance:** revisión de documentación actual bajo
`docs/`, utilizando patrones definidos. No equivale
a una auditoría exhaustiva de secretos del repositorio
ni de todo el historial Git.

No fue necesario rotar credenciales operativas.

El cierre no modifica infraestructura ni autoriza
cambios en el entorno desplegado.

## BACK-005 - Checklist de demo tecnica MVP 1

Prioridad: P1
Labels: `testing`, `documentacion`, `deploy`
Estado sugerido: Validado por usuario

### Contexto

La demo online existe, pero conviene tener una lista repetible para validar que la base tecnica sigue operativa antes de una presentacion.

### Objetivo

Crear un checklist corto de pruebas de humo para MVP 1.

### Criterios de aceptacion

- [x] El checklist incluye validacion de `/api/health` local.
- [x] El checklist incluye validacion de `/api/health` online.
- [x] El checklist incluye validacion de login institucional o modo local segun ambiente.
- [x] El checklist incluye validacion de carga de recursos reales.
- [x] El checklist incluye validacion de carga de actividades reales.
- [x] El checklist incluye validacion de creacion de una reserva de prueba.
- [x] El checklist incluye validacion de cancelacion de una reserva de prueba.
- [x] El checklist incluye validacion de que un usuario normal no acceda a rutas admin.
- [x] El checklist incluye registro de fecha, ambiente y resultado de la ultima validacion.

### Resultado parcial

- Se creo `docs/12-checklist-demo-mvp1.md` con checklist manual para validacion local y online.
- El usuario confirmo que el checklist de demo MVP 1 ya fue validado.

### Evidencia reciente

- 2026-07-06: `go test ./...` ejecutado correctamente en backend.
- 2026-07-06: `npm run build` ejecutado correctamente en frontend.

### Archivos relevantes

- `docs/12-checklist-demo-mvp1.md`
- `docs/07-backlog.md`
- `docs/09-mvps-roadmap.md`

## BACK-006 - Normalizar mensajes y codificacion visible

Prioridad: P2
Labels: `backend`, `frontend`, `ux`, `refactor`, `codex-ready`
Estado sugerido: En revision de usuario

### Contexto

Durante revisiones se observaron textos con problemas de codificacion, por ejemplo acentos mostrados como caracteres rotos en algunos archivos.

### Objetivo

Revisar mensajes visibles de backend/frontend para que no aparezcan caracteres corruptos ni textos tecnicos innecesarios durante la demo.

### Criterios de aceptacion

- [x] No hay mensajes visibles con caracteres corruptos.
- [x] Errores frecuentes de autenticacion y reserva usan texto claro.
- [x] Los mensajes tecnicos quedan reservados para logs o `detail` cuando corresponda.
- [x] `npm run build` pasa.
- [x] `go test ./...` pasa.

### Resultado parcial

- Se corrigieron textos visibles sin acentos en login, header, menu de usuario, configuracion, historial, reservas y detalle de reserva.
- Los errores de red del frontend ahora muestran un mensaje claro cuando el backend no responde.
- Los errores de autenticacion y reserva del backend usan mensajes principales amigables y dejan detalles tecnicos en `detail` cuando corresponde.
- No se encontraron caracteres corruptos tipo `Ã`, `Â` o `�` en frontend/backend/documentacion.
- La tarea queda en revision de usuario hasta validar visualmente los textos en la app.

### Evidencia reciente

- 2026-07-08: `npm run build` ejecutado correctamente en frontend.
- 2026-07-08: `go test ./...` ejecutado correctamente en backend.

## BACK-007 - Crear base global de sistema visual MVP 1

Prioridad: P1
Labels: `frontend`, `ux`, `refactor`, `codex-ready`, `mvp1`
Estado sugerido: Done

### Contexto

El proyecto necesitaba una base global porque tarjetas, botones, estados, radios, colores y sombras se redefinian dentro de varios componentes con `<style scoped>`. Esa base ya existe en `frontend/src/assets/styles/variables.css` y `frontend/src/assets/styles/main.css`; queda pendiente la validacion visual final.

Esto provoca una sensacion de falta de unificacion visual, especialmente en pantallas del MVP 1 usadas para demo: login, layout, disponibilidad, formularios, estados y reservas.

### Objetivo

Crear una base global de estilos reutilizables sin redisenar la aplicacion completa ni romper los estilos existentes.

### Alcance sugerido para Codex

1. Definir tokens en `frontend/src/assets/styles/variables.css`.
2. Importar `variables.css` y `assets/styles/main.css` desde `frontend/src/style.css`.
3. Crear utilidades globales base en `assets/styles/main.css`.
4. Mantener los `<style scoped>` para layout especifico de cada componente.
5. No cambiar comportamiento funcional.

### Tokens minimos esperados

- Colores: fondo, superficie, texto principal, texto secundario, borde, primario, exito, advertencia, error.
- Radios: `sm`, `md`, `lg`, `xl`, `pill`.
- Sombras: tarjeta, modal, foco.
- Espaciado: escala simple para 4, 8, 12, 16, 20, 24, 32.
- Tipografia: tamanos base para titulo de pagina, titulo de seccion, cuerpo y ayuda.

### Clases globales minimas esperadas

- `.app-card`
- `.app-section-header`
- `.state-card`, `.state-card.error`, `.state-card.success`, `.state-card.warning`
- `.app-button`, `.app-button.primary`, `.app-button.secondary`, `.app-button.danger`
- `.form-field`
- `.form-error`
- `.app-badge`

### Criterios de aceptacion

- [x] `variables.css` contiene tokens reutilizables con nombres claros.
- [x] `style.css` importa la base global.
- [x] `main.css` contiene clases globales para tarjetas, botones, estados, campos y badges.
- [x] Los tokens reemplazan valores repetidos evidentes sin hacer un rediseño masivo.
- [x] No se eliminan estilos scoped necesarios para layout especifico.
- [x] `npm run build` pasa.

### Resultado parcial

- La base global existe, compila y cumple su objetivo estructural.
- Se ajustaron radios, sombras, pesos tipograficos y contraste para reducir una apariencia demasiado pesada.
- Se reemplazo el sidebar oscuro por una version clara y se aumento la viveza del color primario.
- Los defectos responsive y de componentes compartidos se siguen en `BACK-018`, `BACK-021` y `BACK-022`; no reabren la creacion de tokens.

### Archivos relevantes

- `frontend/src/style.css`
- `frontend/src/assets/styles/variables.css`
- `frontend/src/assets/styles/main.css`

## BACK-008 - Aplicar sistema visual global a pantallas MVP 1

Prioridad: P1
Labels: `frontend`, `ux`, `refactor`, `codex-ready`, `mvp1`
Estado sugerido: Partially Done

### Contexto

Una vez creada la base global de estilos, conviene aplicarla gradualmente solo a las pantallas y componentes visibles en la demo del MVP 1. El objetivo es mejorar consistencia sin abrir una refactorizacion visual enorme.

### Objetivo

Unificar el aspecto de tarjetas, botones, modales, estados y campos en el recorrido base del MVP 1.

### Alcance sugerido para Codex

Aplicar primero en:

- `LoginView.vue`
- `BlockedView.vue`
- `AppLayout.vue`
- `HeaderBar.vue`
- `Sidebar.vue`
- `AvailabilitySection.vue`
- `ReservationForm.vue`
- `ReservationsView.vue`
- `ResourcesView.vue`

### Reglas de implementacion

- Reemplazar duplicacion evidente por clases globales.
- Mantener estilos scoped para grillas, timeline, layout responsive y casos especiales.
- No cambiar copy funcional salvo textos tecnicos visibles.
- No introducir nuevas dependencias de UI.
- No rehacer la marca ni cambiar completamente la paleta.

### Criterios de aceptacion

- [x] Botones primarios, secundarios y de peligro se ven consistentes en el flujo base.
- [x] Tarjetas y estados de error/exito/advertencia comparten radios, bordes y colores.
- [x] Campos de formulario comparten altura, borde, foco y error.
- [x] Modales principales comparten overlay, superficie, sombra y botones.
- [x] La vista de disponibilidad conserva su layout y no pierde legibilidad.
- [ ] La UI sigue siendo responsive en mobile sin superposiciones ni controles fuera del viewport.
- [x] `npm run build` pasa.

### Resultado parcial

- Las pantallas principales usan la base global, pero el resultado visual sigue sujeto a revision del usuario.
- Se redujo la intensidad visual en login, header, sidebar, tarjetas de reserva y detalle.
- Se ajustaron botones, mini calendario y timeline de disponibilidad para que se vean mas consistentes y menos apagados.
- La revision de 2026-07-14 encontro quiebres en header, campana, sidebar, modales y carrusel. El cierre concreto queda repartido en `BACK-018`, `BACK-021` y `BACK-022`.

### Archivos relevantes

- `frontend/src/assets/styles/main.css`
- `frontend/src/assets/styles/variables.css`
- `frontend/src/views/LoginView.vue`
- `frontend/src/views/BlockedView.vue`
- `frontend/src/components/layout/AppLayout.vue`
- `frontend/src/components/layout/HeaderBar.vue`
- `frontend/src/components/layout/Sidebar.vue`
- `frontend/src/components/availability/AvailabilitySection.vue`
- `frontend/src/components/forms/ReservationForm.vue`
- `frontend/src/views/ReservationsView.vue`
- `frontend/src/views/ResourcesView.vue`

## BACK-009 - Separar estado real de categoria temporal de reserva

Prioridad: P1
Labels: `frontend`, `ux`, `reservas`, `refactor`, `mvp1`
Estado sugerido: Done

### Contexto

Durante la revision UX se detecto una ambiguedad conceptual: una reserva `CONFIRMED` podia mostrarse como `Confirmada` en Mis Reservas y como `Finalizada` en Historial. Esto es correcto solo si `Finalizada` se entiende como etiqueta visual derivada por tiempo, no como estado persistido.

Para una demo y defensa tecnica, conviene separar claramente:

- Estado real persistido: `PENDING`, `CONFIRMED`, `CANCELLED`, `REJECTED`, `EXPIRED`.
- Categoria temporal derivada: futura, en curso o pasada.
- Vista: Mis Reservas o Historial.
- Etiqueta UI: Confirmada, En curso, Finalizada, Cancelada, Pendiente.

### Objetivo

Evitar que "activa", "historica" o "finalizada" se traten como estados reales cuando son clasificaciones derivadas por fecha y contexto.

### Criterios de aceptacion

- [x] Existe una utilidad compartida para calcular fecha fin de reserva.
- [x] Existe una utilidad compartida para clasificar reserva como futura, en curso o pasada.
- [x] Historial usa clasificacion derivada para mostrar reservas pasadas o canceladas.
- [x] Mis Reservas de usuario normal muestra reservas accionables, no historicas.
- [x] La etiqueta `Finalizada` se deriva de `CONFIRMED` + fecha pasada.
- [x] El detalle usa la misma etiqueta visual que las listas.
- [x] `npm run build` pasa.

### Resultado de implementacion

- Se agregaron helpers compartidos en `frontend/src/utils/reservationTime.js`.
- `ReservationsView.vue` usa `isReservationHistorical`, `isReservationActionable` y `getReservationDisplayStatus` para los tabs activo e historico.
- `ReservationsView.vue` usa `isReservationActionable`, `isReservationCancelable` y `getReservationDisplayStatus`.
- `ReservationDetailView.vue` usa la misma regla de etiqueta visual y cancelacion.
- `npm run build` paso correctamente el 2026-07-07.

### Archivos relevantes

- `frontend/src/utils/reservationTime.js`
- `frontend/src/views/ReservationsView.vue`
- `frontend/src/views/ReservationDetailView.vue`

## BACK-010 - Unificar tarjetas/listado de Mis Reservas e Historial

Prioridad: P1
Labels: `frontend`, `ux`, `reservas`, `refactor`, `codex-ready`, `mvp1`
Estado sugerido: Done

### Actualizacion 2026-08-20

La unificacion se completo tambien a nivel de navegacion.

`ReservationsView.vue` concentra actualmente:

- reservas activas;
- historial mediante `?tab=history`;
- filtros historicos;
- apertura de detalle;
- cancelacion segun permisos.

La antigua `HistoryView.vue` fue eliminada. `/history` se conserva como redireccion al tab historico.


### Contexto

Mis Reservas e Historial son vistas hermanas: ambas muestran reservas con recurso, actividad, fecha, horario, duracion, estado visual y acceso al detalle. Sin embargo, hoy tienen estructuras y estilos distintos, lo que genera una sensacion de falta de coherencia visual.

La diferencia conceptual debe mantenerse:

- Mis Reservas: reservas accionables o vigentes para el usuario normal.
- Historial: reservas pasadas o canceladas.

Lo que debe unificarse es el lenguaje visual y la estructura de tarjeta.

### Objetivo

Crear un componente compartido para representar reservas en listas, reutilizable por los contextos activo e historico de `ReservationsView.vue` y por otras superficies como el dashboard.

### Alcance sugerido para Codex

1. Crear un componente reutilizable, por ejemplo `frontend/src/components/reservations/ReservationListCard.vue`.
2. Mover a ese componente la estructura visual comun de tarjeta.
3. Recibir por props la reserva, etiqueta visual, modo y flags de acciones.
4. Emitir eventos o usar slots para acciones como `Detalle`, `Ver detalle` y `Cancelar`.
5. Usar el componente desde los contextos activo e historico de `ReservationsView.vue`.

### Props/eventos sugeridos

- `reservation`
- `mode`: `active` o `history`
- `showCancel`
- `showUser`
- `detailTo`
- `cancelDisabled`
- `@cancel`
- `@open-detail`

### Criterios de aceptacion

- [x] Mis Reservas e Historial usan el mismo componente base de tarjeta.
- [x] Ambas vistas muestran los mismos datos principales con el mismo orden visual.
- [x] Las diferencias de accion se controlan por props o slots, no duplicando tarjeta completa.
- [x] El estado visual usa `getReservationDisplayStatus`.
- [x] La tarjeta conserva acceso a detalle desde ambas vistas.
- [x] La accion cancelar solo aparece donde corresponde.
- [x] La tarjeta es usable con teclado.
- [x] El responsive de ambas vistas queda consistente.
- [x] `npm run build` pasa.

### Resultado de implementacion

- Se creo `ReservationListCard.vue` como tarjeta compartida para listas de reservas.
- `ReservationsView.vue` usa la tarjeta compartida con accion de detalle y cancelacion.
- El tab historico de `ReservationsView.vue` usa la tarjeta compartida en modo historial, con el mismo acceso al detalle.
- `ReservationsPanel.vue` del dashboard tambien usa la tarjeta compartida para proximas reservas.
- Se retiro `components/dashboard/ReservationCard.vue` para evitar dos tarjetas de reserva conviviendo.
- Se redujo duplicacion de markup, badges, metadatos de fecha/hora/duracion y estilos de tarjeta.
- `npm run build` paso correctamente el 2026-07-07.

### Archivos relevantes

- `frontend/src/components/reservations/ReservationListCard.vue`
- `frontend/src/components/dashboard/ReservationsPanel.vue`
- `frontend/src/views/ReservationsView.vue`
- `frontend/src/utils/reservationTime.js`

## BACK-011 - Unificar estados, filtros y vacios en vistas de reservas

Prioridad: P2
Labels: `frontend`, `ux`, `reservas`, `refactor`, `codex-ready`, `mvp1`
Estado sugerido: Done

### Actualizacion 2026-08-20

Los estados activos e historicos utilizan la misma vista y los mismos helpers temporales.

Las reservas accionables se ordenan de forma ascendente y el historial de forma descendente. Los filtros de estado y fecha se mantienen solamente en el contexto historico.


### Contexto

Aunque exista una tarjeta compartida, Mis Reservas e Historial tambien deben coincidir en estados de carga, error, vacio, filtros y microcopy. Hoy cada vista define parte de esos patrones localmente.

### Objetivo

Alinear los estados visuales y de interaccion de las vistas relacionadas con reservas.

### Alcance sugerido para Codex

1. Revisar `state-card`, mensajes de carga, errores y vacios en ambas vistas.
2. Usar clases globales del sistema visual cuando existan.
3. Mantener filtros solo en Historial, pero con estilo coherente con formularios globales.
4. Alinear copy entre ambas vistas para que la diferencia sea conceptual, no accidental.

### Criterios de aceptacion

- [x] Mis Reservas e Historial usan el mismo estilo de carga, error, exito y vacio.
- [x] Los filtros de Historial usan estilo coherente con campos globales.
- [x] Los badges de estado son consistentes entre lista, historial y detalle.
- [x] El texto diferencia claramente reservas accionables e historicas.
- [x] Mobile mantiene filtros y tarjetas legibles a 360px de ancho.
- [x] `npm run build` pasa.

### Resultado de implementacion

- El contexto historico de `ReservationsView.vue` usa la base global para tarjetas y filtros.
- Mis Reservas, Historial y Proximas Reservas del dashboard quedan alineadas en tarjeta, estados y badges.
- El componente compartido mantiene layout responsive para tablets y mobile.
- `npm run build` paso correctamente el 2026-07-07.

### Archivos relevantes

- `frontend/src/views/ReservationsView.vue`
- `frontend/src/views/ReservationDetailView.vue`
- `frontend/src/assets/styles/main.css`
- `frontend/src/assets/styles/variables.css`

## BACK-012 - Alinear formulario de reserva con datos realmente persistidos

Prioridad: P1
Labels: `frontend`, `ux`, `reservas`, `bug`, `codex-ready`, `mvp1`
Estado sugerido: Done

### Contexto

La revision UX detecto que `ReservationForm.vue` pide "Participantes" y valida `participantsCount`, pero `AvailabilitySection.vue` no envia ese dato al backend y `CreateReservationRequest` tampoco lo recibe. Para MVP 1 esto genera una promesa falsa: el usuario entrega un dato que el sistema no guarda.

### Objetivo

Evitar que el formulario capture datos que no forman parte del contrato real de creacion de reservas en MVP 1.

### Alcance sugerido para Codex

1. Revisar `frontend/src/components/forms/ReservationForm.vue`.
2. Retirar u ocultar el campo `Participantes` del formulario de creacion para MVP 1.
3. Eliminar validaciones, errores y estado local asociados a `participantsCount` si ya no se muestran.
4. Mantener la capacidad del recurso como dato informativo solo si ya existe en `resource.capacity`.
5. Confirmar que el payload creado en `AvailabilitySection.vue` sigue coincidiendo con `CreateReservationRequest`.
6. No modificar base de datos ni backend en esta tarea; la persistencia real de participantes queda en `RES-008`.

### Criterios de aceptacion

- [x] El usuario no ve un campo de participantes si ese dato no se persiste.
- [x] No queda validacion visible ni bloqueo por `participantsCount` en MVP 1.
- [x] El payload de creacion contiene solo campos soportados por backend.
- [x] La UI sigue mostrando recurso, fecha, hora, duracion y actividad cuando corresponda.
- [x] `npm run build` pasa.

### Resultado de implementacion

- El formulario de MVP 1 ya no solicita participantes ni conserva validaciones asociadas.
- El payload visible coincide con el contrato actual de creacion.
- La confirmacion de participantes es obligatoria para recursos grupales por decision del 2026-07-20 y se mantiene separada en `RES-008` para MVP 2.
- 2026-07-14: `npm run build` ejecutado correctamente.

### Archivos relevantes

- `frontend/src/components/forms/ReservationForm.vue`
- `frontend/src/components/availability/AvailabilitySection.vue`
- `backend/internal/models/reservation.go`

## BACK-013 - Retirar controles visibles sin accion en disponibilidad

Prioridad: P1
Labels: `frontend`, `ux`, `disponibilidad`, `bug`, `codex-ready`, `mvp1`
Estado sugerido: Done

### Contexto

En la barra de disponibilidad existen controles que parecen interactivos pero no completan ninguna accion: el boton de fecha emite `open-calendar` sin listener en `AvailabilitySection.vue`, y el boton `Filtros` no abre ni aplica filtros. En una demo esto puede sentirse como funcionalidad rota.

### Objetivo

Eliminar o neutralizar controles que prometen acciones inexistentes en MVP 1.

### Alcance sugerido para Codex

1. Revisar `CalendarToolbar.vue` y su uso en `AvailabilitySection.vue`.
2. Quitar el boton `Filtros` si no se implementara en MVP 1.
3. Convertir el boton de fecha en texto/indicador no clickeable, o conectar una accion real si se decide usar el mini calendario.
4. Mantener los botones de dia anterior, dia siguiente y hoy.
5. Revisar responsive de la barra en mobile.

### Criterios de aceptacion

- [x] No hay botones visibles que no produzcan una accion clara en la toolbar de disponibilidad.
- [x] La fecha actual sigue visible en la toolbar.
- [x] Navegar dia anterior/siguiente/hoy sigue funcionando.
- [x] El layout mobile no queda con espacios vacios o botones fantasma.
- [x] `npm run build` pasa.

### Resultado de implementacion

- Se retiraron los controles de fecha/filtros que no completaban una accion.
- La navegacion por dia y la accion `Hoy` se mantienen operativas.
- 2026-07-14: validado en navegador y con build de produccion.

### Archivos relevantes

- `frontend/src/components/availability/CalendarToolbar.vue`
- `frontend/src/components/availability/AvailabilitySection.vue`

## BACK-014 - Rechazar cancelacion de reservas finalizadas en backend

Prioridad: P1
Labels: `backend`, `reservas`, `security`, `bug`, `codex-ready`, `mvp1`
Estado sugerido: Done

### Contexto

El frontend oculta la accion de cancelar cuando una reserva ya esta en el pasado. El backend ahora valida tambien la ventana temporal antes de cancelar, ademas de permisos y estado `CANCELLED`.

### Objetivo

Hacer que la regla "no se cancelan reservas ya finalizadas" exista en backend, no solo en la interfaz.

### Alcance sugerido para Codex

1. Revisar `backend/internal/services/reservations_service.go`.
2. Extender la consulta del repositorio para obtener `start_time` y `duration_minutes` junto con propietario/estado, o crear una funcion especifica.
3. En `CancelReservation`, calcular fecha/hora de termino y rechazar si ya paso.
4. Retornar un mensaje amigable, por ejemplo: `No puedes cancelar una reserva ya finalizada`.
5. Mantener permisos actuales: admin puede cancelar cualquier reserva no finalizada; usuario normal solo reservas propias.
6. Agregar o actualizar pruebas backend si aplica.

### Criterios de aceptacion

- [x] Backend rechaza cancelar reservas cuyo termino ya paso.
- [x] Backend conserva rechazo por reserva inexistente, sin permisos y ya cancelada.
- [x] Frontend muestra el error del backend si la API rechaza la cancelacion.
- [x] `go test ./...` pasa.

### Resultado de implementacion

- `GetReservationCancellationSnapshot` obtiene propietario, estado, inicio y duracion de la reserva.
- `CancelReservation` calcula el termino de la reserva y retorna `no puedes cancelar una reserva finalizada` si ya paso.
- La regla aplica tanto a usuarios normales como a administradores; los permisos existentes se mantienen.
- 2026-07-14: `go test ./...` finalizo correctamente sin pruebas descubiertas. Evidencia superada el 2026-07-20: ya existen casos reales; la ampliacion de cobertura continua en `QA-001`.

### Archivos relevantes

- `backend/internal/services/reservations_service.go`
- `backend/internal/repositories/reservations_repository.go`
- `backend/internal/handlers/reservations_handlers.go`
- `frontend/src/stores/reservations.js`

## BACK-015 - Unificar estado visual en modal de disponibilidad

Prioridad: P2
Labels: `frontend`, `ux`, `reservas`, `disponibilidad`, `refactor`, `codex-ready`, `mvp1`
Estado sugerido: Done

### Contexto

Historicamente el detalle de Disponibilidad mantenia una implementacion separada del estado visual. Actualmente el flujo fue unificado y `ReservationForm.vue` en modo `detail` reutiliza `getReservationDisplayStatus`, evitando etiquetas divergentes entre lista, detalle e inspeccion desde disponibilidad.

### Objetivo

Usar una sola regla de estado visual para reservas en todo el flujo MVP 1.

### Alcance sugerido para Codex

1. Mantener `getReservationDisplayStatus` como helper comun del detalle.
2. Evitar volver a introducir logica local de estado en modales alternativos.
3. Mantener tratamiento especial de talleres con etiqueta `Taller programado`.
4. Si se muestra badge de estado, usar clases compatibles con `app-badge` o estilos ya existentes.
5. Revisar copy de advertencia para cancelacion segun estado real.

### Criterios de aceptacion

- [x] La misma reserva muestra el mismo estado visual en lista, detalle e inspeccion desde disponibilidad.
- [x] Reservas `CONFIRMED` pasadas se ven como `Finalizada`.
- [x] Reservas en curso se ven como `En curso`.
- [x] Talleres siguen diferenciados como talleres programados.
- [x] `npm run build` pasa.

### Resultado de implementacion

- `ReservationForm.vue` en modo `detail` usa el helper compartido de estado visual.
- Lista, detalle e inspeccion desde disponibilidad conservan la misma etiqueta temporal.
- 2026-07-14: validado en navegador y con build de produccion.

### Archivos relevantes

- `frontend/src/components/forms/ReservationForm.vue`
- `frontend/src/utils/reservationTime.js`
- `frontend/src/views/ReservationDetailView.vue`
- `frontend/src/components/reservations/ReservationListCard.vue`

## BACK-016 - Sincronizar mini calendario con navegacion de dias

Prioridad: P2
Labels: `frontend`, `ux`, `disponibilidad`, `bug`, `codex-ready`, `mvp1`
Estado sugerido: Done

### Contexto

`CalendarMini.vue` mantiene `currentMonth` y `currentYear` como estado interno inicial. Si el usuario navega con dia anterior, dia siguiente u hoy desde `AvailabilitySection.vue`, el dia seleccionado cambia, pero el mini calendario puede quedar mirando otro mes.

### Objetivo

Mantener sincronizada la vista mensual del mini calendario con `selectedDate`.

### Alcance sugerido para Codex

1. Agregar un `watch` sobre `selectedDate` en `CalendarMini.vue`.
2. Parsear `selectedDate` de forma local y segura.
3. Actualizar `currentMonth` y `currentYear` cuando la fecha seleccionada cambie desde afuera.
4. Mantener navegacion manual de meses dentro del mini calendario.
5. Evitar regresiones con fechas pasadas deshabilitadas.

### Criterios de aceptacion

- [x] Al presionar `Hoy`, el mini calendario muestra el mes correspondiente a hoy.
- [x] Al navegar a un dia de otro mes, el mini calendario cambia a ese mes.
- [x] El dia seleccionado queda destacado correctamente.
- [x] Las fechas pasadas siguen deshabilitadas.
- [x] `npm run build` pasa.

### Resultado de implementacion

- `CalendarMini.vue` observa `selectedDate` y sincroniza mes y ano cuando cambia desde afuera.
- La navegacion manual y las fechas pasadas deshabilitadas se mantienen.
- 2026-07-14: build de produccion correcto.

### Archivos relevantes

- `frontend/src/components/availability/CalendarMini.vue`
- `frontend/src/components/availability/AvailabilitySection.vue`

## BACK-017 - Hacer accesible la seleccion de instalacion en formulario

Prioridad: P2
Labels: `frontend`, `ux`, `accessibility`, `reservas`, `codex-ready`, `mvp1`
Estado sugerido: Done

### Contexto

`ResourcePicker.vue` usa `div` clickeables para seleccionar instalaciones. Funciona con mouse, pero no expone semantica de boton ni estado seleccionado para teclado/lectores de pantalla.

### Objetivo

Mejorar accesibilidad ligera del formulario de reserva sin cambiar el diseno visual.

### Alcance sugerido para Codex

1. Cambiar cada `resource-card` interactiva a `<button type="button">`.
2. Mantener clases y layout actuales.
3. Agregar `aria-pressed` o equivalente para indicar seleccion.
4. Revisar foco visible y estado disabled si aplica.
5. Confirmar que seleccionar recurso sigue emitiendo `select`.

### Criterios de aceptacion

- [x] Las instalaciones se pueden seleccionar con teclado.
- [x] El foco visible es claro.
- [x] El estado seleccionado queda anunciado semanticamente.
- [x] La apariencia visual no cambia de forma disruptiva.
- [x] `npm run build` pasa.

### Resultado de implementacion

- Las tarjetas de instalacion usan controles `button` con semantica de seleccion.
- Se conserva el layout visual y existe foco visible para teclado.
- Los estados no reservables se cubren de forma separada en `BACK-020`.

### Archivos relevantes

- `frontend/src/components/forms/ResourcePicker.vue`

## BACK-018 - Pulir dashboard y carrusel de instalaciones MVP 1

Prioridad: P1
Labels: `frontend`, `ux`, `dashboard`, `visual`, `codex-ready`, `mvp1`
Estado sugerido: Implementado; validacion responsive pendiente

### Actualizacion 2026-08-20

El carrusel fue simplificado para eliminar movimiento automatico y duplicacion por loop.

Comportamiento vigente:

- desplazamiento horizontal manual;
- sin autoplay;
- soporte para mouse, touch y trackpad;
- controles laterales;
- tarjeta completa seleccionable;
- navegacion a `/availability?resource=<id>`;
- Disponibilidad interpreta el recurso enviado y lo deja seleccionado.

La tarea restante es validar visualmente el comportamiento responsive en los anchos objetivo; no queda pendiente redisenar el mecanismo del carrusel.


### Contexto

Durante el pulido final del MVP 1 se detecto que el dashboard perdio claridad visual: los accesos rapidos resultaban redundantes, el carrusel dejo de sentirse como carrusel horizontal y algunas imagenes se veian mal encuadradas.

### Objetivo

Dejar el dashboard inicial mas limpio, con instalaciones visibles en un carrusel horizontal elegante y sin accesos rapidos redundantes.

### Alcance sugerido para Codex

1. Eliminar o mantener fuera de la vista principal los accesos rapidos redundantes.
2. Mantener las acciones principales disponibles desde navegacion existente.
3. Mantener el carrusel como una banda horizontal de desplazamiento exclusivamente manual.
4. Evitar que la primera o ultima tarjeta quede cortada en desktop y mobile.
5. Permitir control mediante mouse, touch, trackpad y controles laterales sin depender de una barra de scroll visible.
6. No usar loop ni copias duplicadas de tarjetas.
7. No utilizar autoplay ni movimiento continuo.
8. Asegurar que las imagenes de recursos mantengan proporcion y encuadre consistente.
9. Evitar que el carrusel rompa el layout en mobile.

### Criterios de aceptacion

- [x] Los accesos rapidos redundantes no aparecen en el dashboard principal.
- [x] El carrusel se percibe como carrusel horizontal.
- [x] El carrusel no utiliza autoplay ni movimiento automatico.
- [x] El usuario puede desplazarse manualmente sin depender de una barra de scroll visible.
- [ ] La primera y ultima tarjeta no quedan cortadas al cargar en desktop o mobile.
- [ ] Los controles manuales producen un desplazamiento perceptible y estable.
- [x] No existen copias de loop que dupliquen enlaces.
- [x] No existe movimiento continuo que deba desactivarse mediante `prefers-reduced-motion`.
- [ ] Las imagenes de recursos se ven proporcionadas y consistentes.
- [ ] El dashboard mantiene buen aspecto en desktop y mobile.
- [x] `npm run build` pasa.

### Resultado parcial

- Se eliminaron los accesos rapidos del dashboard principal.
- El carrusel fue reemplazado por desplazamiento horizontal manual, sin autoplay ni loop.
- Se estabilizo la proporcion visual de las tarjetas de instalaciones.
- La revision de 2026-07-14 detecto una tarjeta inicial cortada en desktop, contenido parcial en mobile, controles manuales que compiten con la animacion y ausencia de reduccion de movimiento.
- La tarea permanece abierta hasta resolver esos puntos y repetir validacion visual en 360, 611 y 1440 px.

### Evidencia reciente

- 2026-07-14: `npm run build` ejecutado correctamente en frontend.

### Archivos relevantes

- `frontend/src/views/DashboardView.vue`
- `frontend/src/components/dashboard/FacilityCarousel.vue`
- `frontend/src/components/dashboard/FacilityCard.vue`

## BACK-019 - Crear seed temporal de pruebas sin modificar seed base

Prioridad: P2
Labels: `database`, `testing`, `demo`, `mvp1`
Estado sugerido: Validado por usuario

### Contexto

Para probar disponibilidad, reservas, bloqueos y actividades del dia actual se necesita un seed temporal con fechas de hoy, pero sin alterar `database/seed.sql`, que debe mantenerse como dato base estable.

### Objetivo

Agregar un archivo SQL temporal que pueda ejecutarse despues del seed normal para reemplazar datos demo por datos del dia de prueba.

### Criterios de aceptacion

- [x] `database/seed.sql` no queda modificado por el seed temporal.
- [x] Existe un archivo SQL separado para datos temporales de hoy.
- [x] El archivo temporal limpia datos demo dependientes antes de reinsertarlos.
- [x] Las reservas, participantes, bloqueos y actividades usan fecha de hoy para pruebas.
- [x] Se valida ejecutandolo en una base local despues de `drop -> schema -> seed`.

### Resultado de validacion

- Se creo `database/seed_today_temp.sql` como overlay temporal posterior al seed normal.
- El usuario confirmo que el seed temporal fue validado.

### Archivos relevantes

- `database/seed_today_temp.sql`

## BACK-020 - Impedir seleccion de instalaciones no reservables

Prioridad: P1
Labels: `frontend`, `ux`, `reservas`, `recursos`, `bug`, `codex-ready`, `mvp1`
Estado registrado previamente (historico): En revision

**Estado vigente (2026-11-25):** Cierre técnico local — 6/6 criterios.

**Evidencia vigente:** Existen reglas de elegibilidad en backend y controles de recursos.

**Seguimiento:** Confirmar bloqueo visual y teclado para todos los modos.

### Contexto

La disponibilidad y el selector del formulario muestran recursos inactivos, informativos o restringidos a administracion como si fueran seleccionables. El backend los rechaza al confirmar, pero el usuario ya recorrio un camino que parecia valido.

### Objetivo

Reflejar en la interfaz la misma elegibilidad que aplica el backend, manteniendolo como fuente final de verdad.

### Alcance sugerido para Codex

1. Crear o reutilizar un helper frontend que determine si un recurso es reservable para el rol actual segun `status` y `reservationMode`.
2. Aplicar el helper en `ResourcePicker.vue`, `ResourceTimeline.vue` y la apertura de `ReservationForm.vue`.
3. Mostrar recursos no reservables como deshabilitados, sin abrir el formulario ni emitir una seleccion valida.
4. Comunicar el motivo con copy breve: `No disponible`, `Solo administracion` o `Uso informativo`.
5. Mantener visibles los recursos si aportan contexto; no ocultarlos salvo que el patron actual ya lo requiera.
6. No relajar las validaciones backend existentes.

### Criterios de aceptacion

- [x] Un usuario normal no puede abrir el formulario desde un recurso inactivo, informativo o `ADMIN_ONLY`.
- [x] Un administrador conserva las acciones permitidas por las reglas actuales.
- [x] El estado deshabilitado se reconoce visualmente, por teclado y con `aria-disabled` o `disabled`.
- [x] Los recursos `OPEN_USE` mantienen su comportamiento de uso libre.
- [x] Un payload manipulado sigue siendo rechazado por backend.
- [x] `npm run build` pasa.

### Pruebas minimas

- Recurso activo y reservable permite abrir formulario.
- Recurso inactivo no abre formulario.
- Recurso informativo no abre formulario.
- Recurso solo administracion se bloquea para usuario normal.

### Archivos relevantes

- `frontend/src/components/forms/ResourcePicker.vue`
- `frontend/src/components/availability/ResourceTimeline.vue`
- `frontend/src/components/availability/AvailabilitySection.vue`
- `frontend/src/components/forms/ReservationForm.vue`

### Cierre técnico local — 25-11-2026

<!-- BACK020-LOCAL-CLOSE-20261125 -->

**Estado: DONE local — 6/6 criterios verificados.**

#### Implementación

- Elegibilidad centralizada según actividad, estado,
  modo de reserva y política vigente.
- Instalaciones no reservables visibles, identificadas
  y sin selección válida de horarios.
- Protección al abrir y enviar el formulario.
- Selección mediante controles nativos de teclado.
- Compatibilidad de RESERVABLE y OPEN_USE.
- ADMIN_ONLY e INFORMATIVE excluidos de las
  reservas particulares en MVP1.

#### Evidencia frontend

- Pruebas unitarias: 44/44 PASS.
- Pruebas de componentes: 93/93 PASS.
- Router y autenticación: 13/13 PASS.
- Total frontend: 150/150 PASS.
- ResourceTimeline: 12/12 PASS, incluidas
  en las 93 pruebas de componentes.
- npm run build: PASS.
- git diff --check: PASS.

#### Evidencia PostgreSQL 16

Prueba aislada con el trigger original PG16_0011
cargado en un esquema mínimo efímero.

- RESERVABLE y OPEN_USE: 2 inserciones permitidas.
- Recurso inactivo: rechazo P1002.
- ADMIN_ONLY: rechazo P1002.
- INFORMATIVE: rechazo P1002.
- Sede inactiva: rechazo P1002.
- UPDATE a ADMIN_ONLY: rechazo P1002.
- Persistencia final: solo 2 reservas válidas.
- Contenedor temporal: eliminado correctamente.

#### Alcance y limitaciones

Cierre técnico local. La prueba SQL utilizó un
esquema mínimo y no ejecutó toda la cadena HTTP/Go
ni la totalidad de las migraciones.

La accesibilidad cuenta con pruebas de componentes
y controles HTML nativos. La evaluación manual con
tecnologías de asistencia queda como verificación
complementaria previa al despliegue.

No se alteraron bases institucionales, migraciones,
Entra ID, Azure ni los experimentos SEC-006.
No constituye autorización de despliegue operativo.

## BACK-021 - Corregir shell responsive y controles globales

Prioridad: P1
Labels: `frontend`, `ux`, `responsive`, `accessibility`, `layout`, `codex-ready`, `mvp1`
Estado registrado previamente (historico): Ready for Codex

**Estado vigente (2026-10-27):** Pendiente de cierre.

**Evidencia vigente:** Brechas de responsive y orden de tabulacion identificadas.

**Seguimiento:** Verificar 320, 360, 611, 768 y 1440 px.

### Contexto

La revision en 360 px detecto que el saludo del header se superpone con la campana, el dropdown de notificaciones sale del viewport y el sidebar cerrado conserva enlaces enfocables fuera de pantalla. Ademas, `Ver todas` en la campana parece accionable pero no ejecuta ninguna accion.

### Objetivo

Hacer que el layout compartido sea estable, operable y coherente en todas las pantallas del MVP 1.

### Alcance sugerido para Codex

1. Ajustar el saludo para que pueda truncarse, ocultarse o cambiar de linea sin invadir acciones del header.
2. Limitar el dropdown de notificaciones al ancho disponible y mantenerlo dentro del viewport desde 320 px.
3. Retirar `Ver todas` mientras no exista destino, o conectarlo a una ruta funcional.
4. Impedir que enlaces del sidebar cerrado reciban foco; usar `inert`, desmontaje condicional o una estrategia equivalente.
5. Mantener cierre del sidebar al navegar y al activar el overlay en mobile.
6. Dejar un solo `h1` principal por pantalla; logo y saludo deben usar semantica secundaria.
7. Validar Dashboard, Disponibilidad, Mis Reservas, Historial, Recursos, Talleres y Reportes.

### Criterios de aceptacion

- [x] No hay superposiciones en 320, 360, 611, 768 y 1440 px.
- [x] La campana y el menu de usuario siempre permanecen visibles y utilizables.
- [x] El dropdown de notificaciones no sale del viewport.
- [x] No existen acciones visibles sin efecto dentro del header.
- [x] El sidebar cerrado no expone enlaces en el orden de tabulacion.
- [x] Cada pantalla tiene un unico encabezado principal anunciado como `h1`.
- [x] `npm run build` pasa.

### Archivos relevantes

- `frontend/src/components/layout/HeaderBar.vue`
- `frontend/src/components/layout/NotificationBell.vue`
- `frontend/src/components/layout/Sidebar.vue`
- `frontend/src/components/layout/AppLayout.vue`

### Cierre de validacion - 2026-11-22

**Estado: VALIDADO para MVP4.**

- Verificacion manual confirmada por el responsable.
- Pruebas unitarias frontend: 43/43 PASS.
- Pruebas de componentes: 73/73 PASS.
- Build de produccion: PASS.
- Responsive validado a 320, 360, 611, 768 y 1440 px.
- Navegacion, encabezado y controles visuales revisados.
- Alcance: validacion funcional del prototipo; no representa auditoria formal WCAG ni certificacion productiva.

## BACK-022 - Completar accesibilidad de modales y calendario

Prioridad: P1
Labels: `frontend`, `ux`, `accessibility`, `reservas`, `codex-ready`, `mvp1`
Estado registrado previamente (historico): Ready for Codex

**Estado vigente (2026-10-27):** Pendiente de cierre.

**Evidencia vigente:** Accesibilidad de modales y calendario requiere validacion transversal.

**Seguimiento:** Validar foco, Escape, teclado, etiquetas y anuncios.

### Contexto

Al abrir los modales de reserva o detalle, el foco permanece en el control de fondo. Los dialogos no declaran semantica completa, no atrapan foco ni garantizan cierre con Escape. Los inputs de fecha/hora y varios botones iconicos tampoco tienen nombre accesible asociado.

### Objetivo

Permitir completar el flujo critico de reserva y detalle con teclado y lectores de pantalla sin alterar el diseno visual.

### Alcance sugerido para Codex

1. Agregar `role="dialog"`, `aria-modal="true"` y titulo asociado a cada modal critico.
2. Mover el foco al primer control util al abrir, mantenerlo dentro del dialogo y devolverlo al disparador al cerrar.
3. Cerrar con Escape cuando la accion no este procesandose.
4. Asociar cada `label` con su input mediante `for`/`id` o estructura equivalente.
5. Agregar `aria-label` a navegacion anterior/siguiente y demas botones solo icono.
6. Convertir la seleccion de hora sobre timeline en una interaccion operable por teclado o proveer una alternativa equivalente.
7. Mantener errores con `role="alert"` o `aria-live` sin borrar el contexto del formulario.

### Criterios de aceptacion

- [x] El foco entra al modal, no escapa con Tab y vuelve al control de origen al cerrar.
- [x] Escape cierra los modales cuando no hay una operacion en curso.
- [x] Fecha, hora, duracion y actividad tienen nombre accesible.
- [x] Los botones iconicos del calendario anuncian su accion.
- [x] Se puede iniciar una reserva sin depender exclusivamente del mouse.
- [x] Los errores son anunciados y permanecen visibles.
- [x] `npm run build` pasa.

### Archivos relevantes

- `frontend/src/components/forms/ReservationForm.vue`
- `frontend/src/components/forms/DateTimePicker.vue`
- `frontend/src/components/availability/CalendarToolbar.vue`
- `frontend/src/components/availability/ResourceTimeline.vue`

### Cierre de validacion - 2026-11-22

**Estado: VALIDADO para MVP4.**

- Verificacion manual confirmada por el responsable.
- Pruebas unitarias frontend: 43/43 PASS.
- Pruebas de componentes: 73/73 PASS.
- Build de produccion: PASS.
- Navegacion por teclado, Escape y gestion del foco validadas manualmente.
- Etiquetas y errores accesibles revisados.
- Alcance: validacion funcional del prototipo; no representa auditoria formal WCAG ni certificacion productiva.

## BACK-023 - Estabilizar navegacion y carga de sesion

Prioridad: P1
Labels: `frontend`, `router`, `auth`, `performance`, `bug`, `codex-ready`, `mvp1`
Estado sugerido: Done

### Actualizacion 2026-08-20

Se implemento un bootstrap global de autenticacion mediante el store.

El estado `initialized` permite distinguir entre:

- sesion aun no resuelta;
- usuario autenticado;
- usuario anonimo.

`AuthLoadingScreen.vue` se reutiliza durante inicializacion, callback y cierre de sesion. El router evita mostrar prematuramente `/login` mientras la sesion se esta resolviendo.

Tambien se corrigio la transicion de logout para evitar el flash `Preparando tu cuenta` entre cierre y login.

Pendiente de esta tarea:

- revisar llamadas residuales a `loadAuthUser()` desde vistas individuales;
- completar/verificar el comportamiento 404;
- ampliar pruebas automatizadas especificas del router y bootstrap.


### Contexto

Una ruta inexistente deja el contenido principal vacio aunque existe `NotFoundView.vue`. Ademas, el router, el header y varias vistas pueden ejecutar `loadAuthUser()` durante la misma navegacion, generando consultas duplicadas y esperas innecesarias.

### Objetivo

Hacer que la navegacion protegida tenga una salida clara y una sola carga coordinada del usuario actual.

### Alcance sugerido para Codex

1. Registrar una ruta catch-all que muestre `NotFoundView.vue` sin romper las reglas de autenticacion.
2. Agregar cache de sesion e in-flight promise a `authStore.loadAuthUser()`, con opcion explicita de refresco.
3. Centralizar la carga inicial en el guard o store y retirar llamadas redundantes de componentes cuando no sean necesarias.
4. Mantener limpieza de sesion y cache al cerrar sesion o recibir un fallo de autenticacion.
5. Verificar que usuarios normales sigan sin acceder a rutas administrativas.

### Criterios de aceptacion

- [x] Una URL desconocida muestra una vista 404 con accion para volver.
- [x] Navegar entre vistas protegidas no dispara solicitudes duplicadas a `/api/me`.
- [x] Dos consumidores simultaneos comparten la misma promesa de carga.
- [x] Cerrar sesion invalida usuario y cache.
- [x] No se introducen bucles de redireccion.
- [x] `npm run build` pasa.

### Archivos relevantes

- `frontend/src/router/index.js`
- `frontend/src/stores/auth.js`
- `frontend/src/components/layout/HeaderBar.vue`
- `frontend/src/views/NotFoundView.vue`

### Cierre técnico local — 25-11-2026

<!-- BACK023-LOCAL-CLOSE-20261125 -->

**Estado: DONE — 6/6 criterios verificados localmente.**

Cambios implementados:

- Ruta catch-all con vista 404 y regreso al inicio.
- Caché de sesión y operación de carga compartida.
- Refresco explícito después del login.
- Invalidación de usuario y caché durante logout.
- Descarte de respuestas tardías después de logout.
- Protección de rutas administrativas conservada.

Evidencia automatizada:

- `npm test`: 43/43 PASS.
- `npm run test:components`: 81/81 PASS.
- `auth.test.js` y `index.test.js`: 13/13 PASS.
- `npm run build`: PASS.

**Total: 137 pruebas aprobadas.**

La concurrencia comparte la operación subyacente de
carga. Pinia puede envolver las promesas devueltas
por acciones, por lo que se verifica una sola solicitud
a `/api/me` y resultados equivalentes.

**Alcance:** pruebas locales con router y autenticación
simulados. No constituye una prueba end-to-end del
login Microsoft Entra ID en Azure.

No se modificaron PostgreSQL, Entra ID ni el entorno
desplegado. No se autoriza despliegue operativo.

## BACK-024 - Hacer reproducible la instalacion frontend y retirar duplicados muertos

Prioridad: P2
Labels: `frontend`, `dependencies`, `cleanup`, `build`, `codex-ready`, `mvp1`
Estado sugerido: Ready for Codex

### Contexto

`lucide-vue-next` esta declarado en el `package.json` de la raiz, pero el despliegue compila `./frontend`. El build local pasa porque existen dependencias instaladas en la raiz, lo que puede ocultar un fallo en una instalacion limpia. Tambien existen stores/composables vacios y un servicio de autenticacion duplicado que no forman parte del flujo real.

### Objetivo

Conseguir que `frontend/` sea instalable y compilable de forma independiente, reduciendo archivos que confunden a futuros agentes.

### Alcance sugerido para Codex

1. Declarar `lucide-vue-next` en `frontend/package.json` y actualizar `frontend/package-lock.json`.
2. Verificar desde una instalacion limpia que `npm ci` y `npm run build` funcionan dentro de `frontend/`.
3. Confirmar con busqueda de imports que los archivos vacios o duplicados no se usan antes de eliminarlos.
4. Retirar `frontend/src/stores/index.js` si conserva un router obsoleto no importado.
5. Mantener una sola implementacion de `authService` y corregir imports si fuera necesario.
6. No cambiar comportamiento funcional durante la limpieza.

### Criterios de aceptacion

- [ ] Todas las dependencias usadas por `frontend/src` estan declaradas en `frontend/package.json`.
- [ ] `npm ci` seguido de `npm run build` funciona dentro de `frontend/` sin depender de `node_modules` raiz.
- [ ] No quedan stores, composables, routers o servicios duplicados sin uso.
- [ ] El workflow de Azure sigue compilando `./frontend`.
- [ ] El diff no contiene refactors funcionales ajenos a la tarea.

### Archivos relevantes

- `package.json`
- `frontend/package.json`
- `frontend/package-lock.json`
- `frontend/src/stores/index.js`
- `frontend/src/stores/reservationStore.js`
- `frontend/src/composables/useReservations.js`
- `frontend/src/composables/useAvailability.js`
- `frontend/src/composables/useAuth.js`
- `frontend/src/services/authService.js`
- `frontend/src/auth/authService.js`

---

# Hito 2 - Autenticacion y usuario actual

## AUTH-001 - Usar usuario autenticado al crear reservas

Prioridad: P0
Labels: `frontend`, `backend`, `auth`, `reservas`, `bug`
Estado sugerido: Done

### Contexto

La vista de disponibilidad crea reservas con `userId: 2` fijo. Esto debe cambiar para usar el usuario autenticado obtenido desde `/api/me`.

### Objetivo

Crear reservas con el ID real del usuario autenticado.

### Criterios de aceptacion

- [x] El frontend obtiene el usuario actual desde el store de auth o `/api/me`.
- [x] `ReservationForm` o `AvailabilitySection` no usa `userId` fijo.
- [x] La reserva queda asociada al usuario autenticado en Azure SQL.
- [x] Si no hay usuario autenticado, se bloquea la accion y se muestra mensaje.
- [x] `npm run build` pasa.

### Resultado de implementacion

- `POST /api/reservations` toma el usuario desde el middleware de autenticacion y sobrescribe cualquier `userId` enviado por el cliente.
- `AvailabilitySection.vue` ya no envia `userId: 2`.
- El frontend carga el usuario autenticado antes de crear reservas.
- `PATCH /api/reservations/cancel` usa el usuario autenticado desde middleware; admin puede cancelar cualquier reserva y un usuario normal solo las propias.

### Archivos relevantes

- `frontend/src/components/availability/AvailabilitySection.vue`
- `frontend/src/stores/auth.js`
- `frontend/src/stores/reservations.js`
- `backend/internal/handlers/me_handler.go`

## AUTH-002 - Sincronizar datos Entra ID en tabla users

Prioridad: P1
Labels: `backend`, `auth`, `database`
Estado sugerido: Done

### Contexto

El modelo contempla `entra_oid` y `tenant_id`, pero el repositorio de usuarios actualmente crea/actualiza principalmente por email.

### Objetivo

Guardar `entra_oid` y `tenant_id` del token en `users` para trazabilidad y consistencia.

### Criterios de aceptacion

- [x] `GetOrCreateUserByEmail` recibe o actualiza `entra_oid` y `tenant_id`.
- [x] Usuarios existentes se actualizan sin duplicarse.
- [x] Se respeta email como identificador legible.
- [x] Se valida indice unico `(tenant_id, entra_oid)` si ambos existen.
- [x] `go test ./...` pasa.

### Resultado de implementacion

- `GetOrCreateUserByEmail` ahora retorna tambien `entra_oid` y `tenant_id`.
- Se agrego `UpdateUserEntraIdentity` para sincronizar identidad Microsoft sin duplicar usuarios.
- El middleware de Entra actualiza `entra_oid` y `tenant_id` despues de crear/leer el usuario por email.
- El modo local de desarrollo no persiste `dev-local` para evitar colisiones entre usuarios de prueba.

### Archivos relevantes

- `backend/internal/middleware/auth_middleware.go`
- `backend/internal/repositories/users_repoository.go`
- `backend/internal/models/user.go`
- `database/schema.sql`

## AUTH-003 - Manejo visual de usuario bloqueado

Prioridad: P1
Labels: `frontend`, `backend`, `auth`
Estado sugerido: Backlog

### Contexto

El backend puede devolver usuario bloqueado, pero falta una experiencia clara en el frontend.

### Objetivo

Mostrar una pantalla o mensaje claro cuando un usuario bloqueado intenta usar el sistema.

### Criterios de aceptacion

- [x] Si `/api/me` responde usuario bloqueado o 403, el frontend muestra mensaje claro.
- [x] El usuario no queda atrapado en redirecciones.
- [x] Existe opcion de cerrar sesion.
- [x] No se muestran pantallas internas a usuarios bloqueados.

### Resultado de implementacion

- `auth.js` conserva el estado HTTP del error de `/api/me`.
- El router redirige a `/blocked` cuando el usuario autenticado recibe 403.
- `BlockedView.vue` muestra un mensaje claro de cuenta bloqueada y permite cerrar sesion.
- El login local tambien envia a `/blocked` si el backend rechaza la cuenta por bloqueo.

## AUTH-004 - Solicitar y validar RUT de usuario

Prioridad: P1
Labels: `frontend`, `backend`, `database`, `auth`
Estado sugerido: Done

### Contexto

El sistema puede crear usuarios locales desde Microsoft Entra ID cuando existen en Azure pero no en Poli-REDI. Los usuarios normales deben registrar o confirmar su RUT para poder operar reservas. Los administradores no requieren RUT.

### Objetivo

Guardar RUT en `users`, validarlo en frontend/backend y bloquear reservas de usuarios normales sin RUT.

### Criterios de aceptacion

- [x] `users` incluye columna `rut`.
- [x] La base aplica validacion basica de formato si el RUT existe.
- [x] El backend valida RUT chileno con digito verificador.
- [x] `/api/me` retorna RUT del usuario autenticado.
- [x] Existe endpoint protegido para actualizar RUT del usuario autenticado.
- [x] Usuarios normales sin RUT no pueden crear reservas.
- [x] Administradores pueden operar sin RUT.
- [x] El frontend permite ingresar/actualizar RUT y muestra errores.

### Resultado de implementacion

- Se agrego `rut` a `dbo.users` y un indice unico filtrado para RUT no nulo.
- Se agrego validador backend de RUT con digito verificador.
- Se agrego `PATCH /api/me/rut`.
- `CreateReservation` rechaza usuarios normales sin RUT antes de crear la reserva.
- `SettingsView.vue` permite registrar o actualizar RUT con validacion frontend.
- La app muestra un modal obligatorio a usuarios normales sin RUT antes de permitir reservas.
- En modo desarrollo, el login local no-admin puede resetear RUT para probar el flujo de registro y confirmar cambios en base de datos.

## AUTH-005 - Corregir retorno posterior al login Microsoft

Prioridad: P0
Labels: `frontend`, `auth`, `entra`, `mvp1`
Estado vigente (2026-11-25): Cerrado funcionalmente (4/4, validacion Azure manual reportada)

### Contexto

Despues de autenticarse con Microsoft, MSAL podia devolver al usuario a `/login?...` porque conservaba la pagina desde la que comenzo el flujo. La sesion quedaba activa, pero era necesario quitar manualmente `/login` de la URL para entrar a la aplicacion.

### Criterios de aceptacion

- [x] El callback de Microsoft termina en la ruta interna solicitada o en `/`.
- [x] Nunca se conserva `/login`, `/auth/callback` ni `/blocked` como destino posterior al login.
- [x] Un usuario autenticado que abre `/login` es redirigido automaticamente.
- [x] El flujo funciona en Azure Static Web Apps con un usuario real de Entra ID.

### Resultado parcial (historico)

- Se configuro MSAL con `navigateToLoginRequestUrl: false` para mantener el control en `/auth/callback`.
- Se agrego sanitizacion del destino guardado en `redirectAfterLogin`.
- `LoginView` detecta una sesion valida y abandona automaticamente la pantalla de acceso.
- 2026-07-14: `npm run build` pasa.
- Seguimiento historico: validacion del flujo Microsoft en Azure, posteriormente reportada como satisfactoria el 25-11-2026.

### Archivos relevantes

- `frontend/src/auth/msalConfig.js`
- `frontend/src/auth/authService.js`
- `frontend/src/views/LoginView.vue`
- `frontend/src/views/AuthCallbackView.vue`

---

### Validacion tecnica local — 25-11-2026

<!-- AUTH005-LOCAL-20261125 -->

**Estado historico de la validacion local: 3/4 criterios; completado posteriormente 4/4.**

Se verifico mediante pruebas automatizadas:

- Retorno a rutas internas con query y fragmentos.
- Destino `/` cuando no existe ruta guardada.
- Rechazo de `/login`, `/auth/callback` y `/blocked`.
- Rechazo de destinos externos o relativos inseguros.
- Recuperacion de cuenta y perfil en callback simulado.
- Eliminacion de `redirectAfterLogin` tras el callback.
- Redireccion a `/blocked` ante HTTP 403.
- Presentacion de error cuando falla el callback.
- Redireccion automatica de `/login` para sesiones activas,
  cubierta por las pruebas existentes del router.

**Evidencia:**

- Commit `b52c95b`: pruebas dedicadas AUTH-005.
- Regresion frontend y compilacion Vite: PASS.
- Sin cambios en MSAL, Entra ID ni servicios funcionales.

**Comprobacion Azure prevista en esta etapa (realizada posteriormente):** verificar la version correspondiente
en Azure Static Web Apps y completar una autenticacion real
con una cuenta institucional de Entra ID, comprobando
destino solicitado, retorno al inicio y ausencia de bucles.

Las pruebas locales utilizan simulaciones de servicios:
no equivalen a una prueba end-to-end en Azure.
La evidencia de Azure fue reportada posteriormente y consta en el cierre funcional siguiente.

### Cierre funcional AUTH-005 — 25-11-2026

<!-- AUTH005-AZURE-CLOSE-20261125 -->

**Resultado: 4/4 criterios de aceptacion cumplidos.**

#### Validacion real en Azure Static Web Apps

El usuario reporto la ejecucion de las siguientes
comprobaciones con Microsoft Entra ID:

1. Retorno a la reserva solicitada: PASS.
2. Usuario autenticado sale de `/login`: PASS.
3. Destinos prohibidos rechazados: PASS.
4. Login sin destino termina en `/`: PASS.

**Observaciones reportadas:** ninguna.

#### Evidencia complementaria

- `b52c95b`: pruebas de callback y destinos seguros.
- `edeafec`: validacion tecnica local registrada 3/4.
- Pruebas de router, sesion y callback: PASS local.
- Compilacion frontend Vite: PASS.
- Validacion funcional Azure: 4 escenarios PASS,
  reportados manualmente por el usuario.

#### Alcance y limitaciones

Se acepta el cierre funcional con base en las
pruebas locales y la validacion manual reportada.

No se verificaron independientemente el dominio,
la identidad de la cuenta de prueba, el identificador
del build desplegado ni los registros de Azure.
Esta evidencia no constituye una auditoria
independiente del despliegue.

No se modificaron configuraciones de Entra ID,
servicios de autenticacion, base de datos ni SEC-006.

# Hito 3 - Disponibilidad y reservas

## RES-001 - Conectar actividad real al crear reserva

Prioridad: P1
Labels: `frontend`, `backend`, `reservas`
Estado sugerido: Done

### Contexto

El formulario permitia escribir una actividad/deporte, pero el payload usaba un valor fijo o no asociaba la actividad de forma real.

### Objetivo

Permitir seleccionar o resolver la actividad real al crear una reserva.

### Criterios de aceptacion

- [x] El backend expone listado de actividades activas o el frontend usa una fuente real.
- [x] El formulario permite seleccionar actividad.
- [x] El formulario limita actividades al catalogo aprobado para MVP 1.
- [x] No se usa `activityId` fijo.
- [x] La reserva creada queda asociada a la actividad correcta.
- [x] Se maneja estado sin actividades.

### Resultado de implementacion

- `GET /api/activities` entrega actividades activas desde Azure SQL.
- Para MVP 1, las actividades se seleccionan desde el catalogo existente en base de datos.
- `ReservationForm.vue` muestra un selector de actividades reales.
- `ReservationForm.vue` permite elegir una actividad del catalogo o dejar la reserva sin actividad especifica.
- `AvailabilitySection.vue` carga actividades junto con recursos/reservas y envia el `activityId` seleccionado.
- Si no existen actividades cargadas, el formulario permite dejar la reserva sin actividad especifica.

### Archivos relevantes

- `frontend/src/components/forms/ReservationForm.vue`
- `frontend/src/components/availability/AvailabilitySection.vue`
- `backend/internal/routes/routes.go`
- `backend/internal/handlers`
- `backend/internal/repositories`

## RES-002 - Implementar endpoint GET /api/activities

Prioridad: P1
Labels: `backend`, `database`, `reservas`, `feature`
Estado sugerido: Done

### Contexto

El modelo Azure SQL incluye `activities`; el backend necesitaba exponer una ruta para consultarlas desde el formulario de reserva.

### Objetivo

Crear endpoint protegido para listar actividades activas.

### Criterios de aceptacion

- [x] Existe `GET /api/activities`.
- [x] Retorna actividades activas ordenadas por nombre.
- [x] Maneja errores de base de datos.
- [x] Usa estructura handler/repository coherente con el backend actual.
- [x] `go test ./...` pasa.

### Resultado de implementacion

- Se agregaron `activity.go`, `activities_repository.go` y `activities_handlers.go`.
- La ruta quedo protegida igual que recursos y reservas.
- Las reservas creadas con actividad devuelven el nombre de actividad como titulo.

## RES-003 - Mostrar reservas solo del dia seleccionado en disponibilidad

Prioridad: P1
Labels: `frontend`, `disponibilidad`, `reservas`
Estado sugerido: Done

### Contexto

La grilla recibe todas las reservas. Se debe confirmar si `ScheduleGrid` filtra correctamente por `selectedDate`; si no, la vista puede mostrar datos incorrectos.

### Objetivo

Asegurar que la disponibilidad muestre solo los items recibidos para el dia seleccionado.

### Criterios de aceptacion

- [x] Al cambiar fecha se actualiza la grilla correctamente.
- [x] Reservas de otros dias no aparecen en la fecha actual.
- [x] Actividades institucionales de otros dias no aparecen en la fecha actual.
- [x] Se consideran hora de inicio y duracion.
- [x] Se documenta criterio de zona horaria.
- [x] `npm run build` pasa.

### Resultado de implementacion

- `ScheduleGrid.vue` filtra reservas por la fecha seleccionada.
- `ReservationBlock.vue`, `ResourceTimeline.vue` y `ReservationForm.vue` usan helpers comunes para representar fecha/hora.
- Las horas de reserva se interpretan actualmente como horario local de agenda; `RES-009` debe reemplazar esta convencion implicita por un contrato temporal explicito.
- La vista muestra el bloque reservado despues de crear una reserva y mantiene la validacion de solapamiento desde la base de datos.

### Archivos relevantes

- `frontend/src/components/availability/ScheduleGrid.vue`
- `frontend/src/components/availability/ReservationBlock.vue`
- `frontend/src/components/availability/AvailabilitySection.vue`
- `frontend/src/utils/businessTime.js`
- `frontend/src/utils/reservationRules.js`

## RES-004 - Integrar bloqueos y actividades programadas en calendario

Prioridad: P1
Labels: `frontend`, `backend`, `disponibilidad`, `database`, `codex-ready`, `mvp3`
Estado registrado previamente (historico): Partially Done

**Estado vigente (2026-10-27):** Implementado para disponibilidad del prototipo.

**Evidencia vigente:** La API integra reservas, bloqueos y programacion institucional.

**Seguimiento:** Mantener regresion y revisar criterios historicos.

### Contexto

La base incluye `availability_blocks`, `scheduled_activities` y la vista `vw_resource_calendar`. La disponibilidad ya combina reservas con actividades institucionales activas; todavia falta incorporar bloqueos y filtrar el contrato por rango.

### Objetivo

Mostrar en disponibilidad reservas, bloqueos y actividades institucionales.

### Criterios de aceptacion

- [ ] Backend expone datos de calendario por rango de fecha.
- [ ] Frontend distingue visualmente reserva, bloqueo y actividad programada; reserva y actividad ya estan resueltas.
- [ ] No se permite seleccionar horarios bloqueados; las actividades institucionales ya ocupan su rango.
- [x] Se muestra detalle al hacer clic en reservas y actividades institucionales.
- [x] Las reservas y actividades programadas provienen de Azure SQL.

### Resultado parcial

- `GetAvailabilityItems` combina reservas con `scheduled_activities` activas y genera una clave estable por tipo.
- Para usuarios normales, las actividades ocultan creador y titulo interno bajo `Actividad institucional`.
- Frontend diferencia `Programacion institucional`, muestra detalle y evita cancelarla como reserva.
- Pendiente: `availability_blocks`, filtros backend por fecha/rango y pruebas automatizadas.
- 2026-07-14: `go test ./...` y `npm run build` pasaron sin pruebas backend descubiertas. Evidencia superada el 2026-07-20: backend ya ejecuta casos reales.

### Archivos relevantes

- `backend/internal/models/availability_item.go`
- `backend/internal/repositories/scheduled_activities_repository.go`
- `backend/internal/services/reservations_service.go`
- `backend/internal/handlers/reservations_handlers.go`
- `frontend/src/components/availability/ReservationBlock.vue`
- `frontend/src/components/forms/ReservationForm.vue`

## RES-005 - Mejorar validaciones del formulario de reserva

Prioridad: P1
Labels: `frontend`, `reservas`, `ux`
Estado sugerido: Done

### Contexto

El formulario valida campos obligatorios de forma basica, pero no muestra mensajes por campo ni valida rangos de duracion con claridad.

### Objetivo

Agregar validaciones visibles antes de enviar reserva.

### Criterios de aceptacion

- [x] Muestra error si falta recurso.
- [x] Muestra error si falta fecha.
- [x] Muestra error si falta hora.
- [x] Valida duracion mayor a 0.
- [x] Bloquea fechas y horarios pasados en frontend y backend.
- [x] El formulario de creacion no solicita un conteo manual de participantes; las reservas grupales gestionan participantes mediante cuentas autenticadas y codigo de invitacion (`RES-008`).
- [x] Deshabilita boton mientras se crea la reserva.
- [x] Muestra error devuelto por backend sin cerrar modal.

### Resultado de implementacion

- `ReservationForm.vue` valida recurso, fecha, hora y duracion antes de enviar.
- Los campos invalidos muestran mensajes visibles y estado visual de error.
- El boton de confirmacion queda bloqueado mientras se crea la reserva o no hay recursos cargados.
- Los errores de backend se mantienen visibles dentro del modal sin cerrarlo.
- `CalendarMini.vue` resalta el dia seleccionado y diferencia el dia actual.
- `AvailabilitySection.vue` bloquea seleccion de horarios pasados antes de abrir el formulario.
- `ReservationForm.vue` evita confirmar reservas con fecha u hora pasada aunque el usuario edite manualmente.
- `reservations_service.go` rechaza reservas en el pasado desde backend.
- 2026-07-08: `npm run build` pasa.
- 2026-07-08: `go test ./...` paso; al 2026-07-14 aun no existian archivos de prueba. Evidencia superada el 2026-07-20: backend ya ejecuta casos reales.
- La politica completa de zona horaria, duraciones permitidas y jornada se separa en `RES-009` y `RES-011`.

## RES-006 - Implementar vista Mis Reservas

Prioridad: P1
Labels: `frontend`, `reservas`, `feature`
Estado sugerido: Done

### Contexto

`ReservationsView.vue` lista reservas reales. Para usuarios normales muestra solo reservas propias; para administradores muestra todas las reservas del sistema.

### Objetivo

Crear una vista donde el usuario vea sus reservas.

### Criterios de aceptacion

- [x] Muestra reservas del usuario autenticado.
- [x] Si el usuario es administrador, muestra todas las reservas.
- [x] Muestra recurso, actividad, fecha, hora, duracion y estado.
- [x] Tiene estados de carga, error y vacio.
- [x] Permite ir al detalle de una reserva.
- [x] Usa datos reales del backend.
- [x] `npm run build` pasa.

### Resultado parcial

- `GET /api/reservations/mine` lista reservas del usuario autenticado.
- `GET /api/reservations` permite que la vista admin cargue todas las reservas.
- `ReservationsView.vue` ya no muestra `Proximamente...`.
- `ReservationsView.vue` cambia titulo, mensaje vacio y fuente de datos segun rol.
- La vista permite cancelar reservas propias disponibles.
- `ReservationDetailView.vue` permite revisar una reserva desde `/reservations/:id`; admin puede abrir reservas del listado global.

### Archivos relevantes

- `frontend/src/views/ReservationsView.vue`
- `frontend/src/stores/reservations.js`
- `frontend/src/services/reservations.service.js`

## RES-007 - Implementar cancelacion de reservas desde frontend

Prioridad: P1
Labels: `frontend`, `backend`, `reservas`
Estado sugerido: Done

### Actualizacion 2026-08-20

El flujo frontend de cancelacion fue unificado.

`ReservationForm.vue` controla la presentacion y la confirmacion destructiva inline, mientras que la vista padre/store conserva la responsabilidad de ejecutar la mutacion.

Comportamiento vigente:

- no se usa `window.confirm`;
- no se abre un modal sobre otro modal;
- el usuario puede volver sin cancelar;
- la cancelacion requiere confirmacion explicita;
- la vista padre no vuelve a solicitar confirmacion;
- el detalle compartido se reutiliza en los principales accesos.

Las restricciones de estados y autorizacion del backend se documentan y prueban en los items de integridad correspondientes, por lo que no mantienen `RES-007` abierto.


### Contexto

Existe `PATCH /api/reservations/cancel`; ya usa usuario autenticado en backend, pero falta conectar un flujo visual completo desde la interfaz.

### Objetivo

Permitir cancelar reservas desde la interfaz usando el usuario autenticado.

### Criterios de aceptacion

- [x] No se usa `requestedByUserId` fijo.
- [x] El backend determina usuario desde token o valida contra usuario autenticado.
- [x] La UI pide confirmacion fuerte antes de cancelar.
- [x] La reserva cambia a estado `CANCELLED`.
- [x] El resultado queda reflejado en el estado visible y los errores permanecen dentro del contexto.
- [x] La lista se actualiza sin recargar toda la app.

### Resultado parcial

- Los bloques de reserva en disponibilidad son seleccionables.
- Al seleccionar una reserva se reutiliza `ReservationForm.vue` en modo `detail`.
- Admin puede cancelar cualquier reserva; usuario normal solo ve accion de cancelacion para reservas propias.
- El modal muestra errores del backend si la cancelacion falla.
- Al cancelar, la grilla se refresca y el bloque desaparece de la disponibilidad activa.
- La cancelacion usa confirmacion destructiva inline dentro del mismo modal, sin `window.confirm` ni modal sobre modal.

## RES-008 - Persistir participantes de reserva y validar capacidad

Prioridad: P0
Labels: `frontend`, `backend`, `database`, `reservas`, `ux`, `needs-architecture`, `mvp2`
Estado registrado previamente (historico): Partially Done

**Estado vigente (2026-10-27):** Implementado parcialmente respecto del alcance normativo completo.

**Evidencia vigente:** Participantes, PENDING, CONFIRMED, AT_RISK y vencimiento de PENDING implementados.

**Seguimiento:** Evidencia manual pendiente y discrepancia RF-022.

### Contexto

El usuario confirmo el 2026-07-20 que Cancha 1, 2 y 3 corresponden formalmente a multicancha 1, 2 y 3. Cada solicitud requiere al menos 10 usuarios con cuenta, incluido el solicitante. La solicitud `PENDING` bloquea el horario y consume la oportunidad semanal. Las confirmaciones pueden registrarse o retirarse hasta exactamente una hora antes inclusive, valor configurable. Si vence bajo el minimo, se cancela, libera el horario y deja de consumir la oportunidad.

El flujo grupal ya registra participantes persistidos y no confirma todas las reservas inmediatamente. Una reserva de recurso grupal nace en `PENDING`, registra al solicitante como primer participante y pasa a `CONFIRMED` cuando alcanza el minimo.

Durante MVP 2 la regla fue refinada deliberadamente: una reserva que ya alcanzo el minimo conserva `reservation.status = CONFIRMED` si posteriormente pierde participantes y pasa a `groupCondition = AT_RISK`. Esta separacion entre ciclo de vida y condicion grupal reemplaza la regla anterior que hacia regresar a `PENDING`.

La tarea permanece parcial por vencimiento automatico, liberacion asociada de la oportunidad semanal, integracion completa de recuperacion y notificaciones.

### Objetivo

Registrar confirmaciones de participantes unicos, mantener la solicitud grupal en `PENDING` bajo el minimo y confirmarla automaticamente al alcanzar 10 confirmaciones validas, sin permitir que el cliente controle el estado o el conteo.

### Alcance funcional aprobado

1. Aplicar la regla a multicancha 1, 2 y 3, identificadas como Cancha 1, 2 y 3 en el inventario.
2. Registrar cada participante mediante su cuenta, sin duplicados, incluyendo al solicitante dentro del conteo.
3. Mostrar al solicitante el estado y avance hacia el minimo.
4. Mantener `PENDING` con menos de 10 confirmaciones vigentes.
5. Al registrar la decima confirmacion, volver a validar las demas reglas y cambiar una sola vez a `CONFIRMED`.
6. Mantener el servidor como autoridad del estado y del conteo.
7. No exigir este flujo a `OPEN_USE`.
8. Respetar la capacidad maxima cuando el recurso la defina.
9. Permitir retirar una confirmacion hasta el limite configurable. Si una reserva nunca alcanzo el minimo permanece `PENDING_MINIMUM`; si ya estaba confirmada y baja del minimo conserva `CONFIRMED` con condicion `AT_RISK`.
10. Con la configuracion inicial, aceptar cambios hasta exactamente una hora antes inclusive y rechazarlos despues.
11. Mientras este `PENDING`, bloquear el horario para solicitudes incompatibles.
12. Al llegar al limite bajo el minimo, cambiar a `CANCELLED`, liberar el horario y liberar la oportunidad semanal.
13. Restringir a administradores los cambios de recursos sujetos a la regla y del plazo previo.

### Criterios de aceptacion

- [x] Una solicitud grupal nueva comienza en `PENDING`.
- [x] Un mismo participante no puede aumentar dos veces el conteo vigente.
- [x] Con 9 confirmaciones la solicitud permanece `PENDING`.
- [x] La decima confirmacion valida cambia la solicitud a `CONFIRMED` si las demas reglas siguen cumpliendose.
- [x] `OPEN_USE` no solicita confirmaciones de participantes.
- [x] El cliente no puede forzar `CONFIRMED` ni declarar un conteo arbitrario.
- [x] Se rechaza una confirmacion que supere la capacidad del recurso cuando corresponda.
- [x] El solicitante puede ver el avance y los errores recuperables.
- [x] Si una retirada valida reduce el conteo de 10 a 9 despues de haber confirmado, la reserva conserva `CONFIRMED` y cambia a `AT_RISK`.
- [x] Confirmar o retirar despues del limite configurado se rechaza sin cambiar el conteo.
- [x] El valor inicial del limite es una hora antes del inicio y un cambio autorizado se refleja en las solicitudes posteriores aplicables.
- [x] El solicitante cuenta una vez entre los 10 y las operaciones de participacion utilizan al usuario autenticado.
- [x] Mientras esta `PENDING`, el horario aparece ocupado para solicitudes incompatibles.
- [x] Exactamente una hora antes se admite el ultimo cambio; despues se rechaza.
- [x] Al vencer bajo el minimo cambia a `CANCELLED`, libera horario y oportunidad semanal.
- [x] Un usuario normal no puede cambiar el plazo ni los recursos sujetos a confirmacion.
- [x] `go test ./...` pasa.
- [x] `npm test` pasa.
- [x] `npm run build` pasa.

### Decision de producto refinada 2026-08-20

Los MVP se utilizan tambien para refinar requisitos a medida que el dominio se valida.

Para reservas grupales queda vigente la separacion:

- `status`: ciclo de vida de la reserva;
- `groupCondition`: salud operacional del grupo.

Una reserva confirmada que cae bajo el minimo no vuelve a `PENDING`; pasa a `CONFIRMED + AT_RISK`.

Esto permite que MVP posteriores implementen notificaciones por:

- ingreso a riesgo;
- recuperacion del minimo;
- proximidad del vencimiento;
- cancelacion final bajo el minimo.

Las reglas administrativas de politica siguen aplicandose prospectivamente a solicitudes nuevas salvo mecanismos excepcionales explicitamente definidos.

### Evidencia incremental de deadline y concurrencia — 25-11-2026

<!-- RES008-DEADLINE-PG16-20261125 -->

**Commit de implementacion:** `b16a1ab`.

**Estado del incremento:** validado localmente en PostgreSQL 16.15.
RES-008 permanece abierto hasta completar los criterios restantes.

#### Correcciones

- Ventana de participacion inclusiva en el instante exacto del deadline.
- Cancelacion automatica de `PENDING` bajo minimo solo despues
  del deadline, en ambas variantes SQL.
- Hora efectiva de decision mediante `clock_timestamp()`
  despues de los bloqueos y lecturas de participacion.
- Pruebas de limite temporal, vencimiento e idempotencia.

#### Evidencia ejecutada

- `go test ./... -count=1`: PASS.
- `go vet ./...`: PASS.
- `go build ./...`: PASS.
- PostgreSQL 16.15 efimero, migraciones MVP2: PASS.
- MVP2: cuatro pruebas de integracion PASS, cero SKIP.
- MVP3: dos pruebas de integracion PASS, cero SKIP.
- Transiciones `PENDING`, `CONFIRMED` y `AT_RISK`: PASS.
- Vencimiento con y sin notificaciones: PASS.
- Notificaciones de confirmacion, riesgo, recuperacion
  y vencimiento: PASS segun las pruebas ejecutadas.
- Espera real de `pg_advisory_xact_lock`: observada.
- Hora de decision posterior al deadline: verificada.

#### Alcance pendiente

La prueba de bloqueo real ejercita el mismo advisory lock
y helper temporal usados por `ChangeParticipation`, pero
no realiza una incorporacion completa bloqueada y tardia.

Permanecen pendientes la prueba integral de rechazo sin
alterar conteo, otros criterios de RES-008 y la discrepancia
normativa RF-022 sobre `CONFIRMED + AT_RISK`.

La ejecucion MVP3 utilizo el esquema efimero inicializado
para MVP2; no constituye validacion integral de todo MVP3
ni certificacion de despliegue Azure.

### Evidencia adicional RES-008: incorporación tardía bajo bloqueo

<!-- RES008-FULL-LOCK-PG16-20261125 -->

**Commit de prueba:** `0b0a879`.

**Entorno:** PostgreSQL 16.15 efímero, esquema MVP2.
**Resultado:** `TestRES008ChangeParticipationDeadlineLockIntegration`
PASS, sin SKIP (25-11-2026).

La prueba ejecutó `ChangeParticipation()` después de esperar
un advisory lock real. El plazo venció durante el bloqueo.

**Resultado persistido:** incorporación rechazada mediante
`ErrParticipationWindowClosed`; un participante confirmado,
reserva `PENDING`, solicitante no incorporado y cero registros
nuevos de auditoría.

El fixture utilizó una política publicada exclusivamente en
la base efímera, con plazo de 75 minutos, restaurando la
publicación anterior durante su limpieza. No se modificó
ninguna política institucional.

**Limitación:** la prueba depende de un slot institucional
futuro y puede omitirse cuando el siguiente plazo queda
demasiado distante. El resultado PASS aquí registrado
corresponde a la ejecución real observada, no garantiza
ejecución sin SKIP en cualquier horario.

RES-008 continúa abierto y RF-022 mantiene pendiente la
decisión sobre `CONFIRMED + AT_RISK`.

### Evidencia de validación técnica — 25-11-2026

<!-- RES008-QUALITY-GATES-20261125 -->

**Criterios 17, 18 y 19: aceptados.**

- Backend: `go test ./... -count=1` PASS,
  junto con `go vet ./...` y `go build ./...`.
- Frontend: `npm test` PASS, 44 pruebas aprobadas,
  cero fallidas y cero omitidas.
- Frontend: `npm run build` PASS, Vite 8.3.4,
  1906 módulos transformados.
- Aviso no bloqueante de Vite sobre el futuro
  `configLoader: native` y el uso de `__dirname`.

La ejecución no modifica los criterios funcionales
pendientes de RES-008. Los directorios no versionados
`frontend/rep002-preview-*` permanecen fuera del alcance.

### Evidencia criterios 02 y 07 — PostgreSQL 16

<!-- RES008-INTEGRATION-02-07-PG16-20261125 -->

**Commit:** `c96b46f`.

**Prueba:** `TestRES008IdempotencyAndCapacityIntegration`.
**Entorno:** PostgreSQL 16.15 efímero, esquema MVP2.
**Ejecución:** 25-11-2026, PASS, sin SKIP, 0,42 segundos.

**Criterio 02 — Idempotencia:** una confirmación repetida
mantuvo una sola fila del participante, un conteo de 22/22
y el mismo número de registros de auditoría.

**Criterio 07 — Capacidad:** se rechazó la incorporación
del participante 23 mediante `ErrGroupCapacity`, sin
insertar participantes adicionales ni registros de auditoría.

**Concurrencia:** después de liberar un cupo, dos
participantes intentaron ocuparlo simultáneamente.
Solo uno fue incorporado y el conteo final fue 22/22.
La prueba admite que PostgreSQL rechace al otro mediante
`SQLSTATE 40001` o mediante la regla de capacidad.

La prueba verifica integridad transaccional y ausencia
de sobrecupo. No constituye una verificación HTTP
concurrente ni prueba reintentos automáticos de
transacciones serializables.

**Resultado:** criterios 02 y 07 aceptados.
RES-008 permanece abierto, con 10/19 criterios aceptados.

### Evidencia criterios 13 y 15 — PostgreSQL 16

<!-- RES008-PENDING-RELEASE-PG16-20261125 -->

**Commit de prueba:** `0cae1fc`.

**Prueba:** `TestRES008PendingOccupancyAndReleaseIntegration`.
**Entorno:** PostgreSQL 16.15 efímero, alcance MVP2.
**Fecha:** 25-11-2026.

**Criterio 13:** una reserva grupal `PENDING` ocupa
el horario en disponibilidad y una reserva incompatible
del mismo recurso es rechazada por PostgreSQL.

**Criterio 15:** una reserva `PENDING` consume inicialmente
la oportunidad semanal. Al vencer bajo el mínimo, cambia
a `CANCELLED` con razón `MINIMUM_NOT_MET`, deja de ocupar
el horario y deja de consumir la frecuencia.

La prueba confirma que el mismo solicitante puede
crear otra reserva real para el mismo horario una vez
cancelada la anterior.

Se verifica idempotencia del vencimiento antes de
crear la segunda reserva, evitando que una ejecución
simulada con fecha futura cancele el nuevo caso.

**Alcance:** lógica transaccional de vencimiento.
No se valida la programación automática del ejecutor.

**Resultado:** criterios 13 y 15 aceptados.
RES-008 continúa abierto con 12/19 criterios aceptados.
RF-022 permanece pendiente de decisión funcional.

### Evidencia consolidada RES-008 — criterios 05, 06 y 14

<!-- RES008-TURBO-05-06-14-20261125 -->

**Fecha:** 25-11-2026.

**Criterio 05 — OPEN_USE:** integración PostgreSQL 16
`TestOpenUseDoesNotConsumeReservationFrequencyIntegration`
PASS, sin SKIP. Reutiliza el contrato de reserva no grupal
sin confirmaciones, participantes ni código de unión.

**Criterio 06 — Estado y conteo protegidos:**
`CreateReservationRequest` no admite campos de estado,
conteo ni condición grupal. Las pruebas de JSON estricto
y de imposición del estado inicial pasan.

**Criterio 14 — Deadline inclusivo:** la prueba
`TestParticipantConfirmationWindowIncludesDeadline`
valida el instante exacto con plazo de 60 minutos.
Se conserva la evidencia PostgreSQL previa de rechazo
tras superar el límite y de cálculo posterior al bloqueo.

**Validación:** regresión Go, vet y build PASS.

**Resultado:** 15/19 criterios aceptados.
Quedan pendientes 08, 10, 11 y 16.

### Evidencia consolidada RES-008 — criterios 08 y 16

<!-- RES008-TURBO-08-16-20261125 -->

**Fecha:** 25-11-2026.

**Criterio 08 — Avance y errores recuperables:**
Vitest ejecutó correctamente los componentes Vue,
incluidas las cinco pruebas de `JoinReservationView`.
La interfaz presenta progreso, mínimo, capacidad,
estado y errores de incorporación. La respuesta de error
del backend se muestra sin perder la posibilidad de
consultar nuevamente o corregir la operación.

**Criterio 16 — Autorización administrativa:**
Prueba HTTP `TestRES008PolicyAdminAuthorizationHTTP`
PASS en alcance FULL. Los endpoints GET y POST de
`/api/admin/reservation-policies` rechazan usuarios
no autenticados (401) y usuarios normales (403).
La publicación está protegida por `RequireAdmin()`
antes de procesar los cambios del plazo o de recursos.

**Commit de prueba HTTP:** `550e0b4`.

**Regresión:** frontend Vitest, pruebas unitarias,
build Vite, Go tests, vet y build PASS.

**Resultado:** 17/19 criterios aceptados.
Solo permanecen pendientes los criterios 10 y 11.
RES-008 continúa abierto hasta su verificación integral.

### Cierre integral RES-008 — PostgreSQL 16

<!-- RES008-FINAL-10-11-PG16-20261125 -->

**Fecha:** 25-11-2026.
**Commit de pruebas:** `7f845ec`.

**Criterio 10 — Cambios tardíos:** prueba
`TestRES008ChangeParticipationDeadlineLockIntegration`
PASS, con PostgreSQL 16 real. La incorporación y la
retirada después del deadline devolvieron
`ErrParticipationWindowClosed`. El conteo permaneció
en 2, la reserva en `PENDING` y no hubo cambios
persistidos en los participantes ni en auditoría.

**Criterio 11 — Plazo versionado:** prueba
`TestRES008PolicyDeadlineVersionedIntegration`
PASS. La política original de 60 minutos quedó
asociada a la primera reserva. Una publicación
administrativa autorizada estableció 90 minutos;
una reserva posterior utilizó la nueva versión.
Ambas conservaron sus respectivas referencias
y sus deadlines derivados de la política aplicable.

**Regresión:** `go test ./...`, `go vet` y `go build`
PASS. Las pruebas de frontend y componentes
Vue ya habían aprobado en el incremento anterior.

**Resultado:** RES-008 cumple 19/19 criterios
de aceptación. Cierre técnico del ticket.
RF-022 conserva su decisión funcional pendiente
fuera de este cierre.

### Resolución normativa RF-022 — 29-11-2026

<!-- RES008-RF022-OPTION-A-20261129 -->

**Decisión funcional: opción A ratificada.**

- `PENDING` bajo mínimo: conserva `PENDING_MINIMUM`.
- Mínimo alcanzado: `CONFIRMED + HEALTHY`.
- Retirada posterior bajo mínimo: `CONFIRMED + AT_RISK`.
- Recuperación del mínimo: `CONFIRMED + HEALTHY`.
- Al deadline, `CONFIRMED + AT_RISK` permanece confirmada.
- Solo `PENDING` bajo mínimo se cancela por `MINIMUM_NOT_MET`
  después del deadline.
- El instante exacto del deadline es inclusivo.

Se conserva el cierre técnico de RES-008 con 19/19
criterios aceptados el 25-11-2026.

La discrepancia normativa RF-022 queda resuelta.
Las comprobaciones manuales, la CI remota y la
aceptación institucional son independientes.

Evidencia: `docs/mvp4/res008-rf022-decision.md`.


## RES-009 - Definir zona horaria de negocio para reservas

Prioridad: P0
Labels: `backend`, `frontend`, `database`, `reservas`, `timezone`, `bug`, `codex-ready`, `mvp1`
Estado registrado previamente (historico): En revision

**Estado vigente (2026-10-27):** Implementado y probado localmente.

**Evidencia vigente:** Contrato temporal de negocio America/Santiago.

**Seguimiento:** Completar verificacion integrada en entorno objetivo.

### Contexto

Azure SQL usa columnas `DATETIME2` sin zona. El frontend interpreta los valores serializados con sufijo `Z` como hora de muro local, mientras el backend parsea fechas sin offset con `time.Local` y compara contra `time.Now()`. En un contenedor Azure configurado en UTC, las reglas de pasado, cancelacion y disponibilidad pueden adelantarse o atrasarse respecto de Chile.

### Objetivo

Aplicar una unica zona horaria de negocio, explicita y comprobable, en creacion, serializacion, clasificacion temporal y cancelacion.

### Alcance sugerido para Codex

1. Definir `APP_TIMEZONE` con valor esperado `America/Santiago` y documentar fallback seguro.
2. Crear un helper backend para cargar la ubicacion y obtener `now` de negocio; evitar usos directos de `time.Local` en reservas.
3. Parsear `startTime` segun un contrato unico. Preferencia: aceptar ISO 8601 con offset y normalizar antes de persistir; si se mantiene fecha sin offset, interpretarla explicitamente en `APP_TIMEZONE`.
4. Definir si `DATETIME2` guarda UTC normalizado o hora local institucional y documentarlo en `docs/03-base-de-datos.md`.
5. Alinear `parseReservationDateTime` con ese contrato, sin ignorar silenciosamente un offset real.
6. Usar el mismo reloj para pasado/en curso/futuro y para cancelacion.
7. Agregar pruebas alrededor de medianoche y del cambio de horario de Chile.

### Criterios de aceptacion

- [ ] Local y Azure clasifican la misma reserva en la misma categoria temporal.
- [ ] Una reserva de Chile no cambia tres o cuatro horas al viajar API -> frontend.
- [x] Cancelacion y rechazo de fechas pasadas usan la zona configurada.
- [x] El contrato de fecha/hora queda documentado con un ejemplo de request y response.
- [x] Una `APP_TIMEZONE` invalida impide iniciar o produce un error de configuracion claro.
- [x] Existen pruebas con un reloj inyectable; no dependen de la hora real del equipo.
- [x] `go test ./...`, `npm test` y `npm run build` pasan localmente.

### Resultado de implementacion

- `DATETIME2` conserva la hora institucional de muro; no se requieren columnas nuevas ni transformar reservas existentes.
- Backend y frontend usan `America/Santiago` de forma explicita, incluidos cambios de horario de invierno y verano.
- Requests con offset se convierten a Santiago; requests sin offset se interpretan directamente en la zona institucional.
- Se agregaron pruebas de cambio estacional, cruce de medianoche, configuracion invalida y rechazo de reservas pasadas con reloj controlado.
- Falta configurar las variables en Azure, desplegar ambos componentes y comparar una reserva de hora conocida en local y online antes de cerrar la tarea.

### Archivos relevantes

- `backend/internal/handlers/reservations_handlers.go`
- `backend/internal/services/reservations_service.go`
- `backend/internal/models/reservation.go`
- `frontend/src/utils/reservationTime.js`
- `backend/.env.example`
- `docs/03-base-de-datos.md`
- `docs/10-guia-redeploy.md`

## RES-010 - Hacer que el servidor controle estados de reserva

Prioridad: P0
Labels: `backend`, `reservas`, `security`, `integrity`, `codex-ready`, `mvp1`
Estado registrado previamente (historico): En revision

**Estado vigente (2026-10-27):** Implementado; verificacion integral pendiente.

**Evidencia vigente:** El backend controla creacion y transiciones de estados.

**Seguimiento:** Completar evidencia desplegada contra solicitudes manipuladas.

### Contexto

`CreateReservationRequest` acepta `status` y el handler lo copia al modelo. Un cliente modificado puede intentar crear reservas `PENDING`, `CANCELLED`, `REJECTED` o `EXPIRED`; algunos de esos estados no participan en las mismas reglas de conflicto. La cancelacion, por su parte, solo rechaza `CANCELLED` y no limita la transicion a estados activos.

### Objetivo

Tratar el estado y sus transiciones como reglas exclusivas del servidor.

### Alcance sugerido para Codex

1. Retirar `status` del contrato publico `CreateReservationRequest`.
2. Forzar en el servicio el estado inicial definido para MVP 1, actualmente `CONFIRMED`.
3. Rechazar campos desconocidos o documentar que `status` recibido se ignora; preferir rechazo para detectar clientes desactualizados.
4. Definir una funcion de transicion que permita cancelar solo estados activos (`CONFIRMED` y `PENDING` si este ultimo se usa).
5. Mantener idempotencia o error estable para una reserva ya cancelada.
6. Confirmar que triggers/consultas de conflicto no puedan eludirse mediante estados enviados por cliente.
7. Agregar pruebas de request manipulado y transiciones invalidas.

### Criterios de aceptacion

- [x] El cliente no puede decidir el estado inicial de una reserva.
- [x] Toda reserva creada por el endpoint publico fuerza el estado inicial esperado en el servicio.
- [x] No se puede cancelar una reserva `REJECTED`, `EXPIRED` o ya `CANCELLED`.
- [x] Propietario/admin y ventana temporal siguen validandose.
- [x] Un intento de enviar `status` se rechaza antes de acceder a la base de datos.
- [x] `go test ./...` pasa localmente con casos positivos y negativos.

### Resultado de implementacion

- `CreateReservationRequest` ya no expone `status` y el endpoint rechaza campos JSON desconocidos.
- El servicio fuerza `CONFIRMED` aunque otro llamador interno entregue un estado distinto.
- Solo `CONFIRMED` y `PENDING` pueden transicionar a `CANCELLED`.
- La condicion se repite en el `UPDATE` SQL para proteger el cambio frente a concurrencia.
- Se agregaron pruebas del endpoint manipulado, estado inicial y transiciones validas e invalidas.
- Falta desplegar y ejecutar la prueba manual del checklist antes de cerrar la tarea.

### Archivos relevantes

- `backend/internal/models/reservation.go`
- `backend/internal/handlers/reservations_handlers.go`
- `backend/internal/services/reservations_service.go`
- `backend/internal/repositories/reservations_repository.go`

## RES-011 - Validar duracion y horario operativo en backend

Prioridad: P0
Labels: `backend`, `frontend`, `reservas`, `validation`, `codex-ready`, `mvp1`
Estado registrado previamente (historico): En revision

**Estado vigente (2026-10-27):** Implementado; verificacion integral pendiente.

**Evidencia vigente:** Reglas de jornada y duracion validadas en backend.

**Seguimiento:** Completar pruebas en ambiente objetivo.

### Contexto

El formulario ofrece duraciones acotadas y la disponibilidad muestra una jornada aproximada de 08:00 a 22:00, pero la API solo valida que `durationMinutes` sea mayor que cero. Un cliente modificado puede crear reservas excesivamente largas, fuera de horario o cuyo termino exceda el cierre.

El usuario aprobo el 2026-07-20 el catalogo de 30, 60, 90, 120, 150 y 180 minutos para todos los recursos. La implementacion local coincide; falta su verificacion integrada/online.

### Objetivo

Definir y aplicar en backend las reglas institucionales minimas de duracion e intervalo horario.

### Alcance sugerido para Codex

1. Aplicar la configuracion MVP 1: apertura `08:00`, cierre `22:00`, paso de 15 minutos y duraciones aprobadas `30, 60, 90, 120, 150, 180`.
2. Validar que inicio y termino completo queden dentro de la jornada de la fecha seleccionada.
3. Rechazar duraciones fuera del catalogo, valores cero/negativos y overflow de fecha.
4. Validar que la hora de inicio respete el paso institucional.
5. Compartir las mismas constantes con el frontend mediante configuracion o contrato estable, evitando reglas divergentes.
6. Devolver mensajes accionables sin exponer detalles internos.
7. Agregar pruebas de limites: apertura, ultimo bloque valido, cierre excedido y duracion manipulada.

### Criterios de aceptacion

- [x] Backend acepta el primer y ultimo rango validos de la jornada.
- [x] Backend rechaza inicio antes de apertura y termino despues del cierre.
- [x] Backend rechaza duracion no permitida aunque el frontend sea omitido.
- [x] Backend rechaza inicios fuera del paso institucional.
- [x] Frontend solo ofrece combinaciones que el backend acepta.
- [x] Los mensajes indican como corregir fecha, hora o duracion.
- [x] `go test ./...`, `npm test` y `npm run build` pasan localmente.

### Resultado de implementacion

- El backend centraliza apertura 08:00, cierre 22:00, paso de 15 minutos y duraciones `30, 60, 90, 120, 150, 180`.
- La API valida inicio, segundos, paso, duracion y termino completo antes de consultar la base de datos.
- El formulario usa el mismo catalogo, elimina 45 minutos y limita la ultima hora segun la duracion seleccionada.
- La grilla y el mapa de uso comparten las constantes de jornada y segmento del formulario.
- Se agregaron pruebas unitarias y de servicio para apertura, ultimo bloque, cierre excedido, paso y duracion manipulada.
- No se requieren columnas nuevas ni migracion; falta probar los limites contra el despliegue antes de cerrar la tarea.

### Archivos relevantes

- `backend/internal/services/reservations_service.go`
- `backend/internal/handlers/reservations_handlers.go`
- `frontend/src/components/forms/DateTimePicker.vue`
- `frontend/src/components/forms/ReservationForm.vue`
- `frontend/src/components/availability/ResourceTimeline.vue`

---

## RES-012 - Aplicar restriccion semanal de reservas particulares

Prioridad: P0
Labels: `reservas`, `reglas-negocio`, `backend`, `frontend`, `mvp2`, `needs-architecture`
Estado: Implementado; pruebas de servicio y PostgreSQL 16 efimero aprobadas. Demostracion manual pendiente.

### Contexto

El usuario confirmo el 2026-07-20 que la regla vigente usa un periodo configurable de siete dias. En `America/Santiago`, un martes se pueden elegir fechas desde ese martes hasta el lunes siguiente. Si la solicitud se crea ese martes, el usuario puede volver a crear otra desde el martes siguiente, aunque la primera reserva sea para el miercoles. El sistema actual no aplica ninguna de estas restricciones.

### Objetivo

Limitar las fechas reservables al periodo institucional configurado y rechazar nuevas solicitudes antes del siguiente periodo contado desde la fecha local de creacion de la solicitud anterior, comunicando la proxima fecha permitida.

### Criterios de aceptacion

- [x] La regla usa exclusivamente la identidad autenticada.
- [x] Con el valor vigente de siete dias, un martes admite fechas desde ese martes hasta el lunes siguiente inclusive y rechaza el martes posterior.
- [x] Una solicitud relevante creada un martes impide crear otra hasta el lunes siguiente inclusive, con independencia de la fecha reservada.
- [x] Una solicitud `PENDING` consume la oportunidad desde su creacion.
- [x] Al pasar a `CANCELLED`, deja de consumirla y la proxima fecha permitida se recalcula con las demas solicitudes vigentes.
- [x] Desde el martes siguiente, la nueva solicitud puede continuar si cumple las demas reglas.
- [x] El rechazo comunica la proxima fecha permitida en `America/Santiago`.
- [x] Solicitudes de otro usuario no afectan el resultado.
- [x] El servidor mantiene la regla aunque el cliente sea manipulado.
- [x] Un cambio autorizado del numero de dias modifica tanto la ventana reservable como la siguiente fecha permitida sin reinterpretar reservas historicas.
- [x] Existen pruebas del limite inclusivo por fecha, cambio de fecha y horario de verano.

### Decision de producto cerrada

`PENDING` y `CONFIRMED` consumen la oportunidad; `CANCELLED` no la consume. Una solicitud rechazada que nunca fue creada tampoco la consume.

### Evidencia QA del 2026-07-21

- [x] La reserva obtiene y persiste la politica vigente dentro de la transaccion que adquiere los bloqueos; ventana y frecuencia se evaluan con el snapshot referenciado.
- [x] Pruebas locales de servicio y contrato SQL cubren version historica, cancelacion y seleccion de politica.
- [x] Ejecutar la integracion de frecuencia en PostgreSQL 16 y verificar que dos solicitudes simultaneas del mismo usuario no generen mas de una reserva activa; evidencia en `38ddb46`.

- [x] Dos solicitudes concurrentes del mismo usuario fueron ejecutadas contra Azure SQL: una se creo y la otra fue rechazada por la proteccion de frecuencia, conservando una sola solicitud activa.
- [x] La reserva activa fue cancelada desde el frontend y una nueva solicitud del mismo usuario pudo crearse, verificando de punta a punta que `CANCELLED` libera la oportunidad.
- [x] Una solicitud historica conserva `request_frequency_days` de su `policy_id` despues de publicar una politica nueva con frecuencia diferente; integracion PostgreSQL 16 aprobada en `f71b2f7`.

---

# Hito 4 - Pantallas pendientes

## UI-001 - Implementar vista Recursos

Prioridad: P1
Labels: `frontend`, `recursos`, `feature`
Estado sugerido: Done

### Contexto

`ResourcesView.vue` ya lista recursos reales desde `/api/resources`, permite filtros y muestra imagenes cuando estan configuradas.

### Objetivo

Mostrar catalogo de recursos deportivos con datos reales.

### Criterios de aceptacion

- [x] Lista recursos desde `/api/resources`.
- [x] Muestra nombre, tipo, modo de reserva, capacidad y estado.
- [x] Permite filtrar por tipo o sede si los datos estan disponibles.
- [x] Muestra imagen del recurso cuando existe y fallback cuando no.
- [x] Tiene estados de carga, error y vacio.
- [x] Mantiene estilo visual actual.

### Resultado parcial

- `ResourcesView.vue` ya no muestra `Proximamente...`.
- `GET /api/resources` ahora incluye `capacity` desde Azure SQL.
- `ResourcesView.vue` permite buscar por nombre/tipo y filtrar por tipo, modo de reserva y estado.
- `ResourcesView.vue` muestra `imageUrl` cuando existe y una inicial como fallback.

## UI-002 - Implementar detalle de reserva

Prioridad: P2
Labels: `frontend`, `reservas`, `feature`
Estado sugerido: Done para MVP 1

### Contexto

`ReservationDetailView.vue` ya muestra datos reales de una reserva. Usuarios normales consultan solo sus reservas; administradores pueden abrir reservas del listado global.

### Objetivo

Mostrar informacion detallada de una reserva.

### Criterios de aceptacion

- [x] Muestra recurso, actividad, usuario, fecha, hora, duracion y estado.
- [x] No promete participantes mientras el dato no exista; su incorporacion queda en `RES-008`.
- [x] Permite volver a Mis Reservas o Disponibilidad.
- [x] Maneja reserva no encontrada.

### Resultado parcial

- Existe ruta `/reservations/:id`.
- La vista carga reservas reales desde `/api/reservations/mine` para usuario normal y desde `/api/reservations` para administrador.
- Permite cancelar desde el detalle si la reserva corresponde.
- Participantes queda pendiente porque el campo no esta persistido en el modelo actual.
- 2026-07-14: se verifico en navegador el flujo `Historial -> Detalle -> Volver a Historial`.
- La optimizacion para cargar una sola reserva por ID queda separada en `API-006` para MVP 2.

## UI-003 - Implementar Historial

Prioridad: P2
Labels: `frontend`, `reservas`, `feature`
Estado sugerido: Done

### Contexto

El contexto `?tab=history` de `ReservationsView.vue` lista reservas historicas reales con comportamiento por rol.

### Objetivo

Mostrar historial de reservas pasadas, canceladas o rechazadas.

### Criterios de aceptacion

- [x] Lista reservas historicas del usuario.
- [x] Si el usuario es administrador, lista todo el historial del sistema.
- [x] Permite filtrar por estado.
- [x] Permite filtrar por fecha.
- [x] Tiene estados de carga, error y vacio.

### Resultado parcial

- El tab historico de `ReservationsView.vue` muestra reservas pasadas o canceladas desde la fuente correspondiente al rol.
- El tab historico permite filtrar por estado y rango de fecha.

## UI-004 - Conectar Dashboard a datos reales

Prioridad: P1
Labels: `frontend`, `dashboard`, `feature`
Estado sugerido: Done

### Contexto

`DashboardView.vue` usa arreglos locales de instalaciones y reservas.

### Objetivo

Reemplazar datos mock del dashboard por datos reales.

### Criterios de aceptacion

- [x] Instalaciones provienen de `/api/resources`.
- [x] Proximas reservas provienen del backend.
- [x] Se eliminan logs de seleccion.
- [x] Se muestran estados de carga/error.
- [x] El dashboard no depende de imagenes externas si no son necesarias.

### Resultado de implementacion

- `DashboardView.vue` ya no tiene arreglos locales de instalaciones ni reservas.
- `FacilityCarousel.vue` consume recursos reales.
- `ReservationsPanel.vue` consume reservas recibidas por props.
- `FacilityCard.vue` usa una imagen generada por CSS cuando el recurso no tiene imagen en base de datos.

## UI-005 - Implementar Configuracion

Prioridad: P3
Labels: `frontend`, `settings`, `feature`
Estado sugerido: Done

### Contexto

`SettingsView.vue` ya muestra una configuracion basica de cuenta con datos reales del usuario autenticado.

### Objetivo

Crear una vista inicial de configuracion de cuenta/sistema.

### Criterios de aceptacion

- [x] Muestra datos del usuario autenticado.
- [x] Permite cerrar sesion.
- [x] Indica rol actual.
- [x] No expone datos sensibles.

### Resultado de implementacion

- `SettingsView.vue` muestra nombre, correo, rol y estado desde el store de autenticacion.
- El menu de usuario navega a `/settings`.
- `/settings` queda disponible para cualquier usuario autenticado.
- Al cerrar sesion desde el menu o desde configuracion, la app limpia estado local y redirige a `/login`.

## UI-006 - Implementar Talleres deportivos

Prioridad: P2
Labels: `frontend`, `backend`, `database`, `talleres`, `feature`
Estado sugerido: Done

### Contexto

El sistema ahora incluye una vista de talleres deportivos, endpoints protegidos y tablas dedicadas para inscripciones.

### Objetivo

Permitir que usuarios autenticados consulten talleres activos y se inscriban cuando existan cupos disponibles.

### Criterios de aceptacion

- [x] Existe vista `/workshops` accesible desde la navegacion.
- [x] Lista talleres activos desde `GET /api/workshops`.
- [x] Permite buscar por taller, dia o lugar.
- [x] Muestra cupos usados y capacidad.
- [x] Muestra si el usuario ya esta inscrito.
- [x] Permite inscripcion mediante `POST /api/workshops/:id/enroll`.
- [x] Rechaza usuarios normales sin RUT.
- [x] Rechaza cupos completos e inscripcion duplicada.

### Resultado de implementacion

- Se agregaron `workshops` y `workshop_enrollments` en Azure SQL.
- Se agregaron modelo, repositorio, servicio y handler de talleres en backend.
- Se agrego store Pinia y servicio frontend para talleres.
- Se agrego `WorkshopsView.vue` con busqueda, estados de carga/error/exito y accion de inscripcion.
- La inscripcion usa transaccion serializable para validar cupos antes de insertar.

---

# Hito 5 - Administracion

## ADMIN-001 - Implementar panel administrador base

Prioridad: P1
Labels: `frontend`, `backend`, `admin`, `feature`
Estado sugerido: Done

### Contexto

`AdminView.vue` ya muestra un resumen base. El modelo contempla usuarios admin, recursos, bloqueos, actividades e infracciones para siguientes iteraciones.

### Objetivo

Crear un panel administrador inicial con accesos a gestion de recursos, usuarios, bloqueos y reportes.

### Criterios de aceptacion

- [x] Solo usuarios admin pueden acceder.
- [x] Muestra tarjetas/resumen de recursos y reservas.
- [x] Tiene enlaces a secciones administrativas.
- [x] Maneja usuario sin permisos.

### Resultado de implementacion

- `AdminView.vue` ya no muestra `Proximamente...`.
- El panel carga recursos y reservas desde la API.
- Muestra recursos activos, reservas confirmadas, reservas del dia y proximas reservas.
- El menu lateral oculta la seccion de administracion para usuarios normales y deja configuracion fuera de esa seccion.
- Usuarios, reportes e infracciones quedan como tareas especificas posteriores.

## ADMIN-002 - Implementar gestion de usuarios

Prioridad: P2
Labels: `frontend`, `backend`, `admin`, `auth`
Estado: CERRADO MVP3 - validacion funcional y pruebas aprobadas (2026-10-24)

### Objetivo

Permitir que un admin vea usuarios y pueda bloquear/desbloquear cuentas.

### Criterios de aceptacion

- [x] Existe endpoint para listar usuarios.
- [x] Existe endpoint para bloquear/desbloquear usuario.
- [x] La UI muestra email, nombre, rol y estado.
- [x] No permite bloquearse a si mismo accidentalmente.
- [x] Registra auditoria.

### Resultado de cierre

- Bloqueo y desbloqueo con motivo obligatorio.
- Asignacion y revocacion de roles administrativos.
- Auditoria transaccional de cambios de acceso y roles.
- Proteccion del propio administrador y del ultimo administrador activo.
- Persistencia PostgreSQL mediante PG16_0014 y PG16_0015.
- Pruebas Go, componentes Vue y validacion funcional aprobadas.
- Commit de implementacion: 484623e.

## ADMIN-003 - Implementar gestion de recursos

Prioridad: P2
Labels: `frontend`, `backend`, `admin`, `recursos`, `mvp3`
Estado: CERRADO MVP3 - validacion tecnica, funcional y visual aprobada en entorno de pruebas

### Objetivo

Permitir mantener administrativamente el inventario oficial de recursos
deportivos sin perder el historial asociado a reservas existentes.

### Criterios de aceptacion

- [x] Alta, consulta, edicion y desactivacion de recursos sin DELETE fisico.
- [x] Permite actualizar la imagen de un recurso existente.
- [x] Permite modificar `reservation_mode`.
- [x] Permite modificar capacidad.
- [x] Permite activar o desactivar un recurso.
- [x] Las escrituras operacionales requieren administrador.
- [x] Valida los valores permitidos de `reservation_mode`.
- [x] Una capacidad informada debe ser mayor que cero.
- [x] Un recurso sujeto a confirmacion grupal vigente debe permanecer
  `RESERVABLE`.
- [x] La capacidad de un recurso grupal no puede quedar bajo su minimo
  vigente.
- [x] Las reservas grupales ya creadas conservan su capacidad snapshot.
- [x] Permitir crear nuevos recursos desde administracion.
- [x] Gestionar la sede al crear, consultar y filtrar recursos.
- [x] Se define desactivacion sin eliminacion fisica en MVP3.
- [x] Completar filtros backend por sede, tipo y estado (`API-001`).

### Implementacion

- `GET /api/resources` consulta recursos y admite filtros
  por sede, tipo y estado.
- `GET /api/admin/venues` consulta sedes y sus contadores.
- `POST /api/admin/venues` permite crear sedes.
- `PATCH /api/admin/venues/:id` modifica sedes y ubicacion.
- `POST /api/admin/resources` crea recursos asociados a una sede.
- `PATCH /api/resources/:id` modifica nombre, tipo,
  modo, capacidad y estado.
- `PATCH /api/resources/:id/image` administra la imagen.
- Las rutas de escritura y consulta administrativa de sedes
  estan protegidas mediante `RequireAdmin`.
- `ResourcesView.vue` incorpora filtros y edicion operacional.
- `VenuesAdminPanel.vue` administra las sedes.
- `ResourceCreatePanel.vue` permite crear instalaciones.
- El backend protege las invariantes de politicas grupales.
- Las reservas grupales existentes conservan
  `group_capacity_snapshot`.

### Evidencia MVP3

- Tests unitarios validan modos permitidos y capacidad nullable/positiva.
- Tests de reglas validan recursos grupales y no grupales.
- La prueba de integracion
  `TestResourceOperationalSettingsPostgresIntegration` fue ejecutada
  contra PostgreSQL 16 real.
- La prueba verifico:
  - actualizacion valida y restauracion de un recurso no grupal;
  - rechazo de `OPEN_USE` sobre recurso grupal vigente;
  - rechazo de capacidad inferior al minimo grupal;
  - ausencia de mutaciones en PostgreSQL despues de operaciones rechazadas.

### Estado actualizado

La administracion de sedes y recursos cuenta con altas, consultas, edicion operacional, desactivacion y filtros. Se verificaron repositorios PostgreSQL 16, autorizacion HTTP y componentes frontend.

EV-012 excluye DELETE fisico. La sede se asigna al crear un recurso; no se trasladan recursos existentes entre sedes en MVP3. La validacion manual integral y los criterios pendientes se detallan en la actualizacion 3D.8.

<!-- EV-012 2026-10-13 -->

### Refinamiento aprobado 2026-10-13 - EV-012

**Motivo:** ADMIN-003 permitia mantener parcialmente recursos
existentes, pero no administrar integramente el inventario y sus sedes.

**Decision:** ampliar ADMIN-003 a gestion integral de sedes y recursos
antes del cierre de MVP3. No se declara completado por esta aprobacion.

#### Recursos - criterios pendientes

- [x] Crear recurso con nombre, tipo, sede, modo y capacidad.
- [x] Permitir imagen opcional al crear.
- [x] Editar nombre y tipo de un recurso existente.
- **Fuera de MVP3:** cambiar la sede de un recurso existente.
- [x] Integrar la edicion operacional ya implementada.
- [x] Filtrar por sede, tipo, modo y estado.
- [x] Impedir que un recurso nuevo entre automaticamente
      en la politica vigente.
- **Fuera de MVP3:** traslados de recursos con reservas futuras.
- [x] Verificar preservacion de historial y snapshots.
- [x] Probar permisos administrativos por HTTP.

#### Sedes - criterios pendientes

- [x] Crear sedes institucionales.
- [x] Editar nombre y ubicacion.
- [x] Editar coordenadas opcionales y estado activo.
- [x] Consultar sedes con conteos y consultar recursos mediante filtro por sede.
- **Fuera de MVP3:** busqueda y filtrado de sedes. Mejora candidata para V2.0.
- [x] Impedir desactivar una sede con recursos activos
      hasta resolverlos explicitamente.
- [x] Impedir nuevas reservas asociadas a una sede inactiva.
- [x] Preservar asociaciones e historial al desactivar.
- [x] Verificar autorizacion exclusiva de administrador.

#### Criterio de cierre

Administracion completa operable desde frontend y API, con pruebas
de persistencia PostgreSQL 16, permisos, invariantes e historial.
No se requiere eliminacion fisica de registros.

Trazabilidad: RF-014, RF-024, RF-026, HU-011, HU-017, HU-019,
CU-SED-01..04, CU-REC-01..05, EV-007 -> EV-012.

### Actualizacion de estado 2026-10-15 - 3D.8

**Resultado:** cierre tecnico automatizado parcial de ADMIN-003.
No equivale al cierre funcional integral ni a la publicacion de todos
los cambios en Tailscale Funnel.

#### Evidencia automatizada

- Frontend: 37 pruebas de reglas de negocio aprobadas.
- Vue: 8 pruebas de componentes aprobadas.
  - 2 de creacion de recursos.
  - 3 de administracion de sedes.
  - 3 de filtrado de recursos.
- HTTP: 24 casos de autenticacion y autorizacion aprobados
  en MVP3 y FULL, para seis endpoints administrativos.
- PostgreSQL 16 efimero: nueve pruebas de integracion aprobadas,
  incluyendo politicas, sedes, creacion, configuracion y filtros.
- Backend: `go test ./...` y `go vet ./...` sin errores reportados.
- Frontend: compilacion Vite 8.3.4 exitosa en directorio temporal.
- Dependencias: `npm audit` reporto cero vulnerabilidades
  despues de las actualizaciones del 2026-10-15.

#### Alcance operacional confirmado

- Creacion de recursos asociados a una sede.
- Edicion de nombre, tipo, modo, capacidad, imagen y estado.
- Administracion de sedes con ubicacion y coordenadas opcionales.
- Filtros de instalaciones por sede, tipo, modo y estado.
- Desactivacion logica, sin eliminacion fisica.
- Proteccion administrativa mediante `RequireAdmin`.
- Invariantes de politicas grupales y capacidad snapshot.

#### Restricciones y verificaciones pendientes

- Realizar prueba manual integral del frontend contra una API
  conectada exclusivamente a una base de datos aislada.
- Busqueda y filtrado de sedes diferidos a V2.0; no condicionan el cierre de MVP3.
- Registrar la decision definitiva sobre los criterios historicos
  de EV-012 que contemplaban cambiar la sede de un recurso existente.
  Los traslados de recursos entre sedes no forman parte del
  comportamiento implementado en MVP3.
- Publicar controladamente los cambios recientes del frontend;
  las compilaciones de validacion se realizaron fuera de `dist`.
- Confirmar visual y funcionalmente el comportamiento publicado
  antes de declarar cierre definitivo.

#### Nota sobre EV-012

El checklist original de EV-012 se conserva como trazabilidad
historica de la aprobacion del refinamiento. Esta actualizacion
distingue los criterios demostrados de los que permanecen
pendientes o requieren una decision explicita de alcance.

### Cierre tecnico automatizado - 3D.13

**Estado:** APROBADO en PostgreSQL 16 efimero.

#### Evidencia final

- 37 pruebas frontend de reglas de negocio aprobadas.
- 8 pruebas Vue aprobadas.
- 24 casos HTTP de autenticacion y autorizacion aprobados.
- 9 pruebas de integracion PostgreSQL 16 aprobadas.
- Compilacion frontend de validacion exitosa.
- Ultima auditoria npm: cero vulnerabilidades reportadas.

#### Garantias adicionales verificadas

- PG16_0011 rechaza reservas en sedes inactivas con P1002.
- La insercion rechazada no crea una reserva.
- La prueba de concurrencia verifica bloqueo transaccional
  y rechazo posterior a la desactivacion de una sede.
- La desactivacion de recursos y sedes conserva reservas,
  asociaciones y snapshots historicos.
- Las restricciones de clave foranea rechazan con 23503
  la eliminacion fisica de recursos y sedes relacionados.

#### Decisiones de alcance

- Buscar y filtrar sedes: fuera de MVP3; candidato V2.0.
- Trasladar recursos entre sedes: fuera de MVP3.
- La eliminacion fisica no pertenece a ADMIN-003.

#### Pendiente para cierre funcional definitivo

- Ejecutar validacion manual integral de la interfaz y la API.
- Aplicar PG16_0011 mediante un despliegue controlado.
- Verificar los cambios publicados en Tailscale Funnel.
- Confirmar los flujos administrativos de principio a fin.

Las validaciones automatizadas no implican que la migracion
PG16_0011 ya este aplicada a las bases persistentes.

### Cierre funcional y visual - 3D.17 (2026-10-16)

**Resultado: ADMIN-003 CERRADO para el alcance MVP3.**

#### Mejoras UX/UI implementadas

- **3D.17A:** navegacion entre Instalaciones y Sedes,
  formularios contextuales y reorganizacion de filtros.
- **3D.17B:** simplificacion de formularios y edicion
  unificada de datos operacionales e imagen.
- Se corrigio el reintento posterior a un guardado parcial:
  si falla la imagen, no se repiten los datos ya guardados.
- **3D.17C:** unificacion de estilos institucionales,
  estados visuales, controles y distribucion responsive.

#### Evidencia de validacion

- 17/17 pruebas Vue aprobadas.
- 37/37 pruebas frontend de reglas de negocio aprobadas.
- **54/54 pruebas frontend aprobadas.**
- Compilacion Vite 8.3.4 exitosa en directorio aislado.
- `git diff --check` sin errores.
- Como evidencia tecnica previa se conservan las
  24 pruebas HTTP y 9 pruebas PostgreSQL 16 de 3D.13.
- La migracion PG16_0011 se aplico anteriormente
  a PostgreSQL 16 persistente del entorno de pruebas.
- Frontend publicado en Tailscale Funnel de pruebas.
- Usuario confirma funcionamiento correcto y
  aprobacion visual del rediseño publicado.

#### Alcance y restricciones conservadas

- Creacion, consulta, edicion y desactivacion logica
  de recursos y sedes.
- Sin eliminacion fisica de registros.
- Sin traslado de recursos existentes entre sedes.
- Busqueda y filtrado de sedes diferidos a V2.0.
- Se preservan permisos administrativos,
  invariantes de reserva e historial.

#### Decision de cierre

El cierre tecnico automatizado documentado en
3D.8 y 3D.13 se complementa con el despliegue
controlado y la aceptacion funcional y visual
posteriores.

ADMIN-003 no presenta pendientes bloqueantes
dentro del alcance acordado para MVP3.

Este cierre corresponde al entorno de pruebas
y no acredita un despliegue en produccion.


## ADMIN-004 - Implementar bloqueos de disponibilidad

Prioridad: P1
Labels: `frontend`, `backend`, `admin`, `disponibilidad`
Estado: CERRADO MVP3 - validacion funcional registrada (2026-10-20)

### Objetivo

Permitir que admin cree bloqueos por mantencion, cierre, evento u otro motivo.

### Criterios de aceptacion

- [x] Admin selecciona recurso, fecha, hora inicio y hora termino.
- [x] Backend valida solapamientos.
- [x] Bloqueos aparecen en calendario/disponibilidad.
- [x] Se puede desactivar un bloqueo.
- [ ] Se muestra error si cruza reserva confirmada.

Evidencia: `docs/mvp3/cierre-4d-bloqueos.md`, pruebas PostgreSQL de solapamiento/concurrencia y pruebas Vue de creacion, error y desactivacion. **Pendiente de evidencia especifica:** cruce con reserva confirmada y su mensaje de error en E2E. No equivale a certificacion institucional.

## ADMIN-005 - Implementar programacion institucional

Prioridad: P0
Labels: `frontend`, `backend`, `admin`, `disponibilidad`
Estado: CERRADO para el prototipo MVP3 (2026-10-20). Ratificación institucional EV-010 diferida.

### Objetivo

Permitir registrar clases, talleres, eventos, campeonatos o entrenamientos institucionales y resolver sus conflictos segun la prioridad aprobada.

### Criterios de aceptacion

- [x] Backend permite crear actividad programada sobre un recurso mediante administrador global o gestor autorizado de unidad.
- [x] El sistema detecta ocupaciones solapadas y las agrupa como conflictos N-elementos consultables.
- [x] Adoptar `EV-010` como regla operativa del prototipo MVP3: resolucion administrativa explicita, sin cancelacion automatica por conflicto. La ratificacion institucional queda diferida.
- [x] En conflictos entre actividades, el administrador puede cancelar, conservar o autorizar coexistencia segun el plan de resolucion.
- [x] Mantener ocupaciones solapadas requiere una resolucion administrativa `ALLOW` con justificacion.
- [x] Actividades institucionales se incorporan al calendario/disponibilidad del backend.
- [x] El modelo soporta descripcion y tipos institucionales.
- [x] Resoluciones y efectos quedan trazables en el modelo de conflictos.
- [x] El administrador puede consultar listado y detalle de reservas/actividades afectadas.
- [x] Validar cancelacion administrativa y notificacion al propietario en Funnel. El frontend recompilado incluye la actualizacion de notificaciones al abrir la campana.
- [x] Programacion soporta horarios `SINGLE` y recurrencia `WEEKLY`.
- [x] Cubrir las tres vistas institucionales con 18 pruebas Vue.
- [x] Verificar cancelacion y notificacion desde Funnel con cuentas de prueba.
- [ ] Completar regresion manual integral de todos los flujos institucionales; seguimiento no bloqueante para el prototipo.


### Auditoria y evidencia 2026-10-20

- Se verificaron las vistas de actividades, unidades y conflictos.
- Se identificaron servicios y rutas funcionales de backend y frontend.
- Se ejecutaron seis pruebas institucionales contra PostgreSQL 16 efimero.
- Resultado ADMIN-005: 6/6 PASS.
- Resultado del verificador completo: 17/17 PASS.
- La prueba de resolucion verifica cancelaciones, reprogramaciones
  y cierre de conflictos con persistencia real.
- La generacion transaccional de notificaciones por cancelacion
  institucional fue comprobada en PostgreSQL efimero y desde Funnel.
- Posteriormente se incorporaron 18 pruebas Vue para las tres vistas institucionales.
- EV-010 es la decision operativa del prototipo; su ratificacion institucional es futura.
- Ninguna funcionalidad debe considerarse desplegada o aceptada
  solo por aprobar pruebas automatizadas.

Documento de evidencia:
`docs/mvp3/admin005-auditoria-20261020.md`


### Cierre de ADMIN-005 para el prototipo MVP3

**Fecha:** 2026-10-20.

**Resultado:** cerrado para el alcance funcional del prototipo,
sin declarar preparacion para produccion institucional.

#### Funcionalidad cubierta

- Administracion de unidades institucionales y gestores.
- Creacion de actividades y talleres institucionales.
- Programacion unica (`SINGLE`) y semanal (`WEEKLY`).
- Deteccion y consulta de conflictos con multiples ocupaciones.
- Resolucion administrativa `KEEP`, `ALLOW`, `CANCEL` y `RESCHEDULE`.
- Justificacion y confirmacion explicita de las decisiones.
- Integracion con calendario y disponibilidad.
- Cancelacion administrativa y notificacion al propietario.

#### Evidencia utilizada

- Seis pruebas institucionales PostgreSQL 16 aprobadas.
- Diecisiete pruebas de integracion del verificador completo aprobadas.
- Dieciocho pruebas Vue especificas de ADMIN-005 aprobadas.
- Prueba de rollback transaccional ante error de notificacion aprobada.
- Cancelacion institucional y consulta de notificacion comprobadas
  anteriormente en Funnel.
- Pruebas Vue de actualizacion de la campana aprobadas.
- La compilacion general de MVP3 incluye la mejora de la campana.

#### EV-010: decision para el prototipo

La creacion de una actividad institucional no cancela automaticamente
reservas particulares en conflicto.

Los conflictos se registran y deben resolverse mediante una decision
administrativa explicita. El sistema conserva la justificacion y
los efectos de esa resolucion.

RF-023/v2 se adopta como comportamiento operativo del prototipo.
RF-023/v1 permanece documentado como antecedente historico.

Esta decision no constituye aprobacion normativa de la institucion.
La ratificacion y los procedimientos operacionales definitivos
quedan fuera del cierre del prototipo MVP3.

#### Seguimiento no bloqueante

- Regresion manual completa de unidades, gestores y actividades.
- Comprobacion adicional de la actualizacion de la campana sin F5.
- Ratificacion institucional futura de EV-010.
- Endurecimiento y despliegue productivo posterior.

No se realizaron migraciones ni cambios del backend para este cierre.

## ADMIN-006 - Configurar politicas institucionales de reserva

Prioridad: P1
Labels: `admin`, `reservas`, `reglas-negocio`, `architecture-approved`, `mvp3`
Estado: CERRADO MVP3 - implementación, pruebas automatizadas y diseño UX/UI aprobados (2026-10-20)

### Objetivo

Permitir que solo usuarios con rol administrador modifiquen el periodo de reserva, el plazo previo de confirmacion y los recursos sujetos a confirmacion grupal.

### Criterios de aceptacion

- [x] Un administrador puede publicar una nueva version del periodo cuyo valor inicial es siete dias.
- [x] Un administrador puede publicar una nueva version del plazo previo cuyo valor inicial es una hora.
- [x] Un administrador puede versionar recursos permitidos, jornada, intervalo y duraciones permitidas.
- [x] La política versionada clasifica recursos sujetos a confirmación
  grupal mediante `reservation_policy_group_resources`.
- [x] El flujo MVP2 utiliza mínimos por recurso, participantes autenticados,
  transiciones y snapshots de reserva.
- [x] El contrato administrativo permite configurar explícitamente
  `groupResources` con `resourceId` y `minimumParticipants`.
- [x] La publicación valida que cada recurso grupal esté permitido,
  sea `RESERVABLE` y tenga capacidad suficiente para su mínimo.
- [x] El historial administrativo expone la configuración grupal
  de cada versión.
- [x] Existe una interfaz administrativa para consultar, comparar
  y publicar políticas.
- [x] Un usuario normal no puede consultar el historial ni modificar estas politicas; solo recibe el DTO operativo minimo vigente.
- [x] El historial administrativo conserva valores, autoría y vigencias; la interfaz permite consultarlos.
- [x] El cambio normal crea una version inmutable con vigencia inmediata y se aplica a solicitudes creadas posteriormente.
- [x] Cada solicitud conserva la version vigente al crearse.

### Criterios aprobados diferidos (fuera de 3C)

- [ ] Un administrador puede previsualizar una correccion excepcional sobre solicitudes futuras `PENDING` o `CONFIRMED` seleccionadas.
- [ ] La correccion exige motivo, confirmacion explicita, auditoria e idempotencia por lote.
- [ ] La aplicacion revalida todas las solicitudes y es atomica: si una es incompatible, no cambia ninguna.
- [ ] La correccion no edita versiones historicas ni cancela solicitudes implicitamente.
- [ ] Una reversion se registra como una nueva correccion hacia la version anterior.

### Alcance de implementación 3C (MVP3)

1. Ampliar el contrato de publicación con `groupResources`, una colección
   de pares `resourceId` y `minimumParticipants`.
2. Conservar temporalmente el campo global `minimumParticipants` por
   compatibilidad; el mínimo específico por recurso es la referencia
   para las reservas grupales.
3. Validar IDs únicos, recursos permitidos, modo `RESERVABLE` y capacidad
   mayor o igual al mínimo grupal.
4. Persistir los recursos grupales como parte de cada versión publicada;
   no heredarlos silenciosamente cuando el administrador envía una
   configuración explícita.
5. Exponer configuración grupal, autoría y vigencias en el historial
   administrativo.
6. Implementar pantalla de consulta, edición, comparación y confirmación
   antes de publicar.
7. Validar en PostgreSQL 16 atomicidad, versionado, idempotencia y
   conservación de reservas históricas.

No forman parte de 3C las correcciones excepcionales de reservas
existentes. Su requisito aprobado permanece vigente para un
incremento posterior, sujeto a planificación.

### Arquitectura aprobada

- Persistir versiones en `reservation_policies`, recursos permitidos
  en `reservation_policy_resources` y clasificación grupal con mínimo
  por recurso en `reservation_policy_group_resources`.
- Asociar cada reserva mediante `reservations.policy_id`.
- Registrar excepciones en `reservation_policy_corrections` con version anterior/nueva, administrador, motivo, fecha UTC y lote.
- Separar `preview` y `apply` en rutas administrativas protegidas.
- `ADMIN-005` evoluciono en paralelo y ya dispone de una base backend MVP 2; la cancelacion y notificacion institucional fueron verificadas en Funnel. Permanecen pendientes la formalizacion de `EV-010` y la publicacion y verificacion de la mejora de la campana.

### Resultado implementado y evidencia

- Contratos: `GET /api/reservation-policy/current`, `GET /api/admin/reservation-policies` y `POST /api/admin/reservation-policies`.
- La publicacion exige `Idempotency-Key`: `201` nuevo, `200` replay identico y `409` replay divergente.
- El esquema protege version vigente unica, idempotencia, snapshot completo e inmutabilidad; el seed completa y marca una sola vez el bootstrap tecnico de recursos permitidos despues de cargar el catalogo.
- QA acepto/verifico localmente tras cuatro rondas. No se ejecuto el esquema actualizado en SQL Server/Azure SQL real; concurrencia fue validada estaticamente y `go vet` no se ejecuto en la ronda final por cuota.
- La vista previa/aplicación de correcciones excepcionales y su
  auditoría permanecen pendientes y fuera de 3C. La retencion institucional definitiva tambien sigue pendiente; las politicas referenciadas por reservas no pueden eliminarse.


### Cierre funcional y UX/UI - 2026-10-20

**Resultado: ADMIN-006 CERRADO para el alcance acordado de MVP3.**

#### Funcionalidad implementada

- Consulta de la política vigente.
- Editor guiado de reglas generales y confirmación grupal.
- Revisión de diferencias y confirmación antes de publicar.
- Publicación versionada con idempotencia y control de concurrencia.
- Historial administrativo con vigencias y reglas grupales.
- Protección de permisos administrativos.
- Conservación de las versiones utilizadas por reservas históricas.

#### Simplificación UX aprobada

- Navegación separada entre política vigente, configuración e historial.
- Eliminación de la casilla visual `Permitido` del editor.
- Configuración grupal solo para recursos activos, `RESERVABLE`
  e incluidos en la política vigente.
- Conservación de `resourceIds` como alcance interno versionado.
- Aviso de recursos que permanecen fuera de la política.
- Se evita duplicar visualmente la habilitación operativa del recurso.

#### Evidencia

- 56/56 pruebas de componentes Vue aprobadas.
- 37/37 pruebas frontend de reglas aprobadas.
- Compilación MVP3 mediante Vite completada correctamente.
- `git diff --check` sin errores.
- Frontend actualizado en el entorno de desarrollo mediante
  Caddy y Tailscale Funnel.
- HTTP 200 en la ruta de administración y `/healthz` correcto.
- Diseño UX/UI revisado y aprobado por el usuario.

#### Límites del cierre

- La validación HTTP 200 no equivale a una prueba funcional completa
  de publicación desde el navegador; no se publicó una política
  adicional durante la revisión visual.
- El selector de recursos permitidos sigue existiendo en el contrato
  y la base de datos, pero no se expone en la interfaz simplificada.
- Los recursos nuevos no ingresan automáticamente en una política vigente.
- Se mantienen los modos de recurso y los horarios globales actuales.
- No se introducen cambios arquitectónicos ni migraciones adicionales.
- Este cierre corresponde al entorno de desarrollo, no a producción.
- Las correcciones excepcionales sobre reservas existentes continúan
  fuera del alcance de este incremento.

---

## ARCH-V2-001 - Configuracion autonoma de instalaciones

Prioridad: P2
Labels: `architecture`, `technical-debt`, `database`, `backend`, `frontend`, `v2`
Estado: Backlog V2
Origen: revisión del dominio durante el cierre de ADMIN-006.

### Problema

El modelo MVP3 utiliza modos rígidos (`reservation_mode`) y políticas
globales versionadas. Esto dificulta representar instalaciones con
horarios y comportamientos distintos, incluso cuando pertenecen
a la misma sede.

### Objetivo

Permitir que cada instalación defina autónomamente sus características
de uso, disponibilidad y restricciones, sin depender de una política
institucional global para su configuración operativa.

### Alcance propuesto

- Reemplazar los modos rígidos por características configurables.
- Definir horarios semanales independientes por instalación.
- Permitir varias franjas horarias en un mismo día.
- Incorporar excepciones, cierres y restricciones temporales.
- Configurar individualmente duración, anticipación, frecuencia,
  exclusividad y confirmación grupal.
- Revisar el modelo de frecuencia para permitir restricciones
  por instalación o conjunto de instalaciones cuando corresponda.
- Eliminar la duplicidad entre habilitación del recurso y
  selección de recursos permitidos en políticas.
- Rediseñar los contratos y validaciones de reservas y disponibilidad.
- Reestructurar el modelo PostgreSQL y las pantallas administrativas.
- Preservar reservas históricas, snapshots y trazabilidad.
- Diseñar migraciones y pruebas de regresión antes de retirar
  las dependencias de `reservation_policies`.

### Decisión arquitectónica

La instalación será la fuente de su configuración operativa.
Los servicios de disponibilidad y reservas interpretarán y validarán
esa configuración mediante reglas de dominio compartidas.

No se propone un motor de reglas genérico ni una nueva capa
de políticas generales configurables.

### Exclusiones

- No implementar durante MVP3.
- No modificar ahora el contrato `resourceIds`.
- No refactorizar el backend ni PostgreSQL como parte de ADMIN-006.
- No condicionar el cierre de MVP3 a esta deuda.

### Criterios para iniciar V2

- Aprobar el catálogo de características configurables.
- Definir dependencias e incompatibilidades entre características.
- Diseñar el calendario operativo por instalación.
- Aprobar el nuevo modelo de datos y sus contratos API.
- Definir la estrategia de migración y trazabilidad histórica.

---

# Hito 6 - Reportes, infracciones y notificaciones

## REP-001 - Implementar vista Reportes

Prioridad: P2
Labels: `frontend`, `backend`, `reportes`
Estado registrado previamente (historico): Backlog

**Estado vigente (2026-10-27):** Implementado parcialmente.

**Evidencia vigente:** La vista presenta indicadores; REP-003 fue cerrado en MVP3.

**Seguimiento:** Analitica ampliada e infracciones pendientes.

### Contexto

`ReportsView.vue` ya muestra indicadores iniciales calculados desde reservas y recursos. La base incluye vistas adicionales de uso de recursos, horas punta e infracciones que pueden integrarse despues.

### Objetivo

Mostrar reportes iniciales desde vistas SQL.

### Criterios de aceptacion

- [x] Reporte uso de recursos.
- [x] Reporte horas punta.
- [x] Reporte infracciones por usuario.
- [x] Estados de carga/error.
- [x] Acceso restringido a admin.

### Resultado parcial

- `ReportsView.vue` ya no muestra `Proximamente...`.
- Muestra reservas activas, horas reservadas, recursos con uso, uso por recurso, estados y horas punta.
- Queda pendiente conectar infracciones y, si corresponde, vistas SQL analiticas dedicadas.

### Cierre de implementación local — 24-11-2026

<!-- REP001-LOCAL-CLOSURE-20261124 -->

**Estado actualizado:** implementación funcional local
completada, con 5/5 criterios de aceptación satisfechos.

**Evidencia:**

- `ReportsView.vue` presenta indicadores de reservas,
  uso de recursos, estados y horas punta.
- `InfractionsPanel.vue` está integrado en la vista
  Reportes y permite consultar el historial de
  infracciones de un usuario.
- REP-002 proporciona el registro y la consulta
  administrativa de infracciones mediante el backend.
- Las pruebas locales de REP-002, su integración
  HTTP/JWT/PostgreSQL y la regresión frontend
  fueron aprobadas.
- La revisión visual y funcional manual fue
  confirmada por el usuario.
- Commit `edb48c4`: servicio y endpoints privados
  de REP-002 incorporados al control de versiones.

**Alcance:** el criterio de infracciones se cumple
mediante historial por usuario. No se certifica
un reporte agregado institucional ni una exportación,
que no forman parte de los cinco criterios listados.

**Restricciones operativas:**

- REP-002 permanece deshabilitado por defecto.
- OAuth OBO real continúa pendiente de validación.
- No existe autorización de despliegue operativo.
- El cierre local no certifica producción.

Los estados históricos de esta sección se conservan
por trazabilidad.

## REP-003 - Corregir semantica y precision de indicadores

Prioridad: P1
Labels: `frontend`, `backend`, `reportes`, `bug`, `codex-ready`, `mvp3`
Estado: CERRADO MVP3 - pruebas y validacion funcional (2026-10-24)

### Contexto

La vista actual considera activa toda reserva cuyo estado no sea `CANCELLED`. Esto incluye reservas finalizadas, rechazadas o expiradas. Tambien redondea minutos con `Math.round`, por lo que 90 minutos se presentan como 2 horas y alteran los totales por recurso.

### Objetivo

Hacer que cada indicador tenga una definicion funcional explicita y represente los datos sin redondeos engañosos.

### Alcance sugerido para Codex

1. Definir `reservas activas` como estados activos y rango temporal vigente/futuro usando el helper temporal compartido.
2. Separar, si aporta valor, reservas confirmadas historicas de reservas actualmente accionables.
3. Calcular minutos como unidad base y formatear horas con una precision estable, por ejemplo `1 h 30 min`.
4. Aplicar la misma poblacion a KPI, uso por recurso y horas punta, o nombrar cada metrica si usa otra poblacion.
5. Agregar subtitulo o tooltip corto que explique periodo y criterio sin texto tecnico.
6. Cubrir estados `CONFIRMED`, `CANCELLED`, `REJECTED`, `EXPIRED`, pasada, en curso y futura.

### Criterios de aceptacion

- [x] Una reserva finalizada no aumenta `Reservas activas`.
- [x] Reservas canceladas, rechazadas y expiradas no cuentan como uso activo.
- [x] Noventa minutos no se muestran como dos horas completas.
- [x] Todos los widgets que dicen usar reservas activas comparten el mismo conjunto.
- [x] El periodo y criterio de cada KPI son comprensibles para administracion.
- [x] `npm run build` pasa.

### Archivos relevantes

- `frontend/src/views/ReportsView.vue`
- `frontend/src/utils/reservationTime.js`


### Evidencia de cierre

- Implementacion: frontend/src/utils/reportMetrics.js.
- Pruebas: frontend/src/utils/reportMetrics.test.js.
- Documento: docs/mvp3/cierre-rep003-reportes.md.
- Commit: 9a788ce.

## REP-002 - Implementar infracciones

Prioridad: P2
Labels: `backend`, `frontend`, `admin`, `reportes`
Estado sugerido: Backlog

### Objetivo

Permitir registrar infracciones de usuarios, asociadas opcionalmente a una reserva.

### Criterios de aceptacion

- [x] Endpoint para crear infraccion.
- [x] Endpoint para listar infracciones por usuario.
- [x] UI admin para registrar infraccion.
- [x] Trigger crea notificacion automaticamente.
- [x] Se registra auditoria.

### Evidencia de aceptación REP-002

<!-- REP002-CIERRE-POSTGRESQL-PERSISTENCIA -->

**Resultado: 5/5 criterios aceptados.**

- Creación y consulta HTTP/HTTPS: PASS.
- Panel administrativo: 8/8 PASS.
- Revocación concurrente: PASS.
- Persistencia PostgreSQL: infracción +1,
  auditoría +1 y notificación +1.

Documento:
`docs/mvp4/rep002-infracciones-cierre.md`.

Cierre funcional validado en PostgreSQL efímero.
El corte operacional corresponde a OPS-001.

## NOTIF-001 - Conectar campana de notificaciones

Prioridad: P1
Labels: `frontend`, `backend`, `notificaciones`, `mvp3`, `testing`
Estado registrado previamente (historico): En validacion MVP3

**Estado vigente (2026-11-11):** CERRADO TECNICAMENTE para el prototipo MVP3. Seis clases de notificaciones validadas en PostgreSQL 16; flujo HTTP real y campana verificados. Aceptacion institucional independiente.

**Evidencia vigente:** `TestParticipantsIntegrationConfirmedToAtRisk` aprobado con `POLIREDI_INTEGRATION=1`, `MVP_SCOPE=mvp3` y PostgreSQL 16 efimero. Se comprobaron `RESERVATION_CONFIRMED`, `RESERVATION_AT_RISK` y `RESERVATION_RECOVERED`, exactamente una vez cada una, y su consulta por el propietario. Verificador MVP3: PASS, salida 0 (2026-11-11).

**Seguimiento:** Mantener regresiones automatizadas y seguimiento de despliegue. Sin pendientes tecnicos de NOTIF-001 para el alcance validado del prototipo MVP3. No declarar certificacion de produccion.

### Evidencia adicional NOTIF-001 (2026-11-11)

- `MINIMUM_NOT_MET`: `TestExpirePendingGroupReservationsIntegration` PASS. Una notificacion no leida para el propietario; housekeeping repetido sin duplicaciones.
- `RESERVATION_CANCELLED`: `TestAdminCancellationNotificationPostgresIntegration` PASS. Destinatario correcto, administrador excluido y segundo intento rechazado sin duplicaciones.
- `RESERVATION_CANCELLED_INSTITUTIONAL`: `TestSchedulingConflictResolutionIntegration` PASS. Una notificacion para el propietario, sin exponer datos de terceros.
- Los tres escenarios fueron ejecutados con `MVP_SCOPE=mvp3` y PostgreSQL 16 efimero.
- Verificador MVP3: `CIERRE AUTOMATIZADO MVP3 POSTGRESQL 16: PASS`; codigo de salida 0.
- Cobertura: seis tipos de eventos validados en integracion. Smoke HTTP y aceptacion institucional pendientes.


### Validacion manual HTTP e interfaz (2026-11-11)

Resultado reportado por el ejecutor: PASS.

- GET autenticado de /api/notifications: HTTP 200.
- PATCH autenticado de /api/notifications/:id/read: HTTP 200.
- Estado de lectura persistido correctamente.
- Campana actualizada sin recargar la pagina.
- Health HTTPS y rechazo 401 sin autenticacion verificados previamente.
- Pendiente: evidencia E2E de generacion de eventos iniciados mediante HTTP.
- Esta validacion no constituye aceptacion institucional ni certificacion de produccion.

### Validacion automatizada HTTP (2026-11-11)

- `TestNotificationsAdminCancellationHTTPPostgres`: PASS.
- PostgreSQL 16 efimero y `MVP_SCOPE=mvp3`.
- `Fiber.App.Test` ejercito las rutas y el middleware HTTP reales.
- Cancelacion administrativa por `PATCH /api/reservations/cancel`: HTTP 200.
- Consulta autenticada: una notificacion `RESERVATION_CANCELLED` para el propietario.
- Lectura por usuario ajeno: HTTP 404, sin modificar la notificacion.
- Marcado propio: HTTP 200; estado `isRead=true` persistido.
- Cancelacion repetida: rechazada, sin duplicar notificaciones.
- Verificador MVP3: PASS, salida 0.
- Pendiente: smoke de generacion de evento contra un servidor HTTP independiente con MVP3.
- La aceptacion institucional y certificacion productiva no forman parte de esta validacion.

### Objetivo

Completar el ciclo de notificaciones internas sobre PostgreSQL 16:
consulta, lectura, aislamiento por usuario y generacion desde eventos
relevantes de reservas.

### Implementacion actual

- `GET /api/notifications` lista las notificaciones del usuario autenticado.
- `PATCH /api/notifications/:id/read` permite marcar como leida solo una
  notificacion perteneciente al usuario autenticado.
- IDs inexistentes y notificaciones ajenas responden como no encontradas,
  sin revelar pertenencia.
- La campana actualiza `isRead` y el contador sin recargar la aplicacion.
- Las no leidas se distinguen visualmente y mediante la etiqueta textual
  `Nueva`.
- Al activar una notificacion asociada a una reserva se navega al detalle
  de esa reserva.
- El control `Ver todas` se retiro mientras no exista una vista dedicada.
- MVP3 genera notificaciones transaccionales para:
  - `PENDING -> CONFIRMED`;
  - `HEALTHY -> AT_RISK`;
  - `AT_RISK -> HEALTHY`;
  - cancelacion por `MINIMUM_NOT_MET`;
  - cancelacion administrativa de una reserva ajena;
  - cancelacion causada por resolucion de conflicto institucional.
- MVP1 y MVP2 no generan estos nuevos side effects; la generacion se activa
  desde `MVP_SCOPE=mvp3`.

### Criterios de aceptacion

- [x] Endpoint para listar notificaciones del usuario.
- [x] Endpoint para marcar como leida.
- [x] Campana muestra contador real.
- [x] UI diferencia leidas/no leidas tambien mediante texto.
- [x] Maneja estado vacio.
- [x] `Ver todas` no se muestra mientras no exista destino funcional.
- [x] Usuario no puede marcar notificaciones ajenas.
- [x] Lectura/marcado fue verificado contra PostgreSQL 16 real.
- [x] `go test ./...`, `go vet ./...`, `npm test` y build MVP3 pasan.
- [x] Ejecutar smoke HTTP con servidor Fiber real en `MVP_SCOPE=mvp3` y PostgreSQL 16 efimero. Cancelacion administrativa, notificacion persistida, lectura autenticada, aislamiento e idempotencia: PASS. Otras cinco clases de eventos validadas en integracion.

### Evidencia 2026-09-24

- `TestNotificationsPostgresIntegration` paso contra
  `poliredi_postgres_1`.
- La prueba verifico lectura propia, marcado propio, rechazo de acceso
  cruzado y que la notificacion del segundo usuario permanece sin leer.
- La generacion de eventos esta cubierta por reglas automatizadas; queda
  pendiente el smoke integrado de las transiciones reales con runtime MVP3.

### Cierre técnico NOTIF-001 (2026-11-11)

- `TestNotificationsAdminCancellationHTTPPostgres`: PASS.
- Servidor Fiber real sobre `127.0.0.1`, puerto efimero.
- `MVP_SCOPE=mvp3` y PostgreSQL 16 efimero.
- Cancelacion administrativa HTTP: PASS.
- Consulta y marcado de notificaciones por HTTP: PASS.
- Aislamiento por usuario (`404`): PASS.
- Persistencia del estado leido e idempotencia: PASS.
- Seis clases de eventos validadas mediante pruebas de integracion.
- Campana y autenticacion del despliegue: validacion manual reportada PASS.
- `CIERRE AUTOMATIZADO MVP3 POSTGRESQL 16: PASS`.
- Codigo de salida: `0`.
- Resultado: cierre tecnico para el prototipo MVP3.
- Fuera del alcance: certificacion productiva y aceptacion institucional.

---

# Hito 7 - Backend/API

## API-001 - Filtrar recursos por sede, tipo y estado

Prioridad: P2
Labels: `backend`, `recursos`, `feature`
Estado registrado previamente (historico): Backlog

**Estado vigente (2026-10-27):** Implementado para MVP3.

**Evidencia vigente:** Filtros de recursos por sede, tipo y estado cerrados con ADMIN-003.

**Seguimiento:** Mantener pruebas de regresion.

### Objetivo

Mejorar `GET /api/resources` con filtros opcionales.

### Criterios de aceptacion

- [ ] Filtro por `venueId`.
- [ ] Filtro por `type`.
- [ ] Filtro por `isActive`.
- [ ] Mantiene compatibilidad con llamada actual sin filtros.

## API-002 - Filtrar reservas por usuario, fecha y estado

Prioridad: P1
Labels: `backend`, `reservas`, `feature`
Estado vigente (2026-11-25): CERRADO TECNICAMENTE LOCAL - 5/5 criterios

### Objetivo

Evitar que el frontend reciba todas las reservas cuando solo necesita un subconjunto.

### Criterios de aceptacion

- [x] `GET /api/reservations` acepta filtro por fecha/rango.
- [x] Permite filtrar por usuario autenticado.
- [x] Permite filtrar por estado.
- [x] Disponibilidad usa rango de fecha.
- [x] Mis Reservas usa usuario autenticado.

### Resultado implementado

- Se agrego `GET /api/reservations/mine` para reservas del usuario autenticado.
- Se incorporaron filtros opcionales por `date`, `from`, `to` y `status` en el listado administrativo.

### Cierre técnico local — 25-11-2026

<!-- API002-LOCAL-CLOSE-20261125 -->

**Estado: DONE local — 5/5 criterios.**

#### Contrato implementado

- `GET /api/reservations` conserva `RequireAdmin()`.
- `date` permite seleccionar un día de America/Santiago.
- `from` y `to` utilizan intervalos semiabiertos.
- Los rangos devuelven reservas que se solapan con ellos.
- `status` admite PENDING, CONFIRMED, CANCELLED,
  REJECTED y EXPIRED.
- Los filtros son opcionales y combinables según contrato.
- SQL parametrizado: los filtros no se interpolan.
- `/api/reservations/mine` conserva el acceso personal.
- Disponibilidad conserva la consulta por rango y
  la protección de datos de terceros.

#### Evidencia automatizada

- Validación de filtros y estados: PASS.
- HTTP 400 para parámetros inválidos: PASS.
- Autorización con RequireAdmin: HTTP 401/403 PASS.
- Regresión Go completa: PASS.
- go vet ./... y go build ./...: PASS.
- Regresión frontend: 150/150 PASS.
- npm run build: PASS.
- PostgreSQL 16 efímero: 9/9 subpruebas PASS.
- Integración realizada con el repositorio Go real.
- Contenedor temporal eliminado correctamente.

#### Alcance y limitaciones

La prueba PostgreSQL utilizó un esquema mínimo
compatible con la consulta, no todas las migraciones.

Las pruebas de autorización ejercitaron RequireAdmin
con identidades de prueba; no constituyen validación
end-to-end con Entra ID en Azure.

AdminView, ReportsView y ReservationsView mantienen
las consultas generales actuales para no alterar
estadísticas ni ocultar reservas históricas.
Los filtros nuevos quedan disponibles para consultas
acotadas cuando las vistas lo requieran.

No se alteraron bases institucionales, migraciones,
Azure ni experimentos SEC-006 y REP-002.
No constituye autorización para despliegue.
## API-003 - Usar usuario autenticado en operaciones protegidas

Prioridad: P0
Labels: `backend`, `auth`, `reservas`, `security`
Estado sugerido: Done

### Contexto

Algunas operaciones todavia reciben IDs de usuario desde el frontend, por ejemplo cancelacion.

### Objetivo

Evitar confiar en IDs enviados por cliente cuando el usuario ya viene en el token.

### Criterios de aceptacion

- [x] Crear reserva usa usuario autenticado si corresponde.
- [x] Cancelar reserva usa usuario autenticado/admin desde middleware.
- [x] El frontend no envia `requestedByUserId` fijo.
- [x] Usuarios no pueden operar reservas ajenas salvo admin.

### Resultado de implementacion

- `CreateReservation` toma el usuario desde `middleware.GetLocalUser`.
- `CancelReservation` toma el usuario desde `middleware.GetLocalUser`.
- Admin puede cancelar cualquier reserva.
- Usuario normal solo puede cancelar reservas donde `reservations.user_id` coincide con su usuario local.
- El frontend envia solo `reservationId` al endpoint de cancelacion.

## API-004 - Crear endpoint de disponibilidad sanitizado

Prioridad: P1
Labels: `backend`, `frontend`, `reservas`, `disponibilidad`, `security`, `ux`
Estado registrado previamente (historico): Partially Done

**Estado vigente (2026-10-27):** Implementado en el contrato vigente.

**Evidencia vigente:** Disponibilidad sanitizada con rango from/to, reservas, bloqueos y actividades.

**Seguimiento:** Revisar criterios historicos y mantener cobertura de privacidad.

### Contexto

La vista de disponibilidad necesita saber que horarios estan ocupados, pero un usuario normal no necesita recibir datos internos de reservas ajenas.

### Objetivo

Exponer un endpoint de disponibilidad por fecha o rango que entregue solo la informacion necesaria para pintar ocupacion.

### Criterios de aceptacion

- [x] El endpoint acepta fecha o rango de fechas.
- [x] Para usuario normal no expone `userId` de reservas ajenas.
- [x] Devuelve recurso, inicio y duracion para pintar ocupacion.
- [x] Incluye reservas y actividades programadas activas.
- [x] Incluye bloqueos de disponibilidad cuando esten disponibles.
- [x] La vista de disponibilidad consume este endpoint en lugar de depender de todas las reservas.
- [x] Admin mantiene acceso a detalle administrativo cuando corresponda.

### Resultado parcial de implementacion

- Se agrego `GET /api/availability/reservations`.
- Para usuarios normales, el handler limpia `userId`, nombre, email y RUT antes de responder.
- `GET /api/reservations` quedo protegido con `RequireAdmin`.
- El store frontend separa `availabilityReservations` de las reservas administrativas.
- `GetAvailabilityItems` unifica reservas y `scheduled_activities` con clave estable y sanitizacion para usuario normal.
- Actualizacion MVP3: `GetAvailabilityItems` integra `availability_blocks` y el handler acepta el rango `from`/`to` (fecha o RFC3339). Las comprobaciones E2E y de datos limites permanecen como seguimiento QA.

## API-005 - Centralizar validacion de administrador

Prioridad: P1
Labels: `backend`, `auth`, `admin`, `security`
Estado sugerido: Done

### Contexto

Algunas rutas administrativas validan rol dentro del handler. Para reducir errores futuros, conviene centralizar la regla de autorizacion.

### Objetivo

Crear middleware `RequireAdmin` y aplicarlo a rutas administrativas.

### Criterios de aceptacion

- [x] Existe middleware reutilizable para exigir usuario administrador.
- [x] Rutas como usuarios, reportes administrativos y futuras operaciones admin usan el middleware.
- [x] Usuario normal recibe 403.
- [x] Usuario no autenticado recibe 401 desde el middleware de autenticacion.
- [x] Se mantiene compatibilidad con modo local de desarrollo.

### Resultado de implementacion

- Se agrego `RequireAdmin` en `backend/internal/middleware/auth_middleware.go`.
- `GET /api/users` ahora se registra bajo un grupo admin protegido por `RequireAdmin`.
- `users_handlers.go` queda enfocado en obtener usuarios, sin duplicar validacion de rol.
- Las futuras rutas administrativas pueden colgar del grupo `admin` en `routes.go`.
- `go test ./...` pasa.

## API-006 - Crear endpoint de detalle de reserva por ID

Prioridad: P2
Labels: `backend`, `frontend`, `reservas`, `performance`, `security`, `codex-ready`, `mvp2`
Estado registrado previamente (historico): Ready for Codex

**Estado vigente (2026-10-27):** Implementado en codigo.

**Evidencia vigente:** Existe GET /api/reservations/:id, autorizacion backend y consumo frontend.

**Seguimiento:** Consolidar evidencia especifica de permisos y privacidad.

### Contexto

`ReservationDetailView.vue` carga la coleccion completa de reservas del usuario o del administrador y luego busca el ID en frontend. El costo y la exposicion de datos crecen con el historial aunque la pantalla solo necesita una reserva.

### Objetivo

Entregar el detalle minimo autorizado de una reserva mediante un endpoint dedicado.

### Alcance sugerido para Codex

1. Agregar `GET /api/reservations/:id` bajo autenticacion.
2. Permitir acceso al propietario y a administradores; responder de forma estable para inexistente o no autorizado.
3. Reutilizar una consulta de repositorio que incluya recurso, actividad y datos necesarios del usuario solo para admin.
4. Evitar exponer email, RUT u otros datos personales al propietario cuando no aporten al detalle.
5. Crear metodo de servicio/store frontend y migrar `ReservationDetailView.vue`.
6. Mantener el parametro `from` solo para decidir el destino de regreso, no para autorizar.

### Criterios de aceptacion

- [ ] Propietario obtiene su reserva por ID.
- [ ] Administrador obtiene cualquier reserva por ID.
- [ ] Usuario normal no obtiene una reserva ajena.
- [ ] La respuesta no incluye datos personales innecesarios.
- [ ] La vista de detalle no descarga la coleccion completa.
- [ ] Acceso desde Mis Reservas e Historial conserva el regreso correcto.
- [ ] `go test ./...` y `npm run build` pasan.

### Archivos relevantes

- `backend/internal/routes/routes.go`
- `backend/internal/handlers/reservations_handlers.go`
- `backend/internal/services/reservations_service.go`
- `backend/internal/repositories/reservations_repository.go`
- `frontend/src/services/reservations.service.js`
- `frontend/src/stores/reservations.js`
- `frontend/src/views/ReservationDetailView.vue`

---

# Hito 8 - Calidad, pruebas y seguridad

## QA-001 - Agregar pruebas backend para reglas de reservas

Prioridad: P0
Labels: `backend`, `testing`, `reservas`, `security`, `codex-ready`, `mvp1`
Estado registrado previamente (historico): Partially Done

**Estado vigente (2026-11-29):** Criterios funcionales cubiertos y validados localmente en PostgreSQL 16 efimero; CI remoto y cierre transversal pendientes.

**Evidencia vigente:** Existen pruebas Go de reglas, concurrencia, permisos e integracion PostgreSQL.

**Seguimiento:** Consolidar CI y pruebas completas de regresion.

### Objetivo

Crear pruebas deterministas de la capa servicio para cerrar las reglas criticas del MVP 1. `go test ./...` ya ejecuta pruebas reales de reloj de negocio, parsing JSON, reglas de horario y casos iniciales del servicio de reservas; falta ampliar cobertura sobre permisos, conflictos y rutas admin.

### Alcance sugerido para Codex

1. Extraer interfaces pequenas o dependencias inyectables para repositorio y reloj solo donde las pruebas lo necesiten.
2. Usar pruebas table-driven para validaciones puras y transiciones de estado.
3. Mantener una cantidad acotada de pruebas de integracion para SQL si existe ambiente reproducible; no exigir Azure SQL para toda la suite unitaria.
4. Cubrir primero `RES-009`, `RES-010` y `RES-011`.
5. Evitar sleeps y dependencia de `time.Now()` real.

### Casos minimos

- [x] Crear reserva valida.
- [x] Rechazar recurso inexistente.
- [x] Rechazar usuario inexistente.
- [x] Rechazar usuario normal sin RUT.
- [x] Rechazar recurso inactivo.
- [x] Rechazar recurso informativo.
- [x] Rechazar recurso solo admin para usuario normal.
- [x] Rechazar conflicto horario.
- [x] Rechazar `status` controlado por cliente o ignorarlo de forma segura segun contrato.
- [x] Crear siempre con estado inicial del servidor.
- [x] Rechazar duracion y horario operativo invalidos.
- [x] Clasificar y cancelar correctamente usando `APP_TIMEZONE` y reloj inyectable.
- [x] Rechazar usuario bloqueado.
- [x] Rechazar cruce con bloqueo.
- [x] Rechazar cruce con actividad programada.
- [x] Cancelar reserva propia.
- [x] Cancelar reserva como admin.
- [x] Rechazar cancelacion sin permisos.
- [x] Rechazar cancelacion de reserva inexistente.
- [x] Rechazar cancelacion duplicada.
- [x] Rechazar cancelacion de estado no activo.
- [x] Usuario normal no accede a endpoints admin.
- [x] `go test ./...` ejecuta pruebas reales y reporta paquetes con casos de test.

### Evidencia local QA-001 — 2026-11-29

- Validaciones de entrada y reloj inyectable: PASS.
- Frecuencia semanal y concurrencia PG16: PASS.
- Cancelacion autorizada, siete escenarios PG16: PASS.
- Creacion y conflictos, cuatro escenarios PG16: PASS.
- Elegibilidad de usuarios y recursos PG16: PASS.
- Bloqueo administrativo: PASS.
- Disponibilidad institucional: PASS.
- Autorizacion HTTP administrativa: PASS.
- `go test ./...` y `go vet ./...`: PASS.
- Registro: `docs/mvp4/qa001-regresion-backend.md`.
- Sin despliegue ni validacion de produccion institucional.
- CI GitHub Actions pendiente de resolver problema de billing.


## QA-002 - Agregar pruebas frontend basicas

Prioridad: P1
Labels: `frontend`, `testing`, `ux`, `accessibility`, `codex-ready`, `mvp1`
Estado registrado previamente (historico): Partially Done

**Estado vigente (2026-11-29):** Criterios funcionales automatizados y validados localmente; CI y pruebas E2E institucionales pendientes.

**Evidencia vigente:** Cierre MVP3 registra 43 pruebas de utilidades y 73 pruebas Vue.

**Seguimiento:** Ampliar cobertura de accesibilidad, router y flujos completos.

### Actualizacion 2026-08-20

La base automatizada frontend crecio y fue verificada nuevamente.

Evidencia local 2026-08-20:

- `npm test`: 25 pruebas correctas;
- `npm run build`: correcto;
- `git diff --check`: correcto.

La suite actual cubre utilidades de tiempo de negocio, reglas de reserva, disponibilidad, clasificacion/foco de reservas y configuracion de alcance.

La tarea permanece parcial porque aun falta cobertura directa de componentes Vue, router, autenticacion y flujos end-to-end.


### Objetivo

Agregar pruebas o checklist automatizado para pantallas criticas.

### Alcance sugerido para Codex

1. Agregar Vitest, Vue Test Utils y entorno DOM al `frontend/package.json`.
2. Mantener un script `test` reproducible y definir su ejecucion no interactiva para CI cuando corresponda.
3. Priorizar helpers temporales, store de autenticacion, formulario de reserva y guards del router.
4. Simular servicios HTTP; las pruebas de componentes no deben depender del backend real.
5. Mantener el checklist manual de navegador para responsive y foco como complemento, no sustituto permanente.

### Casos minimos

- [x] Render de disponibilidad.
- [x] Estados de carga/error.
- [x] Formulario de reserva valida campos.
- [x] Router no entra en bucle.
- [x] Ruta desconocida muestra Not Found.
- [x] Usuario normal no entra a rutas administrativas.
- [x] Cargas concurrentes del usuario comparten una sola solicitud.
- [x] Usuario sin RUT no puede abrir creacion de reserva.
- [x] Recurso no reservable no abre el formulario.
- [x] Conflicto de horario mantiene error visible en el modal.
- [x] Cancelacion exige confirmacion antes de llamar a la API.
- [x] Helpers temporales cubren futura, en curso, finalizada y zona horaria definida.
- [x] `npm test` y `npm run build` pasan para la base actual; falta ampliar los casos anteriores.

### Evidencia local QA-002 — 2026-11-29

- Utilidades Node: PASS.
- Componentes Vue y vistas: PASS.
- Router, autenticacion y stores incorporados a la suite oficial: PASS.
- Formulario: validaciones, error del backend y cancelacion: PASS.
- Disponibilidad: render, carga, error y restricciones: PASS.
- Solicitudes concurrentes: respuesta obsoleta descartada: PASS.
- Build Vite: PASS.
- Registro: `docs/mvp4/qa002-regresion-frontend.md`.
- Pendiente: E2E con navegador real y CI remota.
- Dependencias: cinco avisos moderados de npm audit,
  sin aplicar actualizaciones forzadas.


## UX-001 - Profesionalizar experiencia de disponibilidad y reserva

Prioridad: P1
Labels: `frontend`, `ux`, `reservas`, `disponibilidad`
Estado vigente: DONE técnico local (25-11-2026, 7/7 criterios)

### Contexto

La vista de disponibilidad ya permite reservar, pero la segunda revision UX detecto mejoras para reducir errores y hacer la experiencia mas institucional.

### Objetivo

Mejorar claridad, control y confianza durante seleccion de horario, creacion y cancelacion de reservas.

### Criterios de aceptacion

- [x] La seleccion de horario usa intervalos consistentes de 15 o 30 minutos.
- [x] El usuario ve el rango final completo antes de confirmar.
- [x] La UI muestra capacidad del recurso cuando exista.
- [x] Participantes se validan contra capacidad cuando corresponda.
- [x] Modos de reserva se muestran con etiquetas humanas, no codigos tecnicos.
- [x] Existe leyenda visual para disponibilidad, reservado, bloqueo, mantencion y actividad institucional.
- [x] La experiencia movil permite enfocarse en un recurso sin desplazamiento horizontal excesivo.

### Cierre técnico local — 25-11-2026

<!-- UX001-LOCAL-CLOSE-20261125 -->

**Resultado: DONE técnico local — 7/7 criterios.**

#### Cambios implementados

1. Selección horaria mediante intervalos de 15 o 30 minutos.
   Las nuevas publicaciones de políticas rechazan otros valores
   tanto en frontend como en backend.

2. Formulario de reserva con resumen previo completo:
   recurso, modalidad, capacidad, fecha, horario de inicio,
   horario de término y duración.

3. Capacidad del recurso visible cuando está definida
   correctamente.

4. Validación preventiva de cupos grupales.
   Se deshabilita la incorporación cuando se alcanza
   la capacidad, con aviso al usuario.
   El backend conserva el control transaccional y
   responde HTTP 409 ante conflictos de capacidad.

5. Modalidades de reserva presentadas con etiquetas
   comprensibles para el usuario.

6. Leyenda de cinco categorías:
   disponible, reservado, bloqueo, mantención
   y actividad institucional.
   La mantención se identifica mediante
   `activityType: MAINTENANCE`.

7. Navegación por recurso y adaptación responsive
   para pantallas móviles.

#### Commits de implementación

- `bd93900`: resumen previo, capacidad y modalidades.
- `eace964`: leyenda, clasificación y vista móvil.
- `c59e358`: control preventivo de cupos grupales.
- `27e0866`: validación institucional 15/30.

#### Evidencia de validación

- Regresión Go completa: PASS.
- go vet ./...: PASS.
- go build ./...: PASS.
- Pruebas Go específicas de intervalos: 2/2 PASS.
- Pruebas frontend existentes y nuevos componentes:
  165/165 PASS.
- Pruebas frontend adicionales de intervalos: 4/4 PASS.
- Total de pruebas frontend ejecutadas: 169 PASS.
- Compilación de producción Vite: PASS.
- Revisión móvil manual: reportada satisfactoria.

#### Compatibilidad y límites

Las políticas históricas mantienen su lectura
y sus intervalos anteriores.
Una nueva publicación debe seleccionar
15 o 30 minutos.

No se modificaron las migraciones, los datos
existentes ni las restricciones históricas de PostgreSQL.

La revisión móvil fue manual; no se realizó
comparación automatizada de capturas ni
se registró una medición de desbordamiento.

El cierre es técnico local. No incluye una
certificación end-to-end en Azure ni equivale
a una autorización de despliegue.

No se alteraron SEC-006, REP-002 ni otros
trabajos independientes del repositorio.

## UX-002 - Mejorar accesibilidad de modales y estados

Prioridad: P2
Labels: `frontend`, `ux`, `accessibility`
Estado sugerido: Backlog

### Objetivo

Reforzar accesibilidad ligera en flujos criticos.

### Criterios de aceptacion

- [ ] Botones iconicos tienen `aria-label`.
- [ ] Modales cierran con Escape.
- [ ] El foco vuelve al elemento que abrio el modal.
- [ ] Mensajes de exito usan `aria-live`.
- [ ] Errores usan `role="alert"` cuando correspondan.
- [ ] Los estados no dependen solo del color.

## UX-003 - Mostrar feedback preventivo de conflicto antes de confirmar reserva

Prioridad: P2
Labels: `frontend`, `ux`, `reservas`, `disponibilidad`, `codex-ready`, `mvp2`
Estado sugerido: Ready for Codex

### Contexto

El backend y `AvailabilitySection.vue` ya rechazan cruces de horario al confirmar. Sin embargo, el usuario puede cambiar duracion, fecha, hora o recurso dentro del modal y recien enterarse del conflicto al presionar confirmar.

Para MVP 2, el flujo debe prevenir mejor el error antes del submit, especialmente cuando el usuario ajusta duracion.

### Objetivo

Dar feedback inmediato o casi inmediato cuando la seleccion actual cruza con una reserva, taller, bloqueo o actividad institucional conocida por el frontend.

### Alcance sugerido para Codex

1. Exponer desde `AvailabilitySection.vue` una validacion reutilizable para la seleccion actual.
2. Pasar al formulario un mensaje preventivo o un flag de conflicto.
3. Recalcular conflicto al cambiar recurso, fecha, hora o duracion.
4. Mostrar el rango final completo antes de confirmar.
5. Deshabilitar `Confirmar Reserva` solo cuando el conflicto sea seguro.
6. Mantener la validacion final de backend como fuente de verdad.

### Criterios de aceptacion

- [ ] Al cambiar duracion, la UI avisa si el rango cruza con ocupacion existente.
- [ ] El formulario muestra inicio, termino y duracion final.
- [ ] Si el conflicto es seguro, el boton de confirmar queda deshabilitado.
- [ ] Si el frontend no puede validar por datos incompletos, el backend sigue mostrando error claro al confirmar.
- [ ] No se bloquean recursos `OPEN_USE` por concurrencia si su regla permite uso compartido.
- [ ] `npm run build` pasa.

### Archivos relevantes

- `frontend/src/components/availability/AvailabilitySection.vue`
- `frontend/src/components/forms/ReservationForm.vue`
- `frontend/src/components/forms/DateTimePicker.vue`
- `frontend/src/utils/reservationTime.js`

## SEC-001 - Revisar exposicion de secretos

Prioridad: P0
Labels: `security`, `documentacion`
Estado sugerido: Done

### Objetivo

Asegurar que credenciales reales no queden versionadas ni documentadas.

### Criterios de aceptacion

- [x] `.env` no aparece en git.
- [x] `.env.example` no contiene password.
- [x] Documentacion no contiene password real.
- [x] Se recomienda rotar claves si fueron expuestas en chat o capturas.

### Resultado de revision

- No se encontraron coincidencias de la clave real en archivos versionados.
- No se encontraron variables secretas activas con valor en archivos versionados.
- `.gitignore` protege archivos `.env` de raiz, backend y frontend.
- Los ejemplos de conexion quedaron comentados o con placeholders.
- Recomendacion: rotar la clave de Azure SQL porque fue compartida durante la configuracion local.

## SEC-002 - Revisar CORS para ambiente productivo

Prioridad: P2
Labels: `backend`, `security`
Estado sugerido: Done

### Contexto

El backend usaba `AllowOrigins: "*"`. Durante el despliegue online se necesitaba limitar y configurar origenes por ambiente.

### Objetivo

Configurar origenes permitidos por ambiente.

### Criterios de aceptacion

- [x] Desarrollo permite localhost.
- [x] Produccion limita origenes autorizados.
- [x] Configuracion viene por variable de entorno.

### Resultado de implementacion

- El backend lee `CORS_ALLOWED_ORIGINS`.
- El entorno local permite `http://localhost:5173`.
- El entorno online permite la URL de Azure Static Web Apps.
- La configuracion queda fuera del codigo y se define por variables de entorno del App Service.

### Archivos relevantes

- `backend/cmd/main.go`
- `backend/.env.example`

## SEC-003 - Limpiar logs de configuracion de autenticacion

Prioridad: P1
Labels: `backend`, `auth`, `security`
Estado sugerido: Done

### Contexto

El middleware de autenticacion imprime valores de configuracion de Entra ID al iniciar. Aunque no son passwords, conviene reducir exposicion en logs.

### Objetivo

Reemplazar logs de configuracion sensible por mensajes de estado seguros.

### Criterios de aceptacion

- [x] No se imprimen tenant, client ID ni issuer completos.
- [x] Si falta configuracion critica, el error es claro para diagnostico.
- [x] No se registran tokens, cabeceras ni datos personales innecesarios.
- [x] `go test ./...` pasa.

### Resultado de implementacion

- `RequireAuth` ya no imprime `ENTRA_TENANT_ID`, `ENTRA_API_CLIENT_ID` ni `ENTRA_ISSUER`.
- El backend solo informa si usa autenticacion Microsoft Entra ID o modo local de desarrollo.
- Se elimino el JWT crudo del usuario guardado en contexto porque no se usaba.
- Se quitaron correos de respuestas internas de error 500 en el middleware de autenticacion.
- Se corrigieron mensajes visibles con caracteres rotos en autenticacion.
- `go test ./...` pasa.

## SEC-004 - Checklist productivo de modo desarrollo

Prioridad: P1
Labels: `backend`, `deploy`, `security`
Estado sugerido: Validado por usuario

### Objetivo

Evitar que `DEV_AUTH_ENABLED=true` quede activo en un ambiente publico.

### Criterios de aceptacion

- [x] La documentacion de despliegue exige `DEV_AUTH_ENABLED=false`.
- [x] Existe verificacion manual antes de entrega.
- [x] Se evalua bloquear arranque si modo dev esta activo con origenes productivos.
- [x] El README explica que las cabeceras `X-Dev-Auth-*` son solo locales.

### Resultado de validacion

- El usuario confirmo que el checklist productivo de modo desarrollo esta validado para MVP 1.
- Para MVP 1 se mantiene como control manual/documental; un bloqueo automatico de arranque puede evaluarse despues si la operacion pasa de demo a produccion institucional.

## SEC-005 - No exponer errores internos en respuestas HTTP

Prioridad: P1
Labels: `backend`, `security`, `errors`, `observability`, `codex-ready`, `mvp1`
Estado registrado previamente (historico): Ready for Codex

**Estado vigente (2026-11-21):** CERRADO TECNICAMENTE en el alcance documentado en `docs/mvp4/01-sec005-respuestas-http.md`. No equivale a certificacion global de todos los endpoints.

**Evidencia vigente:** Se identifico propagacion de mensajes tecnicos en respuestas HTTP.

**Seguimiento:** Conservar las pruebas existentes; la cobertura adicional de endpoints y las pruebas institucionales reales de Entra ID siguen sujetas a los limites de la evidencia documentada.

### Contexto

Varios handlers y el middleware de autenticacion incluyen `err.Error()` en campos `detail` o `error` de la respuesta. Aunque el frontend no siempre lo muestre, cualquier cliente puede leer detalles de SQL, JWT o configuracion interna.

### Objetivo

Separar diagnostico interno de mensajes publicos, conservando respuestas utiles para el usuario y trazabilidad para desarrollo.

### Alcance sugerido para Codex

1. Crear un helper de respuesta de error con codigo HTTP, codigo publico estable y mensaje seguro.
2. Registrar el error tecnico en backend con contexto minimo y sin tokens, passwords, RUT ni datos personales innecesarios.
3. Reemplazar `err.Error()` en respuestas 500 de handlers y middleware.
4. Mantener mensajes de negocio controlados para conflictos, RUT faltante, recurso no reservable y permisos.
5. No diferenciar publicamente entre recurso privado inexistente y no autorizado cuando eso permita enumeracion.
6. Permitir detalle tecnico solo bajo una bandera local explicita, desactivada por defecto y prohibida en Azure.
7. Agregar pruebas que aseguren que respuestas 500 no contienen texto del error interno simulado.

### Criterios de aceptacion

- [ ] Ninguna respuesta 500 incluye `err.Error()` sin sanitizar.
- [ ] Errores de negocio conservan mensajes accionables y codigos estables.
- [ ] Logs internos permiten correlacionar el fallo sin exponer secretos.
- [ ] Autenticacion no devuelve detalle de validacion JWT o JWKS al cliente.
- [ ] Usuario normal no puede inferir existencia de datos ajenos por diferencias de error.
- [ ] `go test ./...` pasa.

### Archivos relevantes

- `backend/internal/middleware/auth_middleware.go`
- `backend/internal/handlers/reservations_handlers.go`
- `backend/internal/handlers/resources_handlers.go`
- `backend/internal/handlers/workshops_handlers.go`
- `backend/internal/handlers/users_handlers.go`


### Cierre técnico consolidado — 2026-11-21

- Evidencia principal:
  `docs/mvp4/01-sec005-respuestas-http.md`.
- Sanitización HTTP y clasificación de errores:
  técnicamente validadas en el alcance documentado.
- Suite completa Go y `go vet ./...`: PASS.
- Compilación frontend: PASS.
- Los criterios históricos sin evidencia de cobertura
  global permanecen sin marcar.
- No implica despliegue productivo autorizado.

## SEC-006 - Vincular identidad Entra mediante tenant y OID

Prioridad: P1
Labels: `backend`, `auth`, `security`, `entra`, `mvp4`
Estado vigente (2026-10-27): Pendiente

### Problema

El middleware autentica el token de Microsoft Entra ID,
pero resuelve inicialmente la cuenta local mediante email,
y despues sincroniza `oid` y `tid`.

La asociacion de identidad debe revisarse para evitar
vinculaciones incorrectas ante cambios o reutilizacion de
direcciones de correo.

### Criterios de aceptacion

- [x] Definir identidad institucional estable por tenant y OID.
- [x] Documentar el tratamiento de usuarios historicos.
- [x] Evitar vinculaciones automaticas inseguras por coincidencia de email.
- [x] Probar cambios de email, tenant y cuenta institucional.
- [x] Conservar auditoria sin exponer informacion sensible.

### Referencias

- `backend/internal/middleware/auth_middleware.go`
- `backend/internal/repositories/users_repoository.go`
- `RNF-001`

---

# Hito 9 - Documentacion y entrega FIP/tesis

### Evidencia de aceptación SEC-006

<!-- SEC006-CIERRE-INTEGRACION-PG16-20261125 -->

**Resultado:** 5/5 criterios aceptados.

**Identidad estable:** integración tenant/OID PASS;
correo cambiado, reasignado y tenant diferente
verificados sin vinculación automática insegura.

**Usuarios históricos:** vinculación autorizada,
aprobaciones, preservación, concurrencia y
reversión de auditoría comprobadas.

**Privilegios:** restricciones PostgreSQL PASS.

**Auditoría:** controles SQL de identidad y
auditoría incluidos en el verificador integral PASS.

**Documentación:** `docs/mvp4/sec006-identidad-entra-cierre.md`.

**Evidencia:** seis integraciones PostgreSQL 16
confirmadas, sin FAIL ni SKIP.

**Límite:** cierre funcional de los cinco criterios
de SEC-006. El riesgo de concurrencia de revocación
administrativa debe verificarse separadamente
en REP-002; la puesta en marcha sigue condicionada
a OPS-001 y a las validaciones de despliegue.

## DOC-001 - Actualizar README principal

Prioridad: P1
Labels: `documentacion`
Estado sugerido: Ready for Codex

### Objetivo

Actualizar `README.md` con stack real, instalacion, ejecucion, Azure SQL y autenticacion.

### Criterios de aceptacion

- [x] Describe frontend, backend y base de datos actual.
- [x] Explica variables de entorno.
- [x] Explica como ejecutar backend y frontend.
- [x] Explica como validar `/api/health`.
- [x] No contiene secretos.

### Resultado de implementacion

- `README.md` describe stack vigente, Azure SQL, variables de entorno, ejecucion local, rutas principales, demo online y checklist MVP 1.

## DOC-002 - Documentar arquitectura

Prioridad: P1
Labels: `documentacion`, `arquitectura`
Estado registrado previamente (historico): Done

**Estado vigente (2026-10-27):** Actualizado documentalmente el 2026-10-27.

**Evidencia vigente:** Arquitectura sincronizada mediante commit b62b53d.

**Seguimiento:** Mantener actualizacion ante futuros cambios.

### Objetivo

Completar `docs/02-arquitectura.md` con diagrama y descripcion de flujo.

### Criterios de aceptacion

- [x] Describe frontend Vue.
- [x] Describe backend Go/Fiber.
- [x] Describe autenticacion Entra ID.
- [x] Describe Azure SQL Database.
- [x] Describe flujo de reserva.
- [x] Incluye diagrama Mermaid.

### Resultado de implementacion

- `docs/02-arquitectura.md` documenta componentes, autenticacion, base de datos, flujo de reserva y despliegue inicial.

## DOC-003 - Documentar flujo de reservas

Prioridad: P1
Labels: `documentacion`, `reservas`
Estado sugerido: Done

### Objetivo

Completar `docs/06-flujo-reservas.md`.

### Criterios de aceptacion

- [x] Describe flujo usuario normal.
- [x] Describe flujo admin.
- [x] Describe validaciones de conflicto.
- [x] Describe estados de reserva.
- [x] Incluye diagrama de secuencia o actividad.

### Resultado de implementacion

- `docs/06-flujo-reservas.md` describe creacion, cancelacion, validaciones frontend/backend/base de datos, reglas UX y pruebas recomendadas.

## DOC-004 - Documentar requisitos, historias y casos de uso

Prioridad: P1
Labels: `documentacion`, `requisitos`
Estado registrado previamente (historico): Done

**Estado vigente (2026-10-27):** Actualizado documentalmente el 2026-10-26.

**Evidencia vigente:** 38 requisitos revisados mediante commit 57e1970.

**Seguimiento:** Completar revision posterior de historias y casos de uso.

### Objetivo

Consolidar requisitos funcionales, requisitos no funcionales, historias de usuario y casos de uso principales de Poli-REDI.

### Criterios de aceptacion

- [x] Existe documento dedicado en `docs/`.
- [x] Incluye actores principales.
- [x] Incluye requisitos funcionales y no funcionales.
- [x] Incluye historias de usuario con criterios de aceptacion.
- [x] Incluye casos de uso principales.
- [x] Incluye trazabilidad inicial contra backlog.

### Resultado de implementacion

- Se creo `docs/08-requisitos-historias-casos-uso.md`.
- El documento queda como fuente viva para alcance funcional, historias, casos de uso y trazabilidad inicial.

## DOC-005 - Documentar roadmap de MVPs

Prioridad: P1
Labels: `documentacion`, `mvp`, `roadmap`
Estado registrado previamente (historico): Done

**Estado vigente (2026-10-27):** Actualizado documentalmente el 2026-10-27.

**Evidencia vigente:** Roadmap sincronizado mediante commit 2c67321.

**Seguimiento:** Mantener coherencia con decisiones posteriores.

### Objetivo

Formalizar los MVPs incrementales de Poli-REDI, indicando que implementa cada uno, su estado y sus criterios de cierre.

### Criterios de aceptacion

- [x] Existe documento dedicado en `docs/`.
- [x] Define cantidad y nombre de MVPs.
- [x] Describe proposito, alcance y estado de cada MVP.
- [x] Relaciona MVPs con tareas del backlog.
- [x] Relaciona MVPs con requisitos, historias o casos de uso.
- [x] Incluye criterios de cierre y dependencias entre MVPs.

### Resultado de implementacion

- Se creo `docs/09-mvps-roadmap.md`.
- El proyecto queda organizado en cuatro MVPs: base tecnica funcional, flujo usuario completo, administracion institucional, y entrega/calidad/soporte.

## DOC-006 - Documentar guia de documentacion y legibilidad

Prioridad: P1
Labels: `documentacion`, `calidad`, `codigo`
Estado sugerido: Done

### Objetivo

Formalizar criterios para documentar codigo, SQL y Markdown sin agregar comentarios redundantes ni alterar comportamiento.

### Criterios de aceptacion

- [x] Existe documento dedicado en `docs/`.
- [x] Define que comentar y que evitar.
- [x] Cubre Go, Vue/JavaScript, SQL Server y Markdown.
- [x] Registra contratos criticos de Poli-REDI.
- [x] Indica validaciones esperadas segun tipo de cambio.

### Resultado de implementacion

- Se creo `docs/12-guia-documentacion-legibilidad.md`.
- Se agregaron comentarios de alto valor en autenticacion, reservas, manejo temporal y triggers SQL.

---

# Hito 10 - Despliegue

## DEPLOY-001 - Definir estrategia de despliegue

Prioridad: P2
Labels: `deploy`, `documentacion`
Estado sugerido: Done

### Objetivo

Definir donde se desplegaran frontend y backend.

### Opciones a evaluar

- Azure App Service para backend.
- Azure Static Web Apps para frontend.
- Variables de entorno en Azure.
- Dominio o URL institucional.

### Criterios de aceptacion

- [x] Documento corto con alternativa elegida.
- [x] Variables necesarias definidas.
- [x] Pasos de despliegue inicial documentados.

### Resultado de implementacion

- Se eligio Azure Static Web Apps para frontend.
- Se eligio Azure App Service para backend desplegado con Docker.
- Se uso Azure SQL Database existente como base de datos.
- Se conecto Microsoft Entra ID para login real en nube.
- Se configuraron variables `VITE_*` en GitHub Actions para compilar el frontend.
- Se agrego `staticwebapp.config.json` para fallback de rutas Vue.
- La demo online quedo operativa en `https://purple-ground-0205c9f10.7.azurestaticapps.net/`.

### Archivos relevantes

- `.github/workflows/azure-static-web-apps-purple-ground-0205c9f10.yml`
- `frontend/public/staticwebapp.config.json`
- `backend/cmd/main.go`

## DEPLOY-002 - Preparar backend para produccion

Prioridad: P2
Labels: `backend`, `deploy`, `security`
Estado sugerido: Done

### Criterios de aceptacion

- [x] Puerto configurable.
- [x] CORS configurable.
- [x] Logs no exponen secretos.
- [x] Variables de Azure SQL definidas en entorno.
- [x] Health check disponible.

### Resultado de implementacion

- El backend usa `PORT` desde variables de entorno.
- El backend usa `CORS_ALLOWED_ORIGINS` para separar local y nube.
- Las credenciales de Azure SQL se mantienen fuera del repositorio.
- `/api/health` permite validar que el App Service este activo.
- La imagen Docker del backend puede desplegarse en Azure App Service.

## OPS-001 - Plan de corte desde Google Calendar legado

Prioridad: P0
Labels: `operacion`, `documentacion`, `reservas`, `deploy`
Estado sugerido: Ready for Codex

### Contexto

La operacion real puede seguir usando calendarios Google como sistema legado. Si Poli-REDI entra en operacion sin plan de corte, existe riesgo de doble reserva, informacion desactualizada y usuarios operando en dos fuentes distintas.

### Objetivo

Definir y ejecutar un plan minimo para mover la operacion desde Google Calendar hacia Poli-REDI.

### Criterios de aceptacion

- [ ] Calendarios Google vigentes inventariados.
- [ ] Cada calendario legado tiene recurso equivalente en Poli-REDI.
- [ ] Se define fecha y hora de congelamiento del legado.
- [ ] Reservas futuras criticas se migran o registran en Poli-REDI.
- [ ] Se comunica que nuevas reservas se crean solo en Poli-REDI.
- [ ] Google Calendar queda como consulta historica temporal o respaldo.
- [ ] Se valida que no existan dobles reservas en el periodo de transicion.

### Resultado parcial

- Se creo `docs/11-plan-corte-google-calendar.md` con plan de corte operativo, riesgos y criterios de aceptacion.
- La integracion automatica con Google Calendar queda fuera de MVP 1.
- Se recibieron y analizaron cinco calendarios iCal unicos: Cancha 1, Cancha 2, Cancha 3, Sala Multiuso y Sala de Musculacion/Gimnasio.
- Se detecto y excluyo una copia duplicada de Sala Multiuso.
- Se propuso el mapeo de cada calendario recibido al recurso equivalente de Poli-REDI; falta validacion operativa del usuario.
- Se adapto la disponibilidad para incluir `scheduled_activities`: el administrador ve el titulo original y el usuario normal ve un bloque institucional sin datos personales.
- La expansion preliminar produjo 217 ocurrencias futuras y detecto 14 solapamientos heredados, ademas de talleres duplicados respecto de la planilla oficial.
- La carga de eventos y el congelamiento del legado siguen pendientes; no se ha ejecutado importacion sobre Azure SQL.


### Actualización operativa — 25-11-2026

<!-- OPS001-READINESS-20261125 -->

**Estado: preparación del corte pendiente.**

El inventario iCal de julio de 2026 es histórico.
Las 217 ocurrencias corresponden al período
14-07-2026 a 30-09-2026 y no acreditan reservas
futuras vigentes al 25-11-2026.

El mapeo de cinco calendarios es preliminar.
Los 14 solapamientos identificados deben
reevaluarse con exportaciones actuales.

Se incorporó al plan una matriz de equivalencias,
controles de preparación y condiciones GO / NO-GO.

No se ha autorizado importación, congelamiento
de Google Calendar ni despliegue operativo.

### Archivos relevantes

- `docs/11-plan-corte-google-calendar.md`
- `docs/07-backlog.md`
- `docs/09-mvps-roadmap.md`

---


### Estado operativo — 25-11-2026

<!-- OPS001-DEFERRED-20261125 -->

**Estado: DOCUMENTADO — EJECUCIÓN POSTERGADA.**

OPS-001 permanece abierto y conserva su prioridad P0.

La preparación documental está completada, pero el
usuario ha decidido ejecutar el corte en una etapa
posterior, sin fecha comprometida.

Para retomar OPS-001 será necesario:

- Obtener exportaciones actuales de Google Calendar.
- Confirmar equivalencias y recursos institucionales.
- Conciliar reservas futuras y resolver conflictos.
- Designar responsables y fecha de congelamiento.
- Validar la carga en un entorno de prueba.
- Obtener autorización institucional para el corte.

No se autoriza importación de eventos, modificación
de calendarios, congelamiento del legado ni escritura
sobre PostgreSQL operativo.

Los criterios de aceptación permanecen abiertos.

## QA-003 - Hacer coherente el seed temporal con su fecha de uso

**Estado:** Cerrado y verificado en Azure SQL el 2026-07-21

**Severidad QA:** P2 - Medio

**Responsable sugerido:** Desarrollador

### Contexto

QA detecto que `database/seed_today_temp.sql` se presentaba como un seed temporal para pruebas "de hoy", pero usaba fechas fijas del 2026-07-14. La correccion calcula una fecha base institucional mediante `Pacific SA Standard Time` y deriva desde ella reservas, participantes, bloqueos y actividades. El encadenamiento con `schema.sql` y `seed.sql` fue ejecutado correctamente en Azure SQL.

### Correccion requerida

- Verificar que la fecha base corresponde al dia institucional de `America/Santiago`.
- Ejecutar el script corregido despues de `database/schema.sql` y `database/seed.sql` en una base descartable.

No modificar requisitos, reglas de reserva ni el alcance de los incrementos posteriores para resolver esta tarea.

### Criterios de aceptacion

- [x] El nombre, encabezado y comportamiento del script describen el mismo proposito por inspeccion estatica.
- [x] El script deriva sus fechas desde el dia institucional de ejecucion.
- [x] Reservas, participantes, bloqueos y actividades usan una fecha base comun por inspeccion estatica.
- [x] El script se ejecuta despues de `database/schema.sql` y `database/seed.sql` sin errores en una base descartable.
- [x] `go test ./...`, `go vet ./...`, `npm test` y `npm run build` continúan aprobando.

### Evidencia de QA

- Detectado el 2026-07-21 durante la validacion del incremento tecnico 1 de politicas.
- `database/schema.sql` y `database/seed.sql` fueron reportados como ejecutados correctamente sobre una base limpia.
- El 2026-07-21 Azure SQL ejecuto todos los lotes de `seed_today_temp.sql` sin errores en 1,936 segundos: 8 reservas, 6 participantes, 2 bloqueos, 3 actividades programadas y 3 notificaciones insertadas; el lote finalizo con `Commands completed successfully`.

---

# Inventario historico de datos duros detectados

Revision realizada durante la conexion de actividades reales.

## Datos que ya pueden reemplazarse por Azure SQL

- `frontend/src/components/layout/NotificationBell.vue`: falta marcar notificaciones como leidas; relacionado con `NOTIF-001`.
- No quedan pantallas principales con `Proximamente...` en `frontend/src/views`.

## Datos duros resueltos

- `frontend/src/components/layout/HeaderBar.vue`: el saludo usa el nombre del usuario autenticado.
- `frontend/src/components/layout/UserMenu.vue`: nombre, correo, rol y avatar iniciales vienen del usuario autenticado o de la cuenta Microsoft.
- `frontend/src/views/SettingsView.vue`: muestra datos reales de la cuenta autenticada.
- `frontend/src/views/ReservationsView.vue`: lista reservas propias para usuarios normales y todas las reservas para administradores.
- `frontend/src/views/ReservationDetailView.vue`: muestra detalle real de reservas propias o globales segun rol.
- `frontend/src/views/ReservationsView.vue`: concentra reservas activas e historial, con fuente de datos segun rol.
- `frontend/src/views/AdminView.vue`: muestra resumen administrativo con recursos y reservas reales.
- `frontend/src/views/ReportsView.vue`: muestra indicadores calculados desde reservas y recursos reales.
- `frontend/src/views/UsersView.vue`: lista usuarios reales desde Azure SQL para administradores.
- `frontend/src/views/DashboardView.vue`: instalaciones y proximas reservas ahora vienen de stores/API.
- `frontend/src/components/dashboard/ReservationsPanel.vue`: ya no contiene reservas locales.
- `frontend/src/components/layout/NotificationBell.vue`: ya no contiene notificaciones locales.
- `frontend/src/components/forms/ReservationForm.vue`: se quito `participants: 10` porque aun no se persiste en base de datos.
- `frontend/src/views/ResourcesView.vue`: ya carga recursos reales desde Azure SQL.

## Datos estaticos que pueden mantenerse por ahora

- `frontend/src/components/layout/Sidebar.vue`: menu de navegacion.
- Accesos rapidos del dashboard: eliminados de la vista actual para simplificar el panel principal.
- `frontend/src/components/availability/CalendarMini.vue`: nombres de meses y dias.
- `frontend/src/components/forms/DateTimePicker.vue`: opciones de duracion centralizadas en `frontend/src/utils/reservationRules.js` y alineadas con la validacion backend de `RES-011`.

---

# Prioridades vigentes tras el cierre MVP3

1. Completar seguridad HTTP e identidad institucional:
   `SEC-005`, `SEC-006`.
2. Resolver accesibilidad y responsive:
   `BACK-021`, `BACK-022`.
3. Consolidar pruebas y evidencias funcionales:
   `QA-001`, `QA-002`, `NOTIF-001`, `RF-022`.
4. Completar reportes e infracciones:
   `REP-001`, `REP-002`.
5. Completar instalacion PostgreSQL MVP3:
   `INFRA-007`.
6. Finalizar documentacion, operacion y decisiones
   institucionales necesarias para MVP4.

# Orden recomendado de ejecucion (historico)

## Bloque 1 - Verificacion final de reglas MVP 1

1. Verificar online `RES-009` con una reserva de hora conocida en local y Azure.
2. Verificar online `RES-010` con request manipulado y transiciones invalidas.
3. Verificar online `RES-011` con apertura, ultimo bloque valido, cierre excedido y duracion invalida.
4. `QA-001` Ampliar pruebas backend para permisos, conflictos y casos aun no cubiertos.
5. `QA-003` Corregir o renombrar el seed temporal para que su fecha coincida con su proposito declarado.

Estas tareas ya tienen implementacion inicial. Antes de cerrar el MVP 1 falta evidencia desplegada y ampliar cobertura de permisos/conflictos que no queda cubierta por las pruebas unitarias actuales.

## Bloque 2 - Flujo visible y coherencia transversal MVP 1

1. `BACK-020` Impedir seleccion de instalaciones no reservables.
2. `BACK-021` Corregir shell responsive y controles globales.
3. `BACK-022` Completar accesibilidad de modales y calendario.
4. `BACK-023` Estabilizar navegacion y carga de sesion.
5. `SEC-005` No exponer errores internos en respuestas HTTP.
6. `BACK-018` Terminar carrusel y dashboard.
7. `BACK-024` Hacer reproducible la instalacion frontend y retirar duplicados muertos.
8. `QA-002` Agregar regresion frontend automatizada para los flujos corregidos.

## Bloque 3 - Cierre de flujo usuario MVP 2

1. `RES-012` Aplicar la ventana, frecuencia y liberacion de oportunidad aprobadas.
2. `RES-008` Registrar participantes con cuenta, bloquear `PENDING` y cancelar al vencer bajo el minimo.
3. `API-002` Filtrar reservas por fecha/rango/estado.
4. `API-004` Filtrar disponibilidad e integrar ocupaciones institucionales.
5. `API-006` Consultar detalle de reserva por ID.
6. `UX-003` Prevenir conflictos antes de confirmar.
7. `NOTIF-001` Completar leidas/no leidas y destino real de notificaciones.

## Bloque 4 - Administracion y analitica

1. `RES-004` Completar integracion de bloqueos; actividades programadas ya estan incorporadas.
2. `ADMIN-004` Crear bloqueos de disponibilidad.
3. `ADMIN-003` CERRADO MVP3: gestion administrativa de sedes y recursos (EV-012).
4. `ADMIN-002` Completar gestion de usuarios.
5. `ADMIN-005` Programacion institucional y resolucion de conflictos aprobada.
6. `ADMIN-006` CERRADO MVP3: administración de políticas; rediseño estructural diferido a `ARCH-V2-001`.
7. `REP-003` Corregir semantica y precision de indicadores.
8. `REP-002` Completar infracciones.

# Recomendacion historica de tareas Codex-ready

La siguiente tarea para el agente de desarrollo debe ser la verificacion desplegada de `RES-009`, `RES-010` y `RES-011`. Si esa evidencia pasa, continuar con `QA-001` para ampliar cobertura de permisos/conflictos y luego `SEC-005`.

# Notas importantes

- No volver a usar scripts PostgreSQL en Azure SQL.
- No guardar passwords en documentos ni en archivos versionados.
- Cualquier tarea que toque autenticacion debe probarse con usuario real de Entra ID.
- Cualquier tarea que toque reservas debe probar conflicto horario.
- Antes de cerrar una tarea, ejecutar como minimo:

```bash
cd backend
go test ./...

cd ../frontend
npm test
npm run build
```

# Protocolo de mantenimiento de documentacion

Fecha de inicio: 2026-07-05

Desde esta fecha, cualquier intervencion sobre `Poli-REDI` debe cerrar con una revision de la documentacion viva del proyecto.

## Regla operativa

- Si una tarea se completa, actualizar su estado sugerido, criterios de aceptacion y resultado de implementacion.
- Si una tarea queda parcialmente resuelta, mantenerla abierta y agregar resultado parcial con lo pendiente.
- Si durante el trabajo aparece una necesidad nueva, agregarla como tarea nueva en el hito correspondiente.
- Si cambia el alcance de una tarea existente, actualizar contexto, objetivo y archivos relevantes.
- Si cambia una funcionalidad, revisar tambien requisitos, historias de usuario y casos de uso.
- Si cambia arquitectura, instalacion, base de datos, backend, frontend o flujo de reservas, actualizar el documento tecnico correspondiente en `docs/`.
- Si se toca autenticacion, reservas, base de datos o seguridad, dejar evidencia de pruebas o de la razon por la que no pudieron ejecutarse.
- Si no hay impacto documental, registrar explicitamente en el cierre del trabajo que no se requirio cambio en `docs/`.

## Responsable

Codex queda encargado de revisar y mantener `docs/` cada vez que trabaje sobre `Poli-REDI`, con foco minimo en `docs/07-backlog.md`, `docs/08-requisitos-historias-casos-uso.md` y `docs/09-mvps-roadmap.md`.

## BACK-024 - Completar retiro de SQL Server legacy

Prioridad: P0
Labels: `backend`, `database`, `postgresql`, `migration`, `ev-011`
Estado actual: Cerrado tecnicamente; scripts historicos conservados

### Contexto

PostgreSQL 16 es el motor vigente. EV-011 detecto restos compilados de la etapa SQL Server y esta tarea retira o migra todos los restos ejecutables.

### Alcance

- [x] Migrar la escritura/publicacion de politicas a PostgreSQL conservando idempotencia y serializacion.
- [x] Migrar `notifications_repository.go` a PostgreSQL y agregar `PG16_0009_full_notifications.sql`.
- [x] Retirar el modulo antiguo de talleres tras confirmar que la superficie institucional lo reemplaza y que PG16_0006 protege solapes de reservas.
- [x] Retirar `scheduled_activities_repository.go` tras confirmar que no poseia consumidores reales.
- [x] Eliminar `go-mssqldb` tras retirar su ultimo import compilado.
- [ ] Mantener los scripts T-SQL solo como archivo historico o moverlos a una ubicacion legacy claramente identificada.
- [ ] Ejecutar `go test ./...` y `go vet ./...` despues del retiro.

### Criterio de cierre

El backend compilable no contiene imports ni consultas SQL Server salvo material historico no ejecutable.

## INFRA-006 - Automatizar provisionamiento PostgreSQL MVP2

Prioridad: P0
Labels: `infra`, `postgresql`, `mvp2`, `quadlet`
Estado registrado previamente (historico): En validacion 14D

**Estado vigente (2026-10-27):** Implementado para la cadena MVP2; validacion restante segun checklist.

**Evidencia vigente:** Quadlet prepara migraciones 0001 a 0010 y existe verificador efimero.

**Seguimiento:** No extrapolar este cierre al bootstrap MVP3.

### Contexto

`infra/local/quadlet/install.sh` instala en volumen nuevo el bootstrap, el seed
y `PG16_0001` a `PG16_0010`. La compuerta efimera permite probar la cadena sin
modificar el volumen de desarrollo habitual.

### Criterios

- [x] El instalador aplica las migraciones MVP2 en orden sobre un volumen nuevo.
- [x] `PG16_0010` es transaccional e idempotente sobre una base ya inicializada.
- [ ] `MVP_SCOPE=mvp2` solo se habilita cuando el esquema requerido existe.
- [x] Existe verificacion automatizada de esquema, participantes, programacion institucional y disponibilidad MVP2.
- [x] La superficie MVP1 continua protegida mediante `MVP_SCOPE=mvp1` y sus pruebas de rutas.

### Evidencia 2026-08-20 - bootstrap PostgreSQL completo

`infra/local/quadlet/install.sh` fue actualizado para que una base nueva cargue
el seed MVP1 y todas las migraciones `PG16_0004` a `PG16_0010`. El scope HTTP
permanece independiente del nivel fisico del esquema.

### Evidencia 2026-08-25 - compuerta efimera MVP2

Se agregaron `infra/local/quadlet/verify-mvp2-ephemeral.sh` y
`database/postgres/check/PG16_verify_mvp2.sql`. Su primera ejecucion completa
en WSL permanece pendiente y se registra en `docs/15-checklist-cierre-mvp2.md`.

## INFRA-007 - Completar bootstrap y migraciones PostgreSQL MVP3

Prioridad: P1
Labels: `infra`, `postgresql`, `mvp3`, `migrations`
Estado vigente (2026-10-27): Pendiente

### Problema

Existen quince migraciones PostgreSQL versionadas,
pero `infra/local/quadlet/install.sh` prepara
automaticamente solo `PG16_0001` a `PG16_0010`.

Esto no garantiza un esquema MVP3 completo al iniciar
una base nueva mediante el instalador de desarrollo.

### Criterios de aceptacion

- [x] Documentar el inventario y orden de las 15 migraciones.
- [x] Validar las dependencias entre migraciones.
- [x] Preparar bootstrap MVP3 reproducible en entorno efimero.
- [x] Verificar comportamiento ante datos existentes.
- [x] Comprobar permisos del rol runtime y auditorias.
- [x] Documentar respaldo y procedimiento de recuperacion.
- [x] Evitar recrear o eliminar volumenes existentes.
- [x] No modificar la base del prototipo durante pruebas efimeras.


### INFRA-007 — Recuperación y cadena completa

<!-- INFRA007-CHAIN29-RECOVERY-20261125 -->

**Resultado validado el 25-11-2026:**

- Bootstrap MVP3 y seed: PASS.
- Cadena completa PG16_0001–PG16_0029: PASS.
- 31/31 scripts ejecutados en PostgreSQL efímero.
- Respaldo custom, restauración e integridad: PASS.
- Reutilización segura de volumen temporal: PASS.
- ACL de auditorías y columnas administrativas
  con SEC-006: PASS.

La migración `PG16_0029` se validó con permisos
MVP3 y SEC-006; mantiene los permisos restrictivos
del esquema más reciente.

**Pendiente:** prueba de actualización con datos
heredados, auditoría funcional sobre la cadena vigente
y validación de reinstalación sobre volumen existente.

El entorno operativo no fue modificado.



### INFRA-007 — Datos y volumen existentes

<!-- INFRA007-EXISTING-VOLUME-20261125 -->

**Resultado: PASS en PostgreSQL 16 efímero.**

- Se inicializó una base nueva.
- Se insertó y verificó un dato de control.
- Se eliminó el contenedor temporal.
- Se creó otro contenedor con el mismo volumen temporal.
- El dato original permaneció íntegro.
- Los scripts de inicialización no se reejecutaron.
- El instalador fue inspeccionado y no se identificó
  una operación de eliminación del volumen nombrado.
- El volumen operativo de Poli-REDI no fue modificado.

**Alcance:** se valida reutilización y conservación
de datos. No se acredita una actualización de esquema
sobre una base heredada ni se autoriza ejecutar
migraciones en infraestructura persistente.



### Cierre técnico local — 25-11-2026

<!-- INFRA007-FINAL-LOCAL-20261125 -->

**Estado actualizado: 8/8 criterios verificados
para el alcance técnico local.**

Evidencia acumulada:

- Bootstrap MVP3: PASS.
- Secuencia 0001–0029: 31/31 scripts PASS.
- Respaldo y restauración PostgreSQL: PASS.
- Conservación y reutilización de volumen: PASS.
- Restricción ACL de auditorías: PASS.
- Compatibilidad MVP3 / SEC-006 de PG16_0029: PASS.
- TestSEC006ExecutorRealPostgresIntegration: PASS.
- TestSEC006UserPrivilegesPostgresIntegration: PASS.

Las pruebas Go verificaron operaciones administrativas
autorizadas, auditoría atómica y rechazo de escrituras
privilegiadas desde el runtime.

**Limitación documentada:** el bootstrap MVP3 aislado
conserva permisos históricos amplios sobre `users`.
La protección de columnas administrativas y el modelo
de ejecutor separado corresponden a la cadena completa
SEC-006 / MVP4.

**Restricciones operativas:**

- Ninguna migración se aplicó al PostgreSQL persistente.
- No se modificaron los volúmenes operativos.
- El cierre no autoriza despliegue institucional.
- La migración de datos heredados a una instancia
  operativa requiere procedimiento y autorización
  independientes.
- SEC-006 mantiene sus pendientes de coordinación
  segura y despliegue.


### Referencias

- `infra/local/quadlet/install.sh`
- `database/postgres/migrations/`
- `docs/03-base-de-datos.md`
- `docs/10-guia-redeploy.md`

### SEC-006 — Cierre de validación MVP4

- Validación técnica: completada en PG16 y PG17.
- Migraciones 0016–0025: verificadas en entornos efímeros.
- `apply` público: deshabilitado.
- Despliegue persistente: no autorizado.
- Pendiente: coordinación segura entre bases del clúster.
- Evidencia: `docs/mvp4/sec006-sql-draft/SEC006_VALIDATION_CLOSURE.md`.

### REP-002 — Hallazgo de revocación concurrente (24-11-2026)

Se reprodujo un registro de infracción posterior al bloqueo confirmado
de un administrador, causado por lecturas de autorización sobre un
snapshot `SERIALIZABLE` sin bloqueo de fila.

La migración aditiva `PG16_0028` y la prueba de regresión quedaron
registradas en `e3b8458`, con resultado PASS en PostgreSQL efímero.

**Validación técnica:** 28/28 migraciones PASS; privilegios del nuevo
rol y trigger PASS; regresión concurrente PASS; E2E API → OBO simulado →
HTTPS → JWT → PostgreSQL PASS.

**Pendiente:** validación manual del panel, OBO real y autorización de
despliegue. REP-002 permanece deshabilitado.

**Informe técnico:** [Hallazgo REP-002: revocación concurrente](./rep002-hallazgo-concurrencia-revocacion.md).

### REP-002 — Regresión frontend (24-11-2026)

<!-- REP002-FRONTEND-REGRESSION-20261124 -->

Regresión global aprobada: 43 pruebas Node.js y 95 pruebas
Vue/Vitest (138/138 PASS). Build Vite aislado PASS.

No se modificó el frontend publicado. La interfaz REP-002
permanece deshabilitada. Pendientes: validación visual aislada,
OBO real y autorización de despliegue.

### REP-002 — Validación visual

<!-- REP002-VISUAL-IDENTITY-APPROVED -->

Identidad visual aprobada utilizando `ReportsView.vue` y los
estilos originales de Poli-REDI, con API simulada.

Pendiente: validación manual funcional, accesibilidad y
responsive. El despliegue continúa deshabilitado.

### REP-002 — Cierre de validación técnica local

<!-- REP002-LOCAL-VALIDATION-COMPLETE -->

**Estado: validación local completada.**

- Integración backend y PostgreSQL: PASS.
- Concurrencia y privilegios: PASS.
- E2E con JWT y OBO simulado: PASS.
- Frontend: 138/138 PASS.
- Build aislado: PASS.
- Identidad visual y pruebas funcionales manuales: PASS.

La validación manual fue confirmada por el usuario.

Pendientes operativos independientes: OBO real,
autorización de despliegue y activación controlada.

**No habilitar REP-002 en producción todavía.**


### Evidencia de bootstrap reproducible — 25-11-2026

<!-- INFRA007-BOOTSTRAP-PG16-20261125 -->

**Resultado:** PASS en PostgreSQL 16 efímero.

- 15/15 migraciones MVP3 y seed en orden.
- 17/17 scripts SQL ejecutados.
- Bootstrap de rol runtime y tablas de auditoría presentes.
- Persistencia de datos confirmada tras reinicio.
- Volumen de producción/prototipo sin modificaciones.

Se confirma que `install.sh` ya incorpora las migraciones
`PG16_0011` a `PG16_0015`; la descripción anterior
del problema era histórica y estaba desactualizada.

**Pendientes:** permisos efectivos del rol runtime,
auditoría funcional, migración con datos existentes,
respaldo/restauración y cierre documental de seguridad
de volúmenes.

La instalación operativa existente no fue modificada.

## DISPLAY-001 - Cronograma informativo público

**Clasificación:** ampliación posterior al cierre técnico local MVP4 `d86b361`.
**Prioridad:** P1 para pantalla física, sujeto a aprobación institucional.
**Estado:** implementación versionada y pruebas locales Go/Vue/PG16 HTTP de privacidad y solo lectura PASS (2026-11-28); revisión visual, caducidad PENDING y autorización institucional pendientes.

**Objetivo:** pantalla de solo lectura para exhibir cronograma diario sin
identificación de personas, datos privados ni operaciones de reserva.

**Requisitos:** RF-027, RNF-001, RNF-005, RNF-008, RNF-010, RNF-013.
**Historia:** HU-020. **Caso de uso:** CU-012.
**Evidencia:** `docs/mvp4/display001-pantalla-informativa.md`, `docs/mvp4/display001-review.md` y `infra/local/quadlet/verify-display001-pg16-ephemeral.sh`.
**Límite:** endpoint deshabilitado por defecto y sin autorización productiva.

## Corte final MVP4 — 2026-11-29

**Estado:** CIERRE TÉCNICO LOCAL RATIFICADO.

Regresión final Go: PASS.

Frontend: 195/195 pruebas PASS.

PostgreSQL 16 efímero:
MVP3/SEC-006, REP-002, RES-012 y DISPLAY-001 PASS.

QA-001, QA-002, SEC-006, REP-002,
RES-012 y DISPLAY-001 cuentan con
evidencia de validación técnica local.

RF-022 conserva la opción A ratificada.

No se autoriza despliegue institucional,
migración persistente, OBO real,
activación pública ni corte OPS-001.

Referencia:
`docs/mvp4/acta-cierre-final-2026-11-29.md`.
