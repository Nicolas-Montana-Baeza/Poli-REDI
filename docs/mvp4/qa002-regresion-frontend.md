# QA-002 — Regresión frontend

Fecha: 2026-11-29
Rama: `feature/qa002-regresion-frontend`
Base: `93e27bb`

## Alcance

Se incorporan los directorios `src/router`, `src/stores`
y `src/auth` al comando `npm run test:components`.

Pruebas nuevas:

- `ReservationForm.qa002.test.js`: formulario válido,
  validaciones, errores y confirmación de cancelación.
- `reservations.qa002.test.js`: disponibilidad,
  solicitudes concurrentes y recuperación de errores.
- `AvailabilitySection.qa002.test.js`: render,
  carga, error, usuario sin RUT, recursos no reservables
  y apertura de formulario.

## Validaciones

- `npm test`: PASS.
- `npm run test:components`: PASS.
- `npm run build`: PASS.
- `git diff --check`: PASS.

## Límites

Las pruebas utilizan dobles de stores y servicios:
no requieren backend ni PostgreSQL.

No constituyen pruebas E2E con navegador real.
No se realizó despliegue institucional.

La CI remota sigue pendiente de certificación.

`npm ci` informó cinco vulnerabilidades moderadas.
QA-002 no modifica dependencias ni utiliza
`npm audit fix --force`.
