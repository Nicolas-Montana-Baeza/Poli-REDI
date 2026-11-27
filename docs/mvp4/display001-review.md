# Lista de comprobaciones pendientes DISPLAY-001

- No se toca el despliegue vigente ni se habilita `DISPLAY001_ENABLED`.
- Revisar `git diff --check` y alcance exclusivamente DISPLAY-001.
- Ejecutar pruebas Go (`go test ./... -count=1`, `go vet ./...`).
- Ejecutar pruebas frontend (`npm test`, `npm run test:components`, `npm run build`).
- Revisar endpoint público desde entorno aislado con base efímera.
- Aprobar semántica de ocupaciones PENDING y expiración sin housekeeping en lectura pública.
- Aprobar visibilidad del cronograma con la administración del polideportivo.
- Comprobar visualmente 1920×1080, 1366×768 y 320 px.
- No cerrar como producción ni publicar habilitación de Funnel hasta revisión.
