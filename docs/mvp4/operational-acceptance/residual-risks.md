# Registro de riesgos residuales MVP4

Fecha de evaluacion: 2026-12-03.
Estado: abierto, pendiente de aceptacion.

## RISK-CADDY-001

CVE-2026-116587.
Severidad Trivy: HIGH.
Dependencia: github.com/go-jose/go-jose/v3 v3.0.5.

Impacto: denegacion de servicio asociada al
procesamiento de parametros RSA en JWK no confiables.

## RISK-CADDY-002

CVE-2026-116585.
Severidad Trivy: MEDIUM.

Impacto: denegacion de servicio asociada al
descifrado de determinados mensajes JWE manipulados.

## RISK-CADDY-003

CVE-2026-116586.
Severidad Trivy: MEDIUM.

Impacto: denegacion de servicio asociada al
procesamiento de JSON profundamente anidado.

## Evaluacion comun

Los tres hallazgos permanecen reportados por Trivy.

El informe identifica correcciones en go-jose/v4,
pero no reporta una version corregida de go-jose/v3.

Configuracion adaptada de Caddy:

- Aplicacion HTTP.
- Administracion deshabilitada.
- HTTPS automatico deshabilitado.
- Sin aplicacion PKI configurada explicitamente.
- Sin aplicacion TLS configurada explicitamente.
- Reverse proxy hacia poliredi-api:3000.
- Servicio de archivos estaticos.

Controles compensatorios:

- Ejecucion sin privilegios.
- Capabilities eliminadas.
- NoNewPrivileges.
- Sistema de archivos de solo lectura.
- Red independiente del candidato.
- Publicacion del puerto frontend en loopback.

La configuracion examinada no identifica una
superficie JOSE explicita.

La alcanzabilidad completa del codigo vulnerable
no ha sido demostrada ni descartada.

No corresponde declarar estos CVE falsos positivos.

## Tratamiento propuesto

- Mantener abiertos los tres hallazgos.
- Revisar actualizaciones de Caddy y smallstep.
- Evaluar una migracion upstream soportada de go-jose/v3.
- Repetir la evaluacion antes de una publicacion externa.
- Supervisar disponibilidad y consumo de recursos.

Responsable de aceptacion: pendiente de designacion.

Decision formal: PENDIENTE.

Autorizacion de despliegue: NO OTORGADA.
