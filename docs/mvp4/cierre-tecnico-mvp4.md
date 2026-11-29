# Poli-REDI — Cierre técnico MVP4

<!-- MVP4-CIERRE-FINAL-20261129 -->

> **Estado vigente — 2026-11-29:**
> cierre técnico local MVP4 ratificado sobre `b0dd022`.
> El corte del 27-11 conservado abajo es histórico.
> Consultar `docs/mvp4/acta-cierre-final-2026-11-29.md`
> para la decisión y sus salvedades.

## 1. Alcance

El MVP4 consolida la entrega técnica del prototipo:
funcionalidades administrativas complementarias,
seguridad, pruebas, experiencia de usuario,
documentación e infraestructura.

El cierre técnico del prototipo no equivale
a autorización de operación institucional.

## 2. Funcionalidades verificadas

### REP-001 — Reportes

Estado: CERRADO LOCALMENTE.

Cinco criterios de aceptación satisfechos:

- Uso de recursos.
- Horas punta.
- Historial de infracciones por usuario.
- Estados de carga y error.
- Acceso restringido a administradores.

No incluye exportaciones ni analítica institucional
agregada fuera del alcance aprobado.

### REP-002 — Infracciones

Estado: CIERRE TÉCNICO LOCAL.

Evidencias:

- Integración HTTPS y PostgreSQL 16.
- Registro de infracciones.
- Auditoría y notificaciones.
- Rechazo de accesos no autorizados.
- Protección frente a revocación concurrente.
- Regresiones frontend aprobadas.

Referencia:
docs/mvp4/rep002-infracciones-cierre.md

### RES-012 — Frecuencia semanal

Estado: CRITERIOS DEL BACKLOG VERIFICADOS.

Diecisiete criterios acreditados.
Las pruebas incluyen reglas temporales,
cancelación, concurrencia y PostgreSQL 16.

Referencia:
docs/mvp4/res012-frecuencia-evidencia.md

## 3. Experiencia de usuario

### BACK-021 — Responsive

Estado: VALIDADO PARA EL PROTOTIPO.

Siete criterios satisfechos.

Resoluciones verificadas:
320, 360, 611, 768 y 1440 píxeles.

### BACK-022 — Accesibilidad

Estado: VALIDADO PARA EL PROTOTIPO.

Siete criterios satisfechos.

Se comprobó funcionalmente la navegación
mediante teclado, Escape, gestión del foco
y etiquetas accesibles.

No constituye certificación WCAG.

## 4. Seguridad

### SEC-006

Estado: FASE EXPERIMENTAL CERRADA.

Commit de referencia: 9ec0a3a.

Se documentaron y validaron experimentalmente
identidad estable, privilegios, ACL del historial,
concurrencia y escenarios de recuperación.

El comando apply permanece deshabilitado.

No se declara habilitado el migrador para
bases persistentes ni para producción.

### SEC-005

Se dispone de implementación y evidencias
de sanitización HTTP.

La cobertura transversal completa de endpoints
debe quedar explícitamente acreditada antes
de declarar un cierre de seguridad productiva.

## 5. Calidad y pruebas

### Backend

- go test ./...: PASS.
- go vet ./...: PASS.
- Integraciones PostgreSQL 16: evidencias
  independientes en laboratorios efímeros.

### Frontend

- Pruebas unitarias: 44/44 PASS.
- Componentes Vue: 115/115 PASS.
- Archivos de pruebas de componentes: 19.
- Build de producción: PASS.
- Vite: advertencia por __dirname corregida.

### Integración continua

Commit: 65be4c3.

Workflow:
.github/workflows/mvp4-ci.yml

El workflow ejecuta pruebas Go, análisis
estático, pruebas frontend y compilación.

Validación local: PASS.
Validación remota GitHub Actions: BLOQUEADA EXTERNAMENTE.

Ejecución `45925722135`, commit `4bfcfb4`.
Frontend y backend no iniciaron sus jobs. GitHub informó:
`The job was not started because your account is locked
due to a billing issue.`

No se interpreta este resultado como fallo de pruebas.
Tampoco se declara CI remoto aprobado.

## 6. Infraestructura

El prototipo utiliza PostgreSQL 16 como
fuente de verdad vigente.

La documentación debe conservar el carácter
histórico de la anterior arquitectura Azure SQL.

Documentación reconciliada a 2026-11-27:

- README, instalación, arquitectura y guía de redespliegue.
- Catálogo `PG16_0001` a `PG16_0029` identificado.
- Alcance real del instalador Quadlet diferenciado de MVP4.
- Stack Podman Compose y volumen persistente documentados.

Continúan sin acreditarse:

- Bootstrap y actualización integral de MVP4 en destino.
- Restauración y rollback productivos probados.
- Validación final de la demo objetivo.
- Autorización de despliegue institucional.

No ejecutar migraciones sobre bases persistentes
como parte del cierre documental.

## 7. Dependencias institucionales

EV-010:
Ratificación institucional pendiente.

OPS-001:
Corte desde Google Calendar condicionado
a aprobación y planificación formal.

Estos pendientes no invalidan por sí mismos
el cierre técnico local del prototipo.

## 8. Condiciones pendientes para validación integrada y productiva

Para acreditar la validación integrada final
y la habilitación institucional se requiere:

1. Resolver el bloqueo externo de GitHub Actions
   y ejecutar los jobs remotos.
2. Verificar las guías reconciliadas mediante revisión
   técnica antes de aprobar un despliegue.
3. Acreditar el procedimiento de instalación y
   recuperación aplicable al entorno objetivo.
4. Emitir la conclusión final diferenciando
   prototipo local y operación institucional.

## 9. Estado y decisión de cierre

**CIERRE TÉCNICO LOCAL MVP4 CON SALVEDADES.**

Fecha: 2026-11-27.

Se concluye la consolidación técnica y documental
del prototipo MVP4 sobre la evidencia local disponible.

Resultados:

- Funcionalidades prioritarias validadas localmente.
- Regresiones backend y frontend aprobadas.
- Integraciones PostgreSQL efímeras documentadas.
- CI implementada y publicada.
- Documentación principal reconciliada.
- SEC-006 congelado en su cierre experimental.

**Salvedades explícitas:**

- GitHub Actions no pudo iniciar sus jobs por
  bloqueo externo de facturación.
- La demo integrada final no está acreditada.
- No se acredita restauración productiva integral.
- La instalación y actualización completa de
  una base MVP4 persistente no están autorizadas.
- EV-010 y OPS-001 requieren decisión institucional.

Este cierre no certifica producción, no autoriza
migraciones persistentes ni habilita SEC-006 apply.

La fase de implementación y consolidación local
del prototipo MVP4 se considera concluida
con las limitaciones anteriores registradas.

## 10. Ratificación final — 2026-11-29

La regresión F2 sobre `b0dd022` aprobó Go,
195 pruebas frontend, compilación Vite
e integraciones PostgreSQL 16 efímeras.

SEC-006 tiene cierre funcional local ratificado.
RF-022 tiene decisión normativa ratificada.
DISPLAY-001 fue recuperado, integrado y
aprobado visualmente de manera informal.

**Estado: cierre técnico local MVP4 aprobado
con salvedades operativas.**

No equivale a autorización de despliegue.

Acta: `acta-cierre-final-2026-11-29.md`.
