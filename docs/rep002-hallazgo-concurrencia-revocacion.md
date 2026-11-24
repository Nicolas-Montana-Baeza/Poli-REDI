# REP-002 — Hallazgo de concurrencia en revocación administrativa

**Fecha de validación:** 24-11-2026
**Proyecto:** Poli-REDI MVP4
**Clasificación:** Seguridad / autorización / concurrencia
**Estado:** Mitigación implementada. Regresión de concurrencia y E2E con 28 migraciones aprobados en PostgreSQL efímero.

## 1. Resumen del hallazgo

Durante la validación de REP-002 se identificó que una transacción
`SERIALIZABLE` podía registrar una infracción aunque otra transacción
hubiera bloqueado previamente al administrador y confirmado el cambio.

La comprobación de `users.is_admin` e `users.is_blocked` se ejecutaba
mediante consultas sin bloqueo de fila, utilizando el snapshot de la
transacción que registraba la infracción.

## 2. Reproducción confirmada

Entorno: PostgreSQL 16 efímero, sin acceso a la base persistente.

Secuencia:

1. La transacción A inició en aislamiento `SERIALIZABLE`.
2. A fijó su snapshot cuando el actor era administrador no bloqueado.
3. La transacción B estableció `users.is_blocked = true`.
4. B confirmó exitosamente la revocación.
5. A invocó `rep002_create_infraction_snapshot`.
6. La inserción se confirmó pese a la revocación anterior.

**Resultado previo:** `RIESGO REPRODUCIDO`.

## 3. Causa técnica

El aislamiento `SERIALIZABLE` no garantiza que cada lectura observe
el último estado confirmado de un usuario cuando la transacción ya
dispone de un snapshot anterior.

Las comprobaciones de autorización en `PG16_0026` y `PG16_0027`
consultaban al actor sin bloquear su fila.

Esto permitía una ejecución equivalente a un orden serial donde
la autorización se evaluaba antes de la revocación, aunque la
infracción se confirmase posteriormente.

## 4. Impacto

Posibilidad de registrar infracciones administrativas después de
que el bloqueo de un administrador hubiera sido confirmado.

Se verificó el riesgo en una instancia efímera de pruebas; no se
afirma que haya ocurrido en el entorno operativo.

## 5. Mitigación implementada

Migración aditiva:

`database/postgres/migrations/PG16_0028_rep002_actor_concurrency_guard.sql`

La migración incorpora:

- Rol `poliredi_rep002_actor_lock`, sin LOGIN.
- Función de autorización con `SECURITY DEFINER`.
- Consulta `SELECT ... FOR SHARE` sobre la fila del actor.
- Trigger `BEFORE INSERT` de `user_infractions`.
- Permisos delimitados para ejecutar el bloqueo, sin conceder
  modificación de `is_admin` ni `is_blocked`.

El bloqueo establece una coordinación transaccional con las
actualizaciones concurrentes del actor.

No se modificaron retrospectivamente las migraciones 0026 y 0027.

## 6. Evidencia de validación

Prueba de regresión:

`backend/internal/adminexecutor/rep002_concurrent_revocation_integration_test.go`

Secuencia verificada:

1. A fija su snapshot.
2. B bloquea al administrador y confirma.
3. A intenta registrar la infracción.
4. PostgreSQL rechaza la operación.
5. No queda registrada una infracción del actor.

Resultado:

`REP002: CONCURRENCIA CORREGIDA PASS`

También se verificó la aplicación de las 28 migraciones con el seed
MVP1 sobre PostgreSQL 16 efímero.

**Commit de corrección:** `e3b8458`.

## 7. Validaciones anteriores y pendientes

El E2E `API → OBO simulado → HTTPS → JWT → PostgreSQL` aprobó
antes de la corrección, con las migraciones 0001–0027.

**Commit de E2E anterior:** `7f31196`.

Validaciones completadas:

- Cadena PostgreSQL 16: migraciones 0001–0028 y seed MVP1, PASS.
- Privilegios efectivos del rol de bloqueo, función y trigger, PASS.
- Regresión de revocación concurrente, PASS.
- E2E API → OBO simulado → HTTPS → JWT → PostgreSQL, PASS.
- Creación, consulta y rechazo de solicitudes inválidas, PASS.

