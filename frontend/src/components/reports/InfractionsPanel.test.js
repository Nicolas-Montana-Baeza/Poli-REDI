// @vitest-environment happy-dom

import {
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
  vi
} from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const serviceMock = vi.hoisted(() => ({
  create: vi.fn(),
  list: vi.fn()
}))

vi.mock('@/services/infractions', () => ({
  createUserInfraction: serviceMock.create,
  listUserInfractions: serviceMock.list
}))

import InfractionsPanel from './InfractionsPanel.vue'

function mountPanel(enabled = true) {
  vi.stubEnv(
    'VITE_REP002_ADMIN_UI_ENABLED',
    enabled ? 'true' : 'false'
  )

  return mount(InfractionsPanel)
}

async function fillValidForm(wrapper, id = '202') {
  await wrapper.get('#rep002-user').setValue(id)
  await wrapper.get('#rep002-reason').setValue(
    'Incumplimiento institucional documentado'
  )
}

async function openReview(wrapper) {
  await wrapper.get('form').trigger('submit')
  expect(wrapper.find('.confirmation').exists()).toBe(true)
}

async function confirmReview(wrapper) {
  const button = wrapper
    .findAll('.confirmation button')
    .find((item) =>
      /registrar|confirmar|guardar/i.test(item.text())
    )

  expect(button, 'botón de confirmación').toBeDefined()

  await button.trigger('click')
  await flushPromises()
}

describe('REP-002: panel administrativo', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    serviceMock.list.mockResolvedValue([])
    serviceMock.create.mockResolvedValue({ id: 1 })
  })

  afterEach(() => {
    vi.unstubAllEnvs()
  })

  it('permanece oculto con la bandera deshabilitada', () => {
    const wrapper = mountPanel(false)

    expect(
      wrapper.find('.infractions-panel').exists()
    ).toBe(false)

    expect(serviceMock.list).not.toHaveBeenCalled()
    expect(serviceMock.create).not.toHaveBeenCalled()
  })

  it('impide revisar motivos y usuarios inválidos', async () => {
    const wrapper = mountPanel()

    await wrapper.get('#rep002-user').setValue('202')
    await wrapper.get('#rep002-reason').setValue('Corto')

    expect(
      wrapper.get('button[type="submit"]').attributes('disabled')
    ).toBeDefined()

    expect(wrapper.find('.confirmation').exists()).toBe(false)
  })

  it('exige revisión antes del registro', async () => {
    const wrapper = mountPanel()
    await fillValidForm(wrapper)

    await openReview(wrapper)

    expect(wrapper.text()).toContain('Confirmar registro')
    expect(wrapper.text()).toContain('202')
    expect(serviceMock.create).not.toHaveBeenCalled()
  })

  it('invalida la confirmación al cambiar de usuario', async () => {
    const wrapper = mountPanel()
    await fillValidForm(wrapper)
    await openReview(wrapper)

    await wrapper.get('#rep002-user').setValue('203')

    expect(wrapper.find('.confirmation').exists()).toBe(false)
    expect(serviceMock.create).not.toHaveBeenCalled()
  })

  it('consulta el historial del usuario seleccionado', async () => {
    const wrapper = mountPanel()
    await wrapper.get('#rep002-user').setValue('202')

    const button = wrapper
      .findAll('button')
      .find((item) => item.text().includes('Consultar historial'))

    expect(button).toBeDefined()

    await button.trigger('click')
    await flushPromises()

    expect(serviceMock.list).toHaveBeenCalledWith('202')
    expect(serviceMock.create).not.toHaveBeenCalled()
  })

  it('muestra un error si se deniega la consulta', async () => {
    serviceMock.list.mockRejectedValue({
      response: { status: 403 }
    })

    const wrapper = mountPanel()
    await wrapper.get('#rep002-user').setValue('202')

    const button = wrapper
      .findAll('button')
      .find((item) => item.text().includes('Consultar historial'))

    await button.trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain(
      'No tienes autorización para esta operación.'
    )
  })

  it('registra después de confirmar y actualiza el historial', async () => {
    const wrapper = mountPanel()
    await fillValidForm(wrapper)

    await wrapper.get('#rep002-reservation').setValue('300')

    await openReview(wrapper)
    await confirmReview(wrapper)

    expect(serviceMock.create).toHaveBeenCalledExactlyOnceWith(
      '202',
      {
        reason: 'Incumplimiento institucional documentado',
        reservation_id: '300'
      }
    )

    expect(serviceMock.list).toHaveBeenCalledWith('202')
    expect(wrapper.text()).toContain(
      'Infracción registrada correctamente.'
    )
  })

  it('no reintenta automáticamente un POST fallido', async () => {
    serviceMock.create.mockRejectedValue({
      response: { status: 503 }
    })

    const wrapper = mountPanel()
    await fillValidForm(wrapper)
    await openReview(wrapper)
    await confirmReview(wrapper)

    expect(serviceMock.create).toHaveBeenCalledTimes(1)
    expect(serviceMock.list).not.toHaveBeenCalled()

    expect(wrapper.text()).toContain(
      'El servicio de infracciones todavía no está disponible.'
    )
  })
})
