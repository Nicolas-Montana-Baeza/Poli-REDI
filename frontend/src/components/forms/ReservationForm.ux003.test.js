import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import ReservationForm from './ReservationForm.vue'
import DateTimePicker from './DateTimePicker.vue'
import { hasReservationConflict } from '../../utils/availabilityRules.js'
import { parseReservationDateTime } from '../../utils/reservationTime.js'

const date = '2099-11-25'

const court = {
  id: 1, name: 'Cancha 1', reservationMode: 'RESERVABLE'
}

const otherCourt = {
  id: 2, name: 'Cancha 2', reservationMode: 'RESERVABLE'
}

const openUse = {
  id: 3, name: 'Gimnasio', reservationMode: 'OPEN_USE'
}

const resources = [court, otherCourt, openUse]

const policy = {
  openingMinute: 480,
  closingMinute: 1320,
  slotIntervalMinutes: 15,
  allowedDurations: [60, 120],
  reservableWindowDays: 14,
  resourceIds: [1, 2, 3]
}

const occupancy = (resourceId, hour, extra = {}) => ({
  resourceId,
  userId: 9,
  startTime: `${date}T${hour}:00-03:00`,
  durationMinutes: 60,
  status: 'CONFIRMED',
  ...extra
})

const check = items => selection => {
  const resource = resources.find(
    r => r.id === Number(selection.resourceId)
  )

  const start = parseReservationDateTime(
    `${selection.date}T${selection.hour}:00`
  )

  return hasReservationConflict({
    items,
    resource,
    userId: 7,
    start,
    end: new Date(
      start.getTime() + selection.durationMinutes * 60000
    )
  })
}

const createForm = (resource, items, extra = {}) =>
  mount(ReservationForm, {
    props: {
      visible: true,
      slot: { resource, date, hour: '10:00' },
      resources,
      activities: [],
      policy,
      preventiveConflictCheck: check(items),
      ...extra
    },
    global: {
      stubs: { Teleport: true }
    }
  })

const warning = wrapper =>
  wrapper.find('[data-test="preventive-conflict"]')

const submit = wrapper =>
  wrapper.get('button.submit-btn')

describe('UX-003: conflictos preventivos', () => {
  it('detecta conflicto al ampliar duración y permite corregir', async () => {
    const wrapper = createForm(court, [occupancy(1, '11:00')])

    expect(warning(wrapper).exists()).toBe(false)

    wrapper.findComponent(DateTimePicker).vm.$emit('update', {
      date, hour: '10:00', durationMinutes: 120
    })
    await nextTick()

    expect(warning(wrapper).exists()).toBe(true)
    expect(submit(wrapper).attributes('disabled')).toBeDefined()

    wrapper.findComponent(DateTimePicker).vm.$emit('update', {
      date, hour: '12:00', durationMinutes: 60
    })
    await nextTick()

    expect(warning(wrapper).exists()).toBe(false)
    expect(submit(wrapper).attributes('disabled')).toBeUndefined()

    await submit(wrapper).trigger('click')
    expect(wrapper.emitted('submit')).toHaveLength(1)

    wrapper.unmount()
  })

  it('recalcula el conflicto al cambiar instalación', async () => {
    const wrapper = createForm(court, [occupancy(1, '10:30')])

    expect(warning(wrapper).exists()).toBe(true)

    await wrapper.get('#reservation-resource').setValue('2')

    expect(warning(wrapper).exists()).toBe(false)
    expect(submit(wrapper).attributes('disabled')).toBeUndefined()

    wrapper.unmount()
  })

  it('respeta OPEN_USE pero bloquea mantenimiento', async () => {
    const wrapper = createForm(
      openUse, [occupancy(3, '10:30')]
    )

    expect(warning(wrapper).exists()).toBe(false)

    await wrapper.setProps({
      preventiveConflictCheck: check([
        occupancy(3, '10:30', {
          type: 'blocked',
          isAvailabilityBlock: true
        })
      ])
    })

    expect(warning(wrapper).exists()).toBe(true)
    expect(submit(wrapper).attributes('disabled')).toBeDefined()

    wrapper.unmount()
  })

  it('no declara conflicto cuando faltan datos verificables', async () => {
    const wrapper = createForm(court, [], {
      preventiveConflictCheck: () => null
    })

    expect(warning(wrapper).exists()).toBe(false)

    await submit(wrapper).trigger('click')
    expect(wrapper.emitted('submit')).toHaveLength(1)

    wrapper.unmount()
  })
})
