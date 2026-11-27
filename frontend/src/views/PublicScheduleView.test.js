import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import PublicScheduleView from './PublicScheduleView.vue'

const fake = vi.hoisted(() => ({ load: vi.fn() }))
vi.mock('@/services/publicSchedule.service', () => ({
  fetchPublicSchedule: (...args) => fake.load(...args)
}))

describe('DISPLAY-001 — cronograma público', () => {
  it('solo muestra categorías, recursos y horas, sin interacción ni PII', async () => {
    fake.load.mockResolvedValueOnce({
      date: '2026-11-27', generatedAt: '2026-11-27T10:00:00-03:00',
      entries: [{
        resourceId: 1, resourceName: 'Cancha 1',
        startTime: '2026-11-27T10:00:00-03:00',
        durationMinutes: 60, kind: 'reservation', label: 'Reserva particular',
        userFullName: 'Nombre secreto', userEmail: 'correo@privado.example',
        userRut: '11111111-1', title: 'Título privado'
      }]
    })
    const wrapper = mount(PublicScheduleView)
    await flushPromises()
    expect(wrapper.text()).toContain('Cancha 1')
    expect(wrapper.text()).toContain('Reserva particular')
    expect(wrapper.text()).not.toContain('Nombre secreto')
    expect(wrapper.text()).not.toContain('correo@privado.example')
    expect(wrapper.text()).not.toContain('11111111-1')
    expect(wrapper.text()).not.toContain('Título privado')
    expect(wrapper.findAll('button, a, form, input')).toHaveLength(0)
    wrapper.unmount()
  })

  it('expone claramente la deshabilitación por defecto (HTTP 404)', async () => {
    fake.load.mockRejectedValueOnce(Object.assign(new Error('disabled'), { status: 404 }))
    const wrapper = mount(PublicScheduleView)
    await flushPromises()
    expect(wrapper.text()).toContain('Pantalla informativa no habilitada')
    expect(wrapper.findAll('button, a, form')).toHaveLength(0)
    wrapper.unmount()
  })

  it('no muestra información caducada tras un error de red', async () => {
    fake.load.mockRejectedValueOnce(new Error('red'))
    const wrapper = mount(PublicScheduleView)
    await flushPromises()
    expect(wrapper.text()).toContain('No se pudo actualizar el cronograma')
    wrapper.unmount()
  })
})
