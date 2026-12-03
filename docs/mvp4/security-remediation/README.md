# Remediacion de seguridad MVP4 — R4 a R8

Fecha: 2026-12-03.

## Alcance

Construccion y evaluacion de candidatos en almacenamiento OCI aislado.
No constituye autorizacion de despliegue ni certificacion institucional.

## Componentes candidatos

- API: R4, Fiber 2.52.14.
- AdminExecutor: R4.
- Housekeeping: R4.
- PostgreSQL: R5, PostgreSQL 16.16 y gosu 1.20 recompilado.
- Caddy: R8, Caddy 2.11.9.

Las aplicaciones Go utilizan UID 101 y GID 102.
PostgreSQL conserva UID 70.
Caddy utiliza UID/GID 1000.

## Evidencia

Los resultados de Trivy R4-R8 mantienen la base historica.
Govulncheck utiliza una base diferente y se registra por separado.

Los identificadores OCI corresponden a candidatos locales,
no a imagenes desplegadas ni necesariamente publicadas en un registro.

## Reproducibilidad

Se conservan dependencias Go, recetas OCI y el commit de gosu.

Las recetas derivadas requieren sus imagenes padre exactas.
Todavia se requiere fijar los repositorios y paquetes Alpine,
documentar los contextos completos de compilacion y conservar
los artefactos originales de frontend.

No se declara reproducibilidad binaria completa.

## Riesgos pendientes

- CVE-2026-116585, CVE-2026-116586 y CVE-2026-116587 en go-jose/v3.
- Revision de resultados complementarios de Govulncheck.
- Procedencia y licencias de componentes recompilados.
- Escaneo final con bases actualizadas.
- Integracion TLS, SEC006, Entra y OBO.
- Actualizacion de plantillas Quadlet.
- Respaldo de las imagenes candidatas finales.
- Regresion integral y autorizacion de transicion operacional.

La ausencia de hallazgos de un escaner no equivale a ausencia de riesgo.

SECURITY-GATE: REVIEW-REQUIRED.

## Resultado complementario R8

Trivy: 690 hallazgos originales frente a 3 residuales.
Reduccion historica: 99,57%.

Govulncheck:

- Caddy R8: cero avisos detectados en fuente y binario.
- AdminExecutor R4: cero avisos detectados en binario.
- Housekeeping R4: cero avisos detectados en binario.
- gosu de PostgreSQL R5: cero avisos detectados en binario.
- API R4: tres avisos detectados en binario.

Avisos abiertos de API:

- GO-2026-4950.
- GO-2026-6865.
- GO-2026-6888.

Consultar r8-api-advisories.txt para modulos, versiones y simbolos.

Los resultados binarios no prueban por si solos la alcanzabilidad
desde las rutas HTTP habilitadas en el sistema.

La ausencia de avisos go-jose/v3 en Govulncheck no invalida
los hallazgos de Trivy.

El parche original de gosu fue conservado byte por byte y
su aplicacion sobre el commit upstream fue verificada.
Los archivos go.mod y go.sum resultantes coinciden con R5.

Estado: candidatos pendientes de aceptacion.
No se autoriza despliegue mediante este documento.
