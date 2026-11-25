import {
  beforeEach,
  describe,
  expect,
  it,
  vi
} from 'vitest'
import { mount } from '@vue/test-utils'

import AuthCallbackView from './AuthCallbackView.vue'
import { initializeAuth } from '../auth/authService'

const doubles = vi.hoisted(() => ({
  replace: vi.fn(),
  loadAuthUser: vi.fn(),
  authStore: {
    errorStatus: null,
    error: '',
    loadAuthUser: null
  }
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({
    replace: doubles.replace
  })
}))

vi.mock('../stores/auth', () => ({
  useAuthStore: () => doubles.authStore
}))

vi.mock('../auth/authService', async (importOriginal) => {
  const actual = await importOriginal()

  return {
    ...actual,
    initializeAuth: vi.fn()
  }
})

vi.mock('../components/auth/AuthLoadingScreen.vue', () => ({
  default: {
    name: 'AuthLoadingScreen',
    props: [
      'stageText',
      'errorMessage',
      'showActions'
    ],
    template:
      '<div class="auth-loading-test">{{ errorMessage }}</div>'
  }
}))

const openCallback = () => mount(AuthCallbackView)

const expectDestination = async (destination) => {
  await vi.waitFor(
    () => {
      expect(doubles.replace)
        .toHaveBeenCalledWith(destination)
    },
    { timeout: 2000 }
  )
}

describe('AUTH-005: retorno posterior al login', () => {
  beforeEach(() => {
    sessionStorage.clear()
    vi.resetAllMocks()

    doubles.authStore.errorStatus = null
    doubles.authStore.error = ''
    doubles.authStore.loadAuthUser = doubles.loadAuthUser

    initializeAuth.mockResolvedValue({
      username: 'test@example.invalid'
    })

    doubles.loadAuthUser.mockResolvedValue({
      id: 1,
      isAdmin: false
    })

    doubles.replace.mockResolvedValue(undefined)
  })

  it('recupera la ruta solicitada tras autenticarse', async () => {
    sessionStorage.setItem(
      'redirectAfterLogin',
      '/reservations?tab=history#detalle'
    )

    const wrapper = openCallback()

    await expectDestination(
      '/reservations?tab=history#detalle'
    )

    expect(initializeAuth).toHaveBeenCalledOnce()

    expect(doubles.loadAuthUser)
      .toHaveBeenCalledWith({ force: true })

    expect(
      sessionStorage.getItem('redirectAfterLogin')
    ).toBeNull()

    wrapper.unmount()
  })

  it.each([
    '/login?redirect=/users',
    '/auth/callback',
    '/blocked'
  ])('no redirige a destino prohibido %s', async (path) => {
    sessionStorage.setItem('redirectAfterLogin', path)

    const wrapper = openCallback()

    await expectDestination('/')

    expect(
      sessionStorage.getItem('redirectAfterLogin')
    ).toBeNull()

    wrapper.unmount()
  })

  it('usa / cuando no existe destino guardado', async () => {
    const wrapper = openCallback()

    await expectDestination('/')

    wrapper.unmount()
  })

  it('redirige a /blocked cuando /me devuelve 403', async () => {
    doubles.loadAuthUser.mockResolvedValue(null)
    doubles.authStore.errorStatus = 403

    const wrapper = openCallback()

    await expectDestination('/blocked')

    expect(doubles.replace)
      .not.toHaveBeenCalledWith('/')

    wrapper.unmount()
  })

  it('expone un error si falla la recuperación de identidad', async () => {
    initializeAuth.mockRejectedValue(
      new Error('Error de autenticación de prueba')
    )

    const wrapper = openCallback()

    await vi.waitFor(() => {
      expect(wrapper.text()).toContain(
        'Error de autenticación de prueba'
      )
    })

    expect(doubles.replace)
      .not.toHaveBeenCalled()

    wrapper.unmount()
  })
})