Limitaciones y pendientes:

- El intercambio OAuth OBO fue simulado, no ejecutado contra Microsoft Entra.
- Falta la validación manual del panel administrativo habilitado
  únicamente en un entorno aislado.
- No existe autorización para desplegar ni habilitar REP-002.

La regresión aprobada demuestra la corrección del escenario
reproducido, no la ausencia de todas las carreras posibles.

## 8. Restricciones de despliegue

REP-002 permanece deshabilitado por defecto.

No se autorizó aplicar la migración sobre PostgreSQL persistente,
habilitar las rutas administrativas públicas ni publicar el frontend.

La autorización operativa y el cierre del ticket requieren las
validaciones pendientes.

## 9. Regresión global frontend — 24-11-2026

<!-- REP002-FRONTEND-REGRESSION-20261124 -->

Validación ejecutada en la rama `feature/mvp4`:

- Node.js (`node --test`): 43/43 pruebas aprobadas.
- Vue/Vitest (`happy-dom`): 95/95 pruebas aprobadas.
- Total frontend: 138/138 pruebas aprobadas.
- Vite 8.3.4: compilación aislada aprobada.
- Compilación realizada con `VITE_REP002_ADMIN_UI_ENABLED=false`.
- El directorio `dist` operativo no fue sobrescrito.

La suite fue separada por ejecutor: Node.js para pruebas
nativas y Vitest con DOM simulado para componentes Vue.

Resultado: no se detectaron regresiones en las pruebas
automatizadas ejecutadas.

Pendientes: prueba visual manual del panel con API simulada,
OBO real y autorización de despliegue.

## 10. Validación visual de identidad Poli-REDI

<!-- REP002-VISUAL-IDENTITY-APPROVED -->

La primera demostración del panel utilizaba una maqueta genérica
que no respetaba la identidad visual de Poli-REDI.

Se corrigió la demostración temporal para reutilizar:

- La vista original `ReportsView.vue`.
- La hoja global de estilos `src/style.css`.
- Los componentes y estilos propios del proyecto.
- Los stores Vue/Pinia con datos simulados.

**Resultado:** identidad visual aprobada mediante revisión
del usuario.

**Alcance:** demostración local aislada. No incluye el layout
global completo ni conexiones al backend operativo.

**Pendientes:** verificar manualmente las operaciones del panel,
los estados de error, la navegación por teclado y las vistas
responsivas.

La demostración no acredita OAuth OBO real ni autoriza
el despliegue de REP-002.

## 11. Cierre de validación local — 24-11-2026

<!-- REP002-LOCAL-VALIDATION-COMPLETE -->

El usuario confirmó la aprobación de las pruebas manuales
realizadas sobre la demostración aislada de REP-002.

**Comprobaciones aprobadas:**

- Consulta del historial de infracciones.
- Registro administrativo con confirmación previa.
- Actualización del historial tras el registro.
- Mensajes de autorización denegada (403).
- Mensajes de servicio no disponible (503).
- Navegación mediante teclado.
- Presentación responsive a 360, 768 y 1440 píxeles.
- Integración con la identidad visual original de Poli-REDI.

**Evidencia automatizada acumulada:**

- PostgreSQL 16: 28 migraciones aplicadas.
- Regresión de revocación administrativa: PASS.
- Privilegios administrativos: PASS.
- E2E HTTP/JWT/PostgreSQL: PASS, con OBO simulado.
- Frontend: 138 pruebas aprobadas.
- Build aislado Vite: PASS.

**Conclusión:** validación técnica local de REP-002 completada.

Esta conclusión reemplaza los pendientes anteriores de
validación visual y funcional manual.

**Restricciones que permanecen:**

- OAuth OBO real contra Microsoft Entra no validado.
- Despliegue operativo no autorizado.
- Rutas REP-002 deshabilitadas por defecto.
- PostgreSQL persistente sin modificaciones.

El cierre local no equivale a autorización de producción.
