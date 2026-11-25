import {
  beforeEach,
  describe,
  expect,
  it,
  vi
} from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import router from './index'
import NotFoundView from '../views/NotFoundView.vue'

const auth = vi.hoisted(() => ({
  initialized: true,
  account: null,
  user: null,
  loggingOut: false,
  errorStatus: null,
  initializeSession: vi.fn(),
  finishLogout: vi.fn()
}))

vi.mock('vue-router', async (importOriginal) => {
  const actual = await importOriginal()
  return {
    ...actual,
    createWebHistory: () => actual.createMemoryHistory()
  }
})

vi.mock('../stores/auth', () => ({
  useAuthStore: () => auth
}))

vi.mock('../auth/authService', () => ({
  getSafeRedirectPath: (value) =>
    typeof value === 'string' &&
    value.startsWith('/') &&
    !value.startsWith('//')
      ? value
      : '/'
}))

// Evita inicializar vistas ajenas al router.
vi.mock('../views/DashboardView.vue', () => ({
  default: { template: '<div />' }
}))
vi.mock('../views/AvailabilityView.vue', () => ({
  default: { template: '<div />' }
}))
vi.mock('../views/ReservationsView.vue', () => ({
  default: { template: '<div />' }
}))
vi.mock('../views/ReservationDetailView.vue', () => ({
  default: { template: '<div />' }
}))
vi.mock('../views/UsersView.vue', () => ({
  default: { template: '<div />' }
}))
vi.mock('../views/SettingsView.vue', () => ({
  default: { template: '<div />' }
}))
vi.mock('../views/LoginView.vue', () => ({
  default: { template: '<div />' }
}))
vi.mock('../views/BlockedView.vue', () => ({
  default: { template: '<div />' }
}))

describe('BACK-023: navegación protegida', () => {
  beforeEach(async () => {
    auth.initialized = true
    auth.account = { username: 'test@example.invalid' }
    auth.user = { id: 1, isAdmin: false }
    auth.loggingOut = false
    auth.errorStatus = null

    auth.initializeSession.mockReset()
    auth.initializeSession.mockImplementation(async () => {
      auth.initialized = true
      return auth.user
    })

    auth.finishLogout.mockReset()
    auth.finishLogout.mockImplementation(() => {
      auth.loggingOut = false
      auth.account = null
      auth.user = null
      auth.initialized = true
    })

    await router.replace('/availability')
  })

  it('muestra 404 y permite volver al inicio', async () => {
    await router.push('/ruta-inexistente')

    const current = router.currentRoute.value
    expect(current.path).toBe('/ruta-inexistente')
    expect(current.matched.at(-1).components.default)
      .toBe(NotFoundView)

    const wrapper = mount(NotFoundView, {
      global: { plugins: [router] }
    })

    expect(wrapper.text()).toContain(
      'Página no encontrada'
    )

    await wrapper.get('a[href="/"]').trigger('click')
    await flushPromises()

    expect(router.currentRoute.value.path).toBe('/')
    wrapper.unmount()
  })

  it('envía usuarios anónimos al login', async () => {
    auth.account = null
    auth.user = null

    await router.push('/reservations')

    expect(router.currentRoute.value.path).toBe('/login')
    expect(router.currentRoute.value.query.redirect)
      .toBe('/reservations')
  })

  it('impide acceso administrativo sin permisos', async () => {
    await router.push('/users')
    expect(router.currentRoute.value.path)
      .toBe('/availability')
  })

  it('permite acceso administrativo autorizado', async () => {
    auth.user = { id: 1, isAdmin: true }

    await router.push('/users')
    expect(router.currentRoute.value.path).toBe('/users')
  })

  it('redirige login autenticado sin bucles', async () => {
    await router.push('/login?redirect=/settings')
    expect(router.currentRoute.value.path).toBe('/settings')
  })

  it('inicializa una sola vez durante navegación', async () => {
    auth.initialized = false

    await router.push('/settings')
    await router.push('/reservations')

    expect(auth.initializeSession).toHaveBeenCalledTimes(1)
  })

  it('respeta el login posterior al logout', async () => {
    auth.loggingOut = true

    await router.push('/login')

    expect(router.currentRoute.value.path).toBe('/login')
    expect(auth.finishLogout).toHaveBeenCalledTimes(1)
  })

  it('redirige usuarios bloqueados sin bucles', async () => {
    auth.user = null
    auth.errorStatus = 403

    await router.push('/reservations')

    expect(router.currentRoute.value.path).toBe('/blocked')
  })
})
