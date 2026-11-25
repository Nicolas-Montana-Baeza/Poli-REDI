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
