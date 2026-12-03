# P02 - Seguridad residual Caddy DEMO

## Identificacion

- Fecha: 2026-12-03
- Ambiente: DEMO R10-TS
- Rama: feature/mvp4-security
- Base documental: 6c65d03
- Estado: REVIEW_COMPLETED_WITH_OPEN_RESIDUAL_RISK
- Caddy: v2.11.9
- Sistema base: Alpine 3.24.4
- Trivy: 0.77.0

Imagen evaluada:

a62c5c5158c951e43a7fe12994b1d95dbf13dfbd36db43e43db8575d0bfe4096

## P02-A - Exposicion

- Caddy publicado exclusivamente en loopback.
- API, Executor y PostgreSQL sin puertos publicados directamente.
- Exposicion publica DEMO mediante Tailscale Funnel HTTPS.
- Health HTTP 200.
- Otro Funnel existente queda fuera del alcance evaluado.

## P02-B - Escaneo de imagen

Escaneo de imagen exportada mediante Trivy.
Base de vulnerabilidades congelada y verificada por SHA256.
No se actualizaron las bases durante la ejecucion.

| CVE | Severidad | Dependencia | Version |
|---|---|---|---|
| CVE-2026-116587 | HIGH | go-jose/v3 | v3.0.5 |
| CVE-2026-116585 | MEDIUM | go-jose/v3 | v3.0.5 |
| CVE-2026-116586 | MEDIUM | go-jose/v3 | v3.0.5 |

Total: 3 detecciones.
Criticas: 0.
Altas: 1.
Medias: 2.

La base congelada no informa versiones corregidas
para las tres detecciones.

## P02-C - Conciliacion historica

- SEC-RC: 3 detecciones.
- DEMO: 3 detecciones.
- Adicionales: 0.
- Eliminadas: 0.
- Resultado: FINDINGS-MATCH.

La equivalencia se limita a la base congelada
y a los campos comparados.

## P02-D - Endurecimiento

| Control | Resultado |
|---|---|
| Usuario | UID 1000 |
| Privileged | False |
| ReadonlyRootfs | True |
| CapAdd | Vacio |
| NoNewPrivileges | Habilitado |
| Limite explicito de memoria | No configurado |
| Cuota explicita de CPU | No configurada |

No se acredita la ausencia de limites heredados
de otros niveles del sistema.

## Configuracion examinada

Archivo: /etc/caddy/Caddyfile

SHA256 del JSON adaptado:

5ba4f83ce0a6cf35eabed02c64fa9e79a10318fe20011342a0cfe017e4167f5b

- Admin deshabilitado.
- Aplicacion HTTP.
- Escucha interna :8080.
- HTTPS automatico deshabilitado.
- PKI no configurada explicitamente.
- TLS no configurado explicitamente.

Handlers declarados:

- encode
- file_server
- headers
- reverse_proxy
- rewrite
- subroute
- vars

Dependencias compiladas identificadas:

- go-jose/v3 v3.0.5.
- go-jose/v4 v4.1.6.

La configuracion examinada no acredita
la inalcanzabilidad de las funciones vulnerables.

No se realizo una comprobacion independiente
de la configuracion cargada en memoria.

## P02-E - Riesgo residual

Las tres detecciones permanecen abiertas.

Los controles de endurecimiento observados son favorables,
pero no eliminan las vulnerabilidades detectadas.

La ausencia de limites explicitos de CPU y memoria
requiere evaluacion complementaria ante riesgos de DoS.

Recomendaciones:

- Limitar la exposicion publica cuando no sea necesaria.
- Evaluar cuotas de recursos mediante pruebas controladas.
- Repetir el escaneo con una base actualizada.
- Revisar la alcanzabilidad de funciones vulnerables.
- Evaluar actualizaciones de dependencias y componentes.
- Obtener aprobacion formal antes de produccion.

No se reconstruyeron imagenes.
No se reiniciaron servicios.
No se modificaron configuraciones.

## Continuidad operacional

- Health API satisfactorio.
- Servicio Caddy activo.
- Imagen efectiva conservada.

## Decision y alcance

Revision tecnica completada con riesgo residual abierto.

No constituye certificacion de seguridad.
No demuestra ausencia de explotabilidad.
No implica aceptacion formal del riesgo.
No autoriza una puesta en produccion.
No cierra GATE-05.


## Huellas de evidencias originales

```text
bb4a03ac43086a7dbbe5170cf5dc4e915e20c218dcd2ba06b0a8bf3fa3eb50e6  image-id.txt
049e8dd51bb25af39ec80171b04874b098e537d701ae39529c59c57d94be52ff  source-commit.txt
a0c37fd8a4146e555d5e0928b66abbc464d5452ef715672157bd35907ff0b47c  execution-date.txt
64b2398a1191f37ec4021ba799444e1b7a31e0451f6ec7a2f4adb130b5934b00  trivy-version.txt
6411050cf75b8bd648317c4b7d80a93a89d495d237461112206f21b19c231163  trivy-db-metadata.json
2ef24393cd6f0fae1bcd82cf25ae3a82484b295a419733f1d0b1790727f510ec  trivy-db.sha256
2574eaa45a0b7466e60698739f7bf27f5decd27687832410ca57b2f99c02a5f6  archive.sha256
4dcacebdba8118a522a3aaf454ef275cf5a3ef7e3a8c0e02c5ed1801f35bbb70  caddy-demo.json
15d06b3a32fb31888dc201fff7ae8af7d8c58c5394c6adbab3a72d9308d354ce  security-summary.json
```
