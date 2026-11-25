import {
  beforeEach,
  describe,
  expect,
  it,
  vi
} from 'vitest'
import {
  flushPromises,
  shallowMount
} from '@vue/test-utils'

import JoinReservationView from './JoinReservationView.vue'
import { reservationsService } from '../services/reservations.service'

vi.mock('../services/reservations.service', () => ({
  reservationsService: {
    getGroupProgress: vi.fn(),
    joinGroup: vi.fn(),
    leaveGroup: vi.fn()
  }
}))

const baseProgress = {
  reservationId: 101,
  participantCount: 9,
  minimumParticipants: 10,
  capacity: 20,
  status: 'PENDING',
  groupCondition: 'PENDING_MINIMUM',
  isMember: false,
  isOwner: false
}

const loadGroup = async (overrides = {}) => {
  const group = { ...baseProgress, ...overrides }

  reservationsService.getGroupProgress.mockResolvedValue(group)

  const wrapper = shallowMount(JoinReservationView)

  await wrapper.get('#join-code').setValue('ABCDE-FGHIJ')
  await wrapper.get('form').trigger('submit')
  await flushPromises()

  expect(
    reservationsService.getGroupProgress
  ).toHaveBeenCalledWith('ABCDE-FGHIJ')

  return wrapper
}

const findJoinButton = wrapper =>
  wrapper.findAll('button').find(button =>
    button.text().includes('Unirme a la reserva')
  )

describe('UX-001: capacidad de reservas grupales', () => {
  beforeEach(() => {
    vi.resetAllMocks()
  })

  it('bloquea nuevas incorporaciones cuando el grupo está lleno', async () => {
    const wrapper = await loadGroup({
      participantCount: 20,
      capacity: 20
    })

    const button = findJoinButton(wrapper)

    expect(button).toBeDefined()
    expect(button.attributes('disabled')).toBeDefined()

    expect(wrapper.get('.message--capacity').text())
      .toContain('20 de')

    expect(wrapper.get('.message--capacity').text())
      .toContain('20 personas')

    await button.trigger('click')

    expect(reservationsService.joinGroup)
      .not.toHaveBeenCalled()

    wrapper.unmount()
  })

  it('bloquea grupos con conteo superior a capacidad', async () => {
    const wrapper = await loadGroup({
      participantCount: 21,
      capacity: 20
    })

    const button = findJoinButton(wrapper)

    expect(button.attributes('disabled')).toBeDefined()
    expect(wrapper.get('.message--capacity').exists())
      .toBe(true)

    wrapper.unmount()
  })

  it('permite unirse cuando todavía hay cupos', async () => {
    const wrapper = await loadGroup({
      participantCount: 19,
      capacity: 20
    })

    reservationsService.joinGroup.mockResolvedValue({
      ...baseProgress,
      participantCount: 20,
      capacity: 20,
      status: 'CONFIRMED',
      isMember: true
    })

    const button = findJoinButton(wrapper)

    expect(button.attributes('disabled')).toBeUndefined()
    expect(wrapper.find('.message--capacity').exists())
      .toBe(false)

    await button.trigger('click')
    await flushPromises()

    expect(reservationsService.joinGroup)
      .toHaveBeenCalledOnce()

    expect(reservationsService.joinGroup)
      .toHaveBeenCalledWith('ABCDE-FGHIJ')

    expect(wrapper.text())
      .toContain('Te uniste correctamente')

    wrapper.unmount()
  })

  it('no ofrece incorporación a quien ya participa', async () => {
    const wrapper = await loadGroup({
      participantCount: 20,
      capacity: 20,
      isMember: true,
      isOwner: false
    })

    expect(findJoinButton(wrapper)).toBeUndefined()

    expect(wrapper.find('.message--capacity').exists())
      .toBe(false)

    expect(wrapper.text()).toContain('Retirarme')

    wrapper.unmount()
  })

  it('informa cuando el backend rechaza un cupo ocupado en concurrencia', async () => {
    const wrapper = await loadGroup({
      participantCount: 19,
      capacity: 20
    })

    reservationsService.joinGroup.mockRejectedValue({
      response: {
        status: 409,
        data: {
          error: 'La reserva alcanzó su capacidad máxima.'
        }
      }
    })

    await findJoinButton(wrapper).trigger('click')
    await flushPromises()

    expect(wrapper.get('.message--error').text())
      .toContain('capacidad máxima')

    expect(reservationsService.joinGroup)
      .toHaveBeenCalledOnce()

    wrapper.unmount()
  })
})
