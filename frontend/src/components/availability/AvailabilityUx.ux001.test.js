import { describe, expect, it } from 'vitest'
import { mount, shallowMount } from '@vue/test-utils'

import ReservationBlock from './ReservationBlock.vue'
import ScheduleGrid from './ScheduleGrid.vue'

import {
  availabilityLegend,
  getAvailabilityCategory
} from '../../utils/reservationUx'

const reservation = {
  id: 1,
  resourceId: 1,
  startTime: '2026-11-25T10:00:00-03:00',
  durationMinutes: 60,
  status: 'CONFIRMED',
  title: 'Reserva de prueba'
}

describe('UX-001: leyenda y categorías', () => {
  it('incluye las cinco categorías requeridas', () => {
    expect(availabilityLegend.map(item => item.label))
      .toEqual([
        'Disponible',
        'Reservado',
        'Bloqueo',
        'Mantención',
        'Actividad institucional'
      ])
  })

  it('identifica las categorías con datos reales de la API', () => {
    expect(getAvailabilityCategory(reservation))
      .toBe('reserved')

    expect(getAvailabilityCategory({
      ...reservation,
      type: 'blocked',
      isAvailabilityBlock: true,
      activityType: 'MAINTENANCE'
    })).toBe('maintenance')

    expect(getAvailabilityCategory({
      ...reservation,
      type: 'blocked',
      isAvailabilityBlock: true,
      activityType: 'EVENT'
    })).toBe('blocked')

    expect(getAvailabilityCategory({
      ...reservation,
      isScheduledActivity: true
    })).toBe('institutional')

    expect(getAvailabilityCategory({
      ...reservation,
      isWorkshop: true
    })).toBe('institutional')
  })

  it('aplica clases visuales diferenciadas', () => {
    const cases = [
      [{ ...reservation }, 'confirmed'],
      [{
        ...reservation,
        type: 'blocked',
        activityType: 'MAINTENANCE'
      }, 'maintenance'],
      [{
        ...reservation,
        type: 'blocked',
        activityType: 'OTHER'
      }, 'blocked'],
      [{
        ...reservation,
        isScheduledActivity: true
      }, 'scheduled'],
      [{
        ...reservation,
        status: 'PENDING'
      }, 'pending']
    ]

    for (const [item, expectedClass] of cases) {
      const wrapper = mount(ReservationBlock, {
        props: { reservation: item }
      })

      expect(wrapper.classes()).toContain(expectedClass)
      wrapper.unmount()
    }
  })

  it('presenta una leyenda textual accesible', () => {
    const wrapper = shallowMount(ScheduleGrid, {
      props: {
        resources: [{ id: 1, name: 'Cancha 1' }]
      }
    })

    expect(wrapper.find('.availability-legend').attributes('aria-label'))
      .toBe('Leyenda de disponibilidad')

    for (const item of availabilityLegend) {
      expect(wrapper.find('.availability-legend').text())
        .toContain(item.label)
    }

    wrapper.unmount()
  })

  it('identifica el contenedor de recurso único', () => {
    const wrapper = shallowMount(ScheduleGrid, {
      props: {
        resources: [{ id: 1, name: 'Cancha 1' }]
      }
    })

    expect(
      wrapper.find('.timelines-wrapper.single-resource').exists()
    ).toBe(true)

    wrapper.unmount()
  })

  it('conserva la vista de múltiples recursos', () => {
    const wrapper = shallowMount(ScheduleGrid, {
      props: {
        resources: [
          { id: 1, name: 'Cancha 1' },
          { id: 2, name: 'Cancha 2' }
        ]
      }
    })

    expect(
      wrapper.find('.timelines-wrapper.single-resource').exists()
    ).toBe(false)

    expect(wrapper.find('.mobile-focus-hint').exists()).toBe(true)

    wrapper.unmount()
  })
})
