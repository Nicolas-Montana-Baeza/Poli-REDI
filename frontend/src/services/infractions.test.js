import { beforeEach, describe, expect, it, vi } from 'vitest'

const apiMock = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn()
}))

vi.mock('./api', () => ({
  default: apiMock
}))

import {
  createUserInfraction,
  listUserInfractions
} from './infractions'

describe('REP-002: servicio de infracciones', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('consulta el historial del usuario indicado', async () => {
    const data = [{ id: 15, reason: 'Incumplimiento' }]
    apiMock.get.mockResolvedValue({ data })

    await expect(
      listUserInfractions(' 202 ')
    ).resolves.toEqual(data)

    expect(apiMock.get).toHaveBeenCalledWith(
      '/admin/users/202/infractions'
    )
  })

  it('rechaza respuestas de historial inválidas', async () => {
    apiMock.get.mockResolvedValue({ data: {} })

    await expect(
      listUserInfractions(202)
    ).rejects.toThrow('Respuesta de infracciones inválida')
  })

  it.each(['0', '-1', 'abc', '1.5', '9007199254740992'])(
    'rechaza identificador inválido: %s',
    async (value) => {
      await expect(
        listUserInfractions(value)
      ).rejects.toThrow('Identificador inválido')

      expect(apiMock.get).not.toHaveBeenCalled()
    }
  )

  it('registra únicamente los datos admitidos', async () => {
    const response = { id: 25 }
    apiMock.post.mockResolvedValue({ data: response })

    const result = await createUserInfraction('202', {
      reason: ' Incumplimiento documentado ',
      reservation_id: '300',
      actor_user_id: 999,
      is_admin: true
    })

    expect(result).toEqual(response)

    expect(apiMock.post).toHaveBeenCalledExactlyOnceWith(
      '/admin/users/202/infractions',
      {
        reason: 'Incumplimiento documentado',
        reservation_id: 300
      }
    )
  })

  it('permite registrar sin reserva asociada', async () => {
    apiMock.post.mockResolvedValue({ data: { id: 26 } })

    await createUserInfraction(202, {
      reason: 'Incumplimiento documentado'
    })

    expect(apiMock.post).toHaveBeenCalledWith(
      '/admin/users/202/infractions',
      { reason: 'Incumplimiento documentado' }
    )
  })

  it.each([
    'corto',
    ' ',
    'Motivo con \u0000 nulo',
    'X'.repeat(2001)
  ])('rechaza motivos inválidos', async (reason) => {
    await expect(
      createUserInfraction(202, { reason })
    ).rejects.toThrow()

    expect(apiMock.post).not.toHaveBeenCalled()
  })

  it('rechaza reserva inválida sin solicitar el POST', async () => {
    await expect(
      createUserInfraction(202, {
        reason: 'Incumplimiento documentado',
        reservation_id: '-7'
      })
    ).rejects.toThrow('Identificador inválido')

    expect(apiMock.post).not.toHaveBeenCalled()
  })
})
