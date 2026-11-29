# UX-003 — Feedback preventivo de conflictos

**Fecha:** 2026-11-29
**Rama:** `feature/ux003-feedback-preventivo`
**Base:** `93e27bb`
**Estado:** implementación y regresión local PASS.

## Implementación

- `AvailabilitySection.vue` proporciona la comprobación
  usando la disponibilidad correspondiente a la fecha.
- `ReservationForm.vue` reacciona al recurso, horario
  y duración seleccionados.
- Un conflicto conocido muestra un aviso accesible y
  deshabilita la confirmación.
- Al corregir la selección desaparece el aviso.
- `OPEN_USE` conserva las reglas de uso compartido.
- La comprobación preventiva no sustituye al backend.

## Validación

- Pruebas específicas de duración y corrección: PASS.
- Cambio de instalación: PASS.
- Uso compartido y bloqueo de OPEN_USE: PASS.
- Disponibilidad no verificable: PASS.
- Regresión general de componentes: PASS.
- Pruebas unitarias frontend: PASS.
- Build Vite: PASS.
- `git diff --check`: PASS.

Marcador: `POLIREDI-UX003-FULL-REGRESSION-PASS`.

## Límites

- No se modifica la API ni PostgreSQL.
- Las pruebas de formulario simulan eventos de Vue.
- No constituye validación E2E con navegador real.
- No se autoriza despliegue institucional.
- DISPLAY-001, SEC-006 y REP-002 quedan fuera del alcance.
