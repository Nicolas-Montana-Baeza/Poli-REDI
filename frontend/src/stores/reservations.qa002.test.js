import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useReservationsStore } from './reservations'
import { reservationsService } from '../services/reservations.service'

vi.mock('../services/reservations.service', () => ({
  reservationsService: {
    getAvailability: vi.fn()
  }
}))

describe('QA-002: disponibilidad y solicitudes concurrentes', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    setActivePinia(createPinia())
  })

  it('publica la disponibilidad recibida', async () => {
    const store = useReservationsStore()
    const items = [{ id: 1, status: 'CONFIRMED' }]
    reservationsService.getAvailability.mockResolvedValueOnce(items)

    const ok = await store.fetchAvailabilityReservations({
      from: '2099-11-25',
      to: '2099-11-26'
    })

    expect(ok).toBe(true)
    expect(store.availabilityReservations).toEqual(items)
    expect(store.availabilityRangeKey).toBe('2099-11-25')
    expect(store.availabilityLoading).toBe(false)
    expect(store.availabilityLoadingError).toBeNull()
  })

  it('descarta una respuesta anterior a la solicitud vigente', async () => {
    const store = useReservationsStore()
    const requests = []

    reservationsService.getAvailability.mockImplementation(
      ({ signal }) => new Promise(resolve => {
        requests.push({ signal, resolve })
      })
    )

    const oldRequest = store.fetchAvailabilityReservations({
      from: '2099-11-25',
      to: '2099-11-26'
    })
    const newRequest = store.fetchAvailabilityReservations({
      from: '2099-11-26',
      to: '2099-11-27'
    })

    expect(requests).toHaveLength(2)
    expect(requests[0].signal.aborted).toBe(true)

    requests[1].resolve([{ id: 2 }])
    expect(await newRequest).toBe(true)

    requests[0].resolve([{ id: 1 }])
    expect(await oldRequest).toBe(false)

    expect(store.availabilityReservations).toEqual([{ id: 2 }])
    expect(store.availabilityRangeKey).toBe('2099-11-26')
    expect(store.availabilityLoading).toBe(false)
  })

  it('registra errores y se recupera en una nueva carga', async () => {
    const store = useReservationsStore()

    reservationsService.getAvailability.mockRejectedValueOnce({
      response: {
        data: { error: 'No se pudo validar la disponibilidad.' }
      }
    })

    expect(await store.fetchAvailabilityReservations({
      from: '2099-11-25',
      to: '2099-11-26'
    })).toBe(false)

    expect(store.availabilityLoadingError).toContain(
      'No se pudo validar la disponibilidad.'
    )

    reservationsService.getAvailability.mockResolvedValueOnce([])

    expect(await store.fetchAvailabilityReservations({
      from: '2099-11-26',
      to: '2099-11-27'
    })).toBe(true)

    expect(store.availabilityLoadingError).toBeNull()
    expect(store.availabilityLoading).toBe(false)
  })
})
