const reservationModeLabels = Object.freeze({
  RESERVABLE: 'Reserva con horario',
  OPEN_USE: 'Uso libre',
  ADMIN_ONLY: 'Gestionada por administración',
  INFORMATIVE: 'Solo informativa'
})

export function getResourceModeLabel(resource) {
  const mode = String(
    resource?.reservationMode ??
    resource?.reservation_mode ??
    ''
  ).trim().toUpperCase()

  return reservationModeLabels[mode] ||
    'Modalidad no especificada'
}

export function getResourceCapacity(resource) {
  const capacity = Number(resource?.capacity)

  if (
    resource?.capacity == null ||
    resource.capacity === '' ||
    !Number.isInteger(capacity) ||
    capacity <= 0
  ) {
    return null
  }

  return capacity
}

// UX-001: categorías visibles de disponibilidad.
// MAINTENANCE se recibe en activityType para bloqueos.
export function getAvailabilityCategory(item) {
  const isBlock =
    item?.type === 'blocked' ||
    item?.isAvailabilityBlock === true

  if (isBlock) {
    return String(item?.activityType || '').toUpperCase() === 'MAINTENANCE'
      ? 'maintenance'
      : 'blocked'
  }

  if (
    item?.isScheduledActivity === true ||
    item?.isWorkshop === true ||
    String(item?.activityType || '').toUpperCase() === 'WORKSHOP'
  ) {
    return 'institutional'
  }

  return 'reserved'
}

export const availabilityLegend = Object.freeze([
  { key: 'available', label: 'Disponible' },
  { key: 'reserved', label: 'Reservado' },
  { key: 'blocked', label: 'Bloqueo' },
  { key: 'maintenance', label: 'Mantención' },
  { key: 'institutional', label: 'Actividad institucional' }
])
