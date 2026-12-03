# HOTFIX-001 - ADMIN-006 / M05

Fecha: 2026-12-03.

Entorno: MVP4 SEC-RC local.

## Estado

- Correccion funcional implementada.
- 12 pruebas de utilidades aprobadas segun informe del hotfix.
- 15 pruebas Vue verificadas.
- Aceptacion visual del operador: 7/7.
- Artefactos R10 reconciliados: 49/49.
- Integracion PostgreSQL 16 aislada: 10 controles aprobados.

## Causa raiz

El editor de politicas restringia la configuracion
a los recursos ya incluidos en la politica vigente.

## Correccion

Mostrar recursos activos RESERVABLE y permitir su
incorporacion explicita a una nueva version.

No habilitar confirmacion grupal automaticamente.
Conservar las instalaciones previamente incluidas.
Retirar la regla grupal al desmarcar un recurso nuevo.

## Arquitectura

M05: Politicas de reserva.

La modificacion funcional pertenece a la capa Vue.
Se reutilizan el servicio, repositorio y contrato REST
existentes, sin alterar el contrato ni el esquema SQL.

No se modificaron los binarios backend.

## Integracion verificada

La prueba real de servicio y PostgreSQL acredita:

- Incorporacion de dos recursos nuevos.
- Publicacion versionada.
- Idempotencia.
- Rechazo de version obsoleta.
- Validacion de capacidad.
- Configuracion grupal explicita.
- Creacion de reservas nuevas.
- Preservacion de reservas y politicas historicas.

El fixture es exclusivamente sintetico.
No se publica una politica en la base operacional.

Esta prueba no constituye una prueba HTTP autenticada
de extremo a extremo ni replica el TLS operacional.

## Artefactos

R10 reemplaza R8 como candidato local vigente.

El manifiesto de este directorio sustituye al manifiesto
operacional anterior para identificar la version vigente.

El manifiesto anterior permanece intacto como evidencia
historica de la aceptacion D6B.3.

Las cuatro imagenes restantes y sus respaldos OCI
conservan su identidad anterior.

Los assets anteriores del frontend fueron conservados
intencionalmente en R10 por compatibilidad.

## Seguridad y licencias

El escaneo diferencial utiliza la misma base Trivy
congelada de la aceptacion anterior.

No se detectaron diferencias en los tres hallazgos
residuales de Caddy.

Estos hallazgos siguen abiertos.
Su riesgo no ha sido aceptado.

El lockfile frontend permanece intacto.
El SBOM de dependencias npm anterior conserva su alcance.
El SBOM OCI de Caddy se actualiza para R10.

La revision integral de licencias sigue pendiente.

## Aceptacion y autorizaciones

Entra y OBO: aprobacion manual informada por el operador
para el candidato local antes de este hotfix.

Aceptacion visual HOTFIX-001: aprobada por operador.

Objetivo operacional: entorno de demostracion.

Publicacion de politica real: NO AUTORIZADA.
Cambio de trafico: NO AUTORIZADO.
Despliegue institucional: fuera del alcance actual.

## Trazabilidad

ADMIN-006 y modulo M05 quedan vinculados a HOTFIX-001.

La documentacion de arquitectura AS-IS de otras ramas
debera incorporar esta referencia sin alterar la
identidad de sus respectivas lineas base.
