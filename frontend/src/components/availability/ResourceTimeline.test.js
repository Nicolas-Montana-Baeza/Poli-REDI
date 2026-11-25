import { describe, expect, it } from 'vitest'
import { shallowMount } from '@vue/test-utils'
import ResourceTimeline from './ResourceTimeline.vue'
import {
  getResourceEligibility
} from '../../utils/availabilityRules.js'

const policy = { resourceIds: [1] }

const baseResource = {
  id: 1,
  name: 'Cancha de prueba',
  type: 'COURT',
  isActive: true,
  status: 'available',
  reservationMode: 'RESERVABLE'
}

const mountResource = (resource, isAdmin = false) => {
  const eligibility = getResourceEligibility(
    resource,
    policy,
    isAdmin
  )

  return shallowMount(ResourceTimeline, {
    props: {
      resource: {
        ...resource,
        bookingEnabled: eligibility.eligible,
        bookingReason: eligibility.reason
      },
      reservations: [],
      allReservations: [],
      currentUserId: 7,
      selectedDate: '2099-11-25',
      startHour: 8,
      endHour: 20,
      slotIntervalMinutes: 15,
      pixelsPerMinute: 2
    }
  })
}

describe('BACK-020: interacción del calendario', () => {
  it.each([
    [
      'inactivo',
      { ...baseResource, isActive: false },
      'No disponible.'
    ],
    [
      'informativo',
      {
        ...baseResource,
        reservationMode: 'INFORMATIVE'
      },
      'Uso informativo.'
    ],
    [
      'solo administración',
      {
        ...baseResource,
        reservationMode: 'ADMIN_ONLY'
      },
      'Solo administración.'
    ],
    [
      'fuera de política',
      { ...baseResource, id: 99 },
      'El recurso no está incluido en la política vigente.'
    ]
  ])('bloquea recurso %s', async (_, resource, reason) => {
    const wrapper = mountResource(resource)

    const timeline = wrapper.get('.timeline')

    expect(timeline.attributes('aria-disabled'))
      .toBe('true')

    expect(timeline.classes())
      .toContain('booking-disabled')

    expect(wrapper.text()).toContain(reason)

    await timeline.trigger('click', {
      clientY: 200,
      clientX: 20
    })

    expect(wrapper.emitted('slot-selected'))
      .toBeUndefined()

    wrapper.unmount()
  })

  it('mantiene bloqueado ADMIN_ONLY para MVP1 admin', async () => {
    const wrapper = mountResource(
      {
        ...baseResource,
        reservationMode: 'ADMIN_ONLY'
      },
      true
    )

    await wrapper.get('.timeline').trigger('click', {
      clientY: 200
    })

    expect(wrapper.emitted('slot-selected'))
      .toBeUndefined()

    wrapper.unmount()
  })

  it.each(['RESERVABLE', 'OPEN_USE'])(
    'permite seleccionar un horario en %s',
    async (mode) => {
      const wrapper = mountResource({
        ...baseResource,
        reservationMode: mode
      })

      const timeline = wrapper.get('.timeline')

      expect(timeline.attributes('aria-disabled'))
        .toBe('false')

      await timeline.trigger('click', {
        clientY: 200,
        clientX: 20
      })

      expect(wrapper.emitted('slot-selected')?.length)
        .toBe(1)

      wrapper.unmount()
    }
  )
})

describe('BACK-020: navegación por teclado', () => {
  it.each(['RESERVABLE', 'OPEN_USE'])(
    'permite seleccionar las 10:00 en %s',
    async (mode) => {
      const wrapper = mountResource({
        ...baseResource,
        reservationMode: mode
      })

      const input = wrapper.get('.keyboard-hour')
      const button = wrapper.get(
        '.keyboard-booking button'
      )

      expect(input.attributes('type')).toBe('time')
      expect(button.attributes('type')).toBe('button')
      expect(input.attributes('min')).toBe('08:00')
      expect(input.attributes('step')).toBe('900')

      await input.setValue('10:00')
      await button.trigger('click')

      expect(wrapper.emitted('slot-selected')?.[0]?.[0])
        .toEqual(expect.objectContaining({
          hour: '10:00'
        }))

      wrapper.unmount()
    }
  )

  it.each(['ADMIN_ONLY', 'INFORMATIVE'])(
    'no ofrece selección de teclado en %s',
    (mode) => {
      const wrapper = mountResource({
        ...baseResource,
        reservationMode: mode
      })

      expect(
        wrapper.find('.keyboard-booking').exists()
      ).toBe(false)

      expect(
        wrapper.get('.timeline').attributes('aria-disabled')
      ).toBe('true')

      wrapper.unmount()
    }
  )

  it('rechaza una hora anterior a la jornada', async () => {
    const wrapper = mountResource(baseResource)

    await wrapper.get('.keyboard-hour').setValue('07:00')
    await wrapper.get(
      '.keyboard-booking button'
    ).trigger('click')

    expect(wrapper.emitted('slot-selected'))
      .toBeUndefined()

    expect(wrapper.get('[role="alert"]').text())
      .toContain('dentro de la jornada')

    wrapper.unmount()
  })
})
