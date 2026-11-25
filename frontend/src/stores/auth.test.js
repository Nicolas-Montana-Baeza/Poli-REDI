import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useAuthStore } from './auth'
import api from '../services/api'
import { getCurrentAccount, logout } from '../auth/authService'

vi.mock('../services/api', () => ({
  default: { get: vi.fn(), patch: vi.fn() }
}))

vi.mock('../auth/authService', () => ({
  getCurrentAccount: vi.fn(),
  clearDevRutResetFlag: vi.fn(),
  logout: vi.fn()
}))

describe('BACK-023: sesión compartida', () => {
  beforeEach(() => {
    sessionStorage.clear()
    vi.clearAllMocks()
    setActivePinia(createPinia())

    getCurrentAccount.mockResolvedValue({
      username: 'test@example.invalid'
    })
    api.get.mockResolvedValue({
      data: { id: 1, isAdmin: false }
    })
    logout.mockResolvedValue(undefined)
  })

  it('comparte una petición en curso', async () => {
    const store = useAuthStore()
    const first = store.initializeSession()
    const second = store.loadAuthUser()

    const [firstUser, secondUser] = await Promise.all([
      first,
      second
    ])

    expect(firstUser).toEqual(secondUser)
    expect(firstUser).toEqual({
      id: 1,
      isAdmin: false
    })

    expect(getCurrentAccount).toHaveBeenCalledTimes(1)
    expect(api.get).toHaveBeenCalledTimes(1)
    expect(api.get).toHaveBeenCalledWith('/me')
  })

  it('reutiliza la sesión inicializada', async () => {
    const store = useAuthStore()

    await store.initializeSession()
    await store.loadAuthUser()
    await store.initializeSession()

    expect(api.get).toHaveBeenCalledTimes(1)
  })

  it('permite refresco explícito tras login', async () => {
    const store = useAuthStore()

    await store.initializeSession()
    await store.loadAuthUser({ force: true })

    expect(api.get).toHaveBeenCalledTimes(2)
  })

  it('invalida usuario y caché al cerrar sesión', async () => {
    const store = useAuthStore()

    await store.initializeSession()
    await store.logoutUser()

    expect(store.user).toBeNull()
    expect(store.account).toBeNull()

    await store.loadAuthUser()
    expect(api.get).toHaveBeenCalledTimes(1)
  })

  it('descarta respuestas tardías después del logout', async () => {
    const store = useAuthStore()
    let finishRequest

    api.get.mockImplementationOnce(
      () => new Promise((resolve) => {
        finishRequest = resolve
      })
    )

    const pending = store.loadAuthUser()

    await vi.waitFor(() => {
      expect(finishRequest).toBeTypeOf('function')
    })

    await store.logoutUser()

    finishRequest({
      data: { id: 99, isAdmin: true }
    })

    expect(await pending).toBeNull()
    expect(store.user).toBeNull()
    expect(store.account).toBeNull()
  })
})
