import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import ReservationForm from './ReservationForm.vue'
import DateTimePicker from './DateTimePicker.vue'

const date = '2099-11-25'
const resource = {
  id: 1,
  name: 'Cancha 1',
  reservationMode: 'RESERVABLE'
}
const policy = {
  reservableWindowDays: 14,
  openingMinute: 480,
  closingMinute: 1320,
  slotIntervalMinutes: 15,
  allowedDurations: [60, 120],
  resourceIds: [1]
}

const createForm = (extra = {}) => mount(ReservationForm, {
  props: {
    visible: true,
    slot: { resource, date, hour: '10:00' },
    resources: [resource],
    activities: [],
    policy,
    ...extra
  },
  global: { stubs: { Teleport: true } }
})

describe('QA-002: formulario de reservas', () => {
  it('envía una selección válida', async () => {
    const wrapper = createForm()
    await wrapper.get('button.submit-btn').trigger('click')

    const events = wrapper.emitted('submit')
    expect(events).toHaveLength(1)
    expect(events[0][0]).toMatchObject({
      resource,
      date,
      hour: '10:00',
      durationMinutes: 60
    })
    wrapper.unmount()
  })

  it('rechaza una selección sin instalación', async () => {
    const wrapper = createForm({
      slot: { resource: null, date, hour: '10:00' }
    })

    await wrapper.get('button.submit-btn').trigger('click')
    expect(wrapper.text()).toContain('Selecciona un recurso.')
    expect(wrapper.emitted('submit')).toBeUndefined()
    wrapper.unmount()
  })

  it('rechaza una hora fuera de jornada', async () => {
    const wrapper = createForm()
    wrapper.findComponent(DateTimePicker).vm.$emit('update', {
      date,
      hour: '07:30',
      durationMinutes: 60
    })
    await nextTick()

    await wrapper.get('button.submit-btn').trigger('click')
    expect(wrapper.text()).toContain(
      'La jornada de reservas comienza a las 08:00.'
    )
    expect(wrapper.emitted('submit')).toBeUndefined()
    wrapper.unmount()
  })

  it('mantiene visible el error recibido del backend', async () => {
    const wrapper = createForm({
      errorMessage: 'El recurso ya está reservado.'
    })

    expect(wrapper.get('[role="alert"]').text()).toContain(
      'El recurso ya está reservado.'
    )

    wrapper.findComponent(DateTimePicker).vm.$emit('update', {
      date,
      hour: '11:00',
      durationMinutes: 60
    })
    await nextTick()

    expect(wrapper.get('[role="alert"]').text()).toContain(
      'El recurso ya está reservado.'
    )
    wrapper.unmount()
  })

  it('exige confirmación explícita antes de cancelar', async () => {
    const wrapper = createForm({
      mode: 'detail',
      reservation: {
        id: 77,
        resourceName: 'Cancha 1',
        startTime: '2099-11-25T10:00:00-03:00',
        durationMinutes: 60,
        status: 'CONFIRMED'
      },
      canCancel: true
    })

    await wrapper.get('.detail-actions .app-button.danger')
      .trigger('click')

    expect(wrapper.emitted('cancel')).toBeUndefined()
    expect(wrapper.find('.cancel-confirmation').exists()).toBe(true)

    await wrapper.get(
      '.cancel-confirmation .app-button.secondary'
    ).trigger('click')

    expect(wrapper.find('.cancel-confirmation').exists()).toBe(false)
    expect(wrapper.emitted('cancel')).toBeUndefined()

    await wrapper.get('.detail-actions .app-button.danger')
      .trigger('click')
    await wrapper.get(
      '.cancel-confirmation .app-button.danger'
    ).trigger('click')

    expect(wrapper.emitted('cancel')).toHaveLength(1)
    expect(wrapper.emitted('cancel')[0][0].id).toBe(77)
    wrapper.unmount()
  })
})
