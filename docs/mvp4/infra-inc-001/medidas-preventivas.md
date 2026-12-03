# Medidas preventivas

## Controles propuestos

| Control | Estado |
|---|---|
| Presupuesto de almacenamiento por construcción | Pendiente |
| Monitoreo de capacidad física Windows | Pendiente |
| Alertas de capacidad | Pendiente |
| Limpieza selectiva periódica de OCI | Pendiente |
| Respaldo Git independiente | Implementado manualmente |
| Respaldo PostgreSQL independiente | Implementado manualmente |
| Automatización de respaldos | Pendiente |
| Copia en otro medio físico | Pendiente |
| Publicación incremental de commits | Pendiente |
| Política de retención de evidencias | Pendiente |
| Revisión de protección NTFS de respaldos | Pendiente |

## Umbrales operacionales propuestos

- 40 GiB disponibles: objetivo de trabajo.
- 30 GiB disponibles: advertencia preventiva.
- 20 GiB disponibles: restringir construcciones intensivas.
- 12 GiB disponibles: detener construcciones y nuevas
  operaciones intensivas de almacenamiento.

Estos umbrales son recomendaciones iniciales y requieren
validación respecto del consumo real de cada proceso.

## Riesgo residual

Los respaldos permanecen en el mismo dispositivo físico.
No existe protección completa ante una avería del SSD.

La retirada del respaldo VHDX exige una decisión explícita.
