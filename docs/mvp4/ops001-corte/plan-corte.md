# OPS-001 — Corte operacional Google Calendar → Poli-REDI

Estado: PREPARACIÓN. No autoriza la puesta en producción.

## Responsables y autorización

- Responsable institucional: PENDIENTE
- Responsable técnico: PENDIENTE
- Fecha/hora del congelamiento, con zona horaria: PENDIENTE
- Autoridad que aprueba el corte: PENDIENTE
- Evidencia de aprobación: PENDIENTE

## Inventario

Completar `calendarios.csv` con todos los calendarios
institucionales vigentes y su recurso equivalente.

Cada calendario debe tener un recurso Poli-REDI identificado.
Verificar el mapeo con la administración institucional.

No incluir tokens, credenciales ni información personal
innecesaria en los archivos.

## Reservas futuras

Completar `reservas.csv` con las reservas futuras exportadas
del sistema legado y las existentes en Poli-REDI.

Usar fechas ISO 8601 con offset horario explícito.
Ejemplo: 2026-11-27T09:00:00-03:00.

Valores:
- source: LEGACY o POLIREDI.
- active: yes o no.
- paired_id: ID de reserva Poli-REDI asociada a una
  reserva LEGACY migrada. Vacío para POLIREDI.
- resource_id: obligatorio para POLIREDI; para LEGACY
  se obtiene desde el inventario de calendarios.

No inventar reservas para completar el inventario.

## Secuencia del corte

1. Exportar calendarios y todas las reservas futuras.
2. Validar los mapeos de recursos con administración.
3. Identificar reservas prioritarias, talleres y bloqueos.
4. Registrar o migrar las reservas futuras aplicables.
5. Conciliar identificadores, recursos y horarios.
6. Ejecutar `python3 validar.py` desde este directorio.
7. Obtener aprobación institucional del congelamiento.
8. Comunicar la fecha y el canal único de reservas.
9. Restringir Google Calendar a consulta histórica
   o respaldo conforme a la autorización.
10. Comprobar nuevamente las reservas tras el corte.

## Comunicación

- Destinatarios institucionales: PENDIENTE
- Texto de comunicación aprobado: PENDIENTE
- Fecha de envío: PENDIENTE
- Evidencia de recepción/publicación: PENDIENTE

## Conciliación y decisión de salida

- Inventario completo verificado: NO
- Reservas futuras conciliadas: NO
- Ausencia de dobles reservas confirmada: NO
- Google Calendar restringido según lo acordado: NO
- Comunicación institucional completada: NO
- Aprobación final de puesta en marcha: NO

**GO / NO-GO: NO-GO hasta completar las evidencias.**

Si el corte no cumple los controles, suspender nuevas
reservas y coordinar la recuperación con administración.
No habilitar simultáneamente dos fuentes independientes
de nuevas reservas sin una conciliación previa.

## Criterios del backlog

OPS-001 permanece en 0/7 hasta reunir evidencias reales
de los siete criterios de aceptación.

El validador detecta problemas de consistencia de los CSV.
No verifica por sí mismo que una exportación sea completa,
que Google Calendar esté en modo de consulta o que se
haya obtenido autorización institucional.
