# SEC-006 — Identidad Entra y vinculación histórica

## Identidad institucional

La identidad institucional estable se determina por el par
**tenant ID + object ID (OID)** de Microsoft Entra ID.

El correo electrónico es un atributo modificable y no
constituye una clave suficiente para vincular cuentas.

Las identidades de tenants distintos no deben fusionarse
por compartir dirección de correo.

## Usuarios históricos

Los usuarios existentes requieren una vinculación explícita
y autorizada con su identidad institucional.

No se permite vincular automáticamente cuentas históricas
por coincidencia de correo electrónico.

El proceso debe preservar los datos de la cuenta original
y rechazar aprobaciones ausentes, vencidas, inválidas,
utilizadas indebidamente o con conflictos de identidad.

La administración de la vinculación está sujeta a las
restricciones de identidad, privilegios y auditoría
verificadas en la integración.

## Evidencia ejecutada

Verificador:

`infra/local/quadlet/verify-mvp3-policies-ephemeral.sh`

Integraciones PostgreSQL 16 confirmadas:

- `TestSEC006EntraIdentityPostgresIntegration`
- `TestSEC006HistoricalLinkPostgresIntegration`
- `TestSEC006UserPrivilegesPostgresIntegration`
- `TestSEC006AdminStartupBarrierIntegration`
- `TestSEC006BridgeStartupPostgresIntegration`
- `TestSEC006PublicBridgePostgresHTTPSEndToEnd`

Escenarios comprobados:

- Cambios y reasignaciones de correo.
- Identidades pertenecientes a tenants distintos.
- Preservación de la identidad institucional original.
- Vinculación histórica válida y conflictos.
- Rechazo de aprobaciones inválidas y vencidas.
- Concurrencia en la vinculación.
- Reversión cuando falla el registro de auditoría.
- Restricción de privilegios sobre cuentas e identidades.
- Barreras de arranque y acceso al puente administrativo.
- Operaciones HTTP y HTTPS sobre PostgreSQL.

Comprobaciones SQL versionadas:

- `PG16_verify_sec006_identity_audit.sql`
- `PG16_verify_sec006_identity_guard.sql`
- `PG16_verify_sec006_link_approvals.sql`

La evidencia de ejecución no incorpora correos reales,
OID reales, tokens de autenticación ni secretos.

## Alcance del cierre

Los resultados corresponden al entorno local aislado
con PostgreSQL y pruebas de integración.

No equivalen a una prueba contra el tenant Entra
institucional de producción ni sustituyen un pentest.

La condición de carrera de revocación administrativa
identificada en el trabajo REP-002 debe verificarse
separadamente antes de declarar mitigado ese riesgo.

El corte operacional de Google Calendar corresponde
a OPS-001 y no forma parte de SEC-006.
