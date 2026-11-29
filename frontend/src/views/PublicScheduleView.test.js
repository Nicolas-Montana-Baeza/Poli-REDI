import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { getBusinessDateKey } from '@/utils/businessTime'
import PublicScheduleView from './PublicScheduleView.vue'

const fake = vi.hoisted(() => ({ load: vi.fn() }))

vi.mock('@/services/publicSchedule.service', () => ({
  fetchPublicSchedule: (...args) => fake.load(...args)
}))

const today = getBusinessDateKey()

const fixture = (date) => ({
  date,
  generatedAt: new Date().toISOString(),
  entries: [{
    resourceId: 1,
    resourceName: 'Cancha 1',
    startTime: `${date}T10:00:00-03:00`,
    durationMinutes: 60,
    kind: 'reservation',
    label: 'Reserva particular',
    userFullName: 'Nombre secreto',
    userRut: '11111111-1',
    userEmail: 'correo@privado.example',
    title: 'Título privado'
  }]
})

describe('DISPLAY-001 — calendario público', () => {
  beforeEach(() => {
    fake.load.mockReset()
    fake.load.mockImplementation(async ({ date } = {}) =>
      fixture(date || today)
    )
  })

  it('muestra el calendario sin datos personales ni controles de reserva', async () => {
    const wrapper = mount(PublicScheduleView)
    await flushPromises()

    expect(wrapper.find('.resource-timeline').exists()).toBe(true)
    expect(wrapper.text()).toContain('Cancha 1')
    expect(wrapper.text()).toContain('Reserva particular')
    expect(wrapper.text()).not.toContain('Nombre secreto')
    expect(wrapper.text()).not.toContain('11111111-1')
    expect(wrapper.text()).not.toContain('correo@privado.example')
    expect(wrapper.text()).not.toContain('Título privado')
    expect(wrapper.find('.keyboard-booking').exists()).toBe(false)
    expect(wrapper.find('a[href="/login?redirect=%2Favailability"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('permite consultar detalles públicos de una ocupación', async () => {
    const wrapper = mount(PublicScheduleView)
    await flushPromises()

    await wrapper.get('.reservation-block').trigger('click')

    expect(wrapper.get('[role="dialog"]').text()).toContain('Cancha 1')
    expect(wrapper.get('[role="dialog"]').text()).toContain('Reserva particular')
    expect(wrapper.get('[role="dialog"]').text()).not.toContain('Nombre secreto')
    wrapper.unmount()
  })

  it('consulta una fecha diferente al navegar', async () => {
    const wrapper = mount(PublicScheduleView)
    await flushPromises()

    await wrapper.get('[aria-label="Día siguiente"]').trigger('click')
    await flushPromises()

    expect(fake.load).toHaveBeenCalledWith(
      expect.objectContaining({
        date: expect.stringMatching(/^\d{4}-\d{2}-\d{2}$/)
      })
    )
    wrapper.unmount()
  })

  it('recorta correctamente ocupaciones entre páginas de televisión', async () => {
    fake.load.mockImplementation(async ({ date } = {}) => {
      const day = date || today
      const data = fixture(day)
      data.entries[0].startTime = `${day}T11:30:00`
      data.entries[0].durationMinutes = 180
      return data
    })

    const wrapper = mount(PublicScheduleView)
    await flushPromises()

    await wrapper.get('[data-test="tv-toggle"]').trigger('click')
    expect(wrapper.get('[data-test="tv-navigation"]').text())
      .toContain('Página 1 de')

    const first = wrapper.get('.reservation-block')
    expect(parseFloat(first.element.style.height))
      .toBeCloseTo(30 * 1.35, 4)

    await wrapper.get('[data-test="tv-next"]').trigger('click')
    const second = wrapper.get('.reservation-block')
    expect(parseFloat(second.element.style.height))
      .toBeCloseTo(150 * 1.35, 4)

    expect(wrapper.find('.keyboard-booking').exists()).toBe(false)
    wrapper.unmount()
  })

  it('mantiene cerrada la pantalla cuando la API está deshabilitada', async () => {
    fake.load.mockRejectedValueOnce(
      Object.assign(new Error('disabled'), { status: 404 })
    )

    const wrapper = mount(PublicScheduleView)
    await flushPromises()

    expect(wrapper.text()).toContain('Pantalla informativa no habilitada')
    expect(wrapper.find('.resource-timeline').exists()).toBe(false)
    wrapper.unmount()
  })
})
