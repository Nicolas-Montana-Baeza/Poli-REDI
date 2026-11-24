import api from './api'

function positiveID(value) {
  const text = String(value ?? '').trim()

  if (!/^[1-9]\d*$/.test(text)) {
    throw new Error('Identificador inválido')
  }

  const id = Number(text)

  if (!Number.isSafeInteger(id)) {
    throw new Error('Identificador inválido')
  }

  return id
}

export async function listUserInfractions(userID) {
  const id = positiveID(userID)

  const response = await api.get(
    `/admin/users/${id}/infractions`
  )

  if (!Array.isArray(response.data)) {
    throw new Error('Respuesta de infracciones inválida')
  }

  return response.data
}

export async function createUserInfraction(
  userID,
  payload
) {
  const id = positiveID(userID)
  const reason = String(payload?.reason ?? '').trim()
  const length = Array.from(reason).length

  if (
    length < 10 ||
    length > 2000 ||
    reason.includes('\u0000')
  ) {
    throw new Error(
      'El motivo debe contener entre 10 y 2000 caracteres'
    )
  }

  const body = { reason }

  if (
    payload?.reservation_id !== undefined &&
    payload?.reservation_id !== null &&
    payload?.reservation_id !== ''
  ) {
    body.reservation_id = positiveID(
      payload.reservation_id
    )
  }

  const response = await api.post(
    `/admin/users/${id}/infractions`,
    body
  )

  return response.data
}
