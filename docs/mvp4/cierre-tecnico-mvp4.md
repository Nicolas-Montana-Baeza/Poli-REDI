# Poli-REDI — Cierre técnico MVP4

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
Validación remota GitHub Actions: PENDIENTE.

## 6. Infraestructura

El prototipo utiliza PostgreSQL 16 como
fuente de verdad vigente.

La documentación debe conservar el carácter
histórico de la anterior arquitectura Azure SQL.

Pendiente de acreditar para cierre completo:

- Guías de instalación y actualización vigentes.
- Coherencia de migraciones PostgreSQL.
- Procedimiento reproducible de despliegue.
- Respaldo, recuperación y rollback.
- Validación de la demo objetivo.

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

## 8. Condiciones restantes para cierre

Antes de declarar el MVP4 completamente
cerrado se requiere:

1. Verificar GitHub Actions en remoto.
2. Reconciliar la documentación de entrega,
   instalación, arquitectura y roadmap.
3. Clasificar las brechas de infraestructura
   según su impacto en la entrega del prototipo.
4. Emitir una conclusión final diferenciando
   cierre técnico y operación institucional.

## 9. Estado

PRECIERRE TÉCNICO MVP4.

Funcionalidades prioritarias verificadas.
Regresiones generales aprobadas.
CI implementada localmente.

Pendiente consolidación final de entrega.

No se autoriza por este documento
el despliegue en producción.
