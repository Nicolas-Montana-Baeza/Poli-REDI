# Poli-REDI — Acta final de cierre técnico MVP4

<!-- MVP4-CIERRE-FINAL-20261129 -->

**Fecha:** 2026-11-29

**Commit funcional congelado:** `b0dd022f138bf2c968306f71d0ea6b6d6377b468`

**Decisión:** CIERRE TÉCNICO LOCAL RATIFICADO.

**Despliegue institucional:** NO AUTORIZADO.

## 1. Alcance

Se consolida la implementación técnica del prototipo
Poli-REDI MVP4, respetando los incrementos anteriores.

El cierre acredita implementación, pruebas locales
y documentación. No acredita operación productiva
ni recepción institucional.

## 2. Componentes consolidados

| Componente | Estado |
| --- | --- |
| REP-001 | Cierre funcional local de reportes |
| REP-002 | Infracciones, auditoría y concurrencia verificadas localmente |
| SEC-005 | Sanitización HTTP documentada según alcance validado |
| SEC-006 | Identidad Entra y vinculación histórica: cierre funcional local |
| RES-012 | Frecuencia y concurrencia verificadas |
| RF-022 | Decisión normativa opción A ratificada |
| QA-001 | Regresión backend local aprobada |
| QA-002 | Regresión frontend local aprobada |
| BACK-021 / BACK-022 | Responsive y accesibilidad funcional del prototipo |
| DISPLAY-001 | Calendario interactivo y modo TV integrados |

DISPLAY-001 cuenta con aceptación visual informal
en distintas resoluciones, no con certificación WCAG.

## 3. Regresión integral F2

**Fecha:** 2026-11-29.

**Commit validado:** `b0dd022f138bf2c968306f71d0ea6b6d6377b468`.

| Verificación | Resultado |
| --- | --- |
| Go test | PASS |
| Go vet | PASS |
| Go build | PASS |
| npm ci | PASS |
| Frontend unitario | 44/44 PASS |
| Componentes Vue | 151/151 PASS |
| Vite build | PASS |
| MVP3 + SEC-006 PostgreSQL 16 efímero | PASS |
| REP-002 revocación concurrente | PASS |
| RES-012 frecuencia | PASS |
| RES-012 concurrencia | PASS |
| DISPLAY-001 HTTP y privacidad | PASS |
| Integridad de worktrees | PASS |

Total frontend: **195 pruebas aprobadas**.

Las verificaciones PostgreSQL fueron ejecutadas
sobre contenedores y volúmenes efímeros.

No se aplicaron migraciones sobre bases
persistentes durante la regresión.

## 4. Evidencia reproducible

Directorio local externo al repositorio:

`~/projects/poliredi-mvp4-evidencia-final.vr6IUd`

Contiene doce logs de ejecución, un resumen
y el manifiesto `SHA256SUMS.txt`.

SHA-256 del manifiesto:

`893556fb3c931508395e816fdf2531033c66287ce99d0cf3ceabb08af10df725`

Los hashes de los registros fueron comprobados
antes de generar esta acta.

Los verificadores se conservan en
`infra/local/quadlet/`.

Los registros locales deben adjuntarse o archivarse
por separado si se requiere una entrega portable.

## 5. Riesgos y limitaciones

- SEC-006: no autoriza migraciones persistentes,
  migrador `apply` ni operación institucional Entra.
- REP-002: habilitación operativa y OBO real pendientes.
- DISPLAY-001: no autoriza activar exposición pública.
- Caducidad de PENDING: pendiente de política operativa
  independiente del endpoint público de solo lectura.
- Catálogo de instalaciones sin ocupación:
  pendiente de revisión del contrato público.
- npm ci informó cinco vulnerabilidades moderadas.
- No se acredita certificación WCAG ni pentest integral.
- No se acredita una instalación completa de MVP4,
  restauración ni rollback productivo.
- CI remota: no ejecutada en F2 ni certificada.

## 6. Dependencias institucionales

- EV-010: ratificación institucional pendiente.
- OPS-001: corte desde Google Calendar pendiente.
- Validación con tenant Entra institucional real.
- Validación del entorno integrado de destino.
- Pruebas E2E operativas y recuperación productiva.
- Autorización formal del despliegue y activación.

Estas dependencias no se declaran completadas
por el cierre técnico local.

## 7. Decisión final

**SE RATIFICA EL CIERRE TÉCNICO LOCAL DEL MVP4,
CON SALVEDADES OPERATIVAS EXPLÍCITAS.**

La implementación validada queda congelada
en el commit `b0dd022`.

Este cierre no autoriza producción institucional,
migraciones persistentes ni activación pública
de funcionalidades.

Los borradores experimentales y archivos locales
no integrados permanecen fuera de la entrega.

## 8. Referencias

- `docs/mvp4/cierre-tecnico-mvp4.md`
- `docs/mvp4/sec006-identidad-entra-cierre.md`
- `docs/mvp4/rep002-infracciones-cierre.md`
- `docs/mvp4/res008-rf022-decision.md`
- `docs/mvp4/qa001-regresion-backend.md`
- `docs/mvp4/qa002-regresion-frontend.md`
- `docs/mvp4/display001-review.md`
- `docs/09-mvps-roadmap.md`
- `docs/07-backlog.md`
