# MVP4 — Remediación de seguridad R3

## Estado

Construcción y escaneo comparativo de imágenes Go aprobados.
Regresión funcional y despliegue pendientes.

## Actualizaciones verificadas

- Go 1.26.11.
- pgx 5.13.0.
- klauspost/compress 1.18.7 en API.
- golang.org/x/text 0.41.0.
- Alpine Linux 3.22.8 en las imágenes analizadas.

Las dependencias se comprobaron mediante metadatos
de los ejecutables compilados.

## Resultados Trivy

| Componente | Antes | Después |
|---|---:|---:|
| API | 99 | 1 |
| AdminExecutor | 96 | 0 |
| Housekeeping | 96 | 0 |
| Total | 291 | 1 |

Reducción de hallazgos: 99,66%.

- Críticos: 6 a 0.
- Altos: 106 a 0.
- Medios: 109 a 1.
- Bajos: 66 a 0.
- Desconocidos: 4 a 0.

No se identificaron nuevos pares CVE/dependencia.
La comparación utilizó la misma base Trivy.

## INFRA-INC-002

Se detectaron inconsistencias del almacenamiento OCI
posteriores a INFRA-INC-001, incluyendo errores de
OverlayFS y de integridad de archivos de caché.

Las imágenes R3 fueron construidas en un almacén
independiente, sin reutilizar las capas afectadas.

El almacén anterior permanece pendiente de reparación.
Los servicios operativos no fueron sustituidos.

## Compatibilidad de identidades

Las imágenes anteriores utilizan UID 100 y GID 101.
Las imágenes R3 utilizan UID 101 y GID 102.

Se verificó con un secreto sintético que el propietario
anterior impide la lectura por AdminExecutor R3.

La configuración candidata debe utilizar:

    uid=101,gid=102,mode=0400

No modificar los permisos del secreto operativo hasta
realizar una transición controlada de imágenes.

Para futuras construcciones se recomienda fijar
explícitamente UID/GID y verificar que no existan
colisiones con usuarios de la imagen base.

## Limitaciones

- Las imágenes R3 no han sido desplegadas.
- El secreto sintético no sustituye una prueba TLS real.
- Pendiente regresión funcional y OBO.
- Pendiente remediación Caddy y PostgreSQL.
- Pendiente escaneo actualizado antes del cierre.
- Los resultados no constituyen certificación de seguridad.

## Identificadores OCI

```text
api: 155fc93681770eae93cbde0fa1052fd633d7c911274f477870ea5d3f56d90a65
executor: 1751529be7286955c061ef6461e4fa42c2854012a4d6ba6283bcafcd93cd81fb
housekeeping: 0d553ec4ad89194e84810ab3afdd5f3de663e761e89173b2d6d6a2db4c774bf5
```
