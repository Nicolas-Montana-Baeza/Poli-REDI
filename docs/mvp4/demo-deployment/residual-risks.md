# Riesgos y pendientes

## Seguridad

Hallazgos del escaneo congelado anterior de Caddy:

- CVE-2026-116587: HIGH.
- CVE-2026-116585: MEDIUM.
- CVE-2026-116586: MEDIUM.

Los hallazgos no se consideran resueltos ni aceptados
formalmente. La variante DEMO R10-TS no cuenta con
un nuevo escaneo integral de vulnerabilidades.

La exposicion publica se limita a demostracion.

## Licencias

- 349 identidades inventariadas.
- 336 con evidencia documental.
- Cobertura documental: 96,28%.
- 13 identidades sin evidencia suficiente.
- 2 textos pendientes de clasificacion manual.
- Obligaciones de redistribucion pendientes.
- Licencia propia del proyecto pendiente.

## Recuperacion y operacion

- Respaldo PostgreSQL restaurado y verificado.
- Diez secretos respaldados mediante cifrado AES256.
- Copia fisica independiente pendiente.
- Recuperacion integral de la aplicacion pendiente.
- Arranque en frio DEMO pendiente.
- Arranque automatico de Windows/WSL pendiente.
- Healthcheck del Caddy publicado anterior pendiente.

La aceptacion funcional no equivale a certificacion
de seguridad ni autorizacion institucional.
