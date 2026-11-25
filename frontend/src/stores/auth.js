import { defineStore } from 'pinia'
import api from '../services/api'
import {
  clearDevRutResetFlag,
  getCurrentAccount,
  logout
} from '../auth/authService'

// Cada instancia del store comparte una sola petición en curso.
const authLoads = new WeakMap()
const authEpochs = new WeakMap()

const authEpoch = (store) => authEpochs.get(store) ?? 0

const invalidateAuth = (store) => {
  authEpochs.set(store, authEpoch(store) + 1)
  authLoads.delete(store)
}

const LOGOUT_PENDING_KEY =
  'poli_redi_logout_pending'

const hasPendingLogout = () => {
  if (typeof sessionStorage === 'undefined') {
    return false
  }

  return (
    sessionStorage.getItem(
      LOGOUT_PENDING_KEY
    ) === 'true'
  )
}

const markLogoutPending = () => {
  if (typeof sessionStorage === 'undefined') {
    return
  }

  sessionStorage.setItem(
    LOGOUT_PENDING_KEY,
    'true'
  )
}

const clearLogoutPending = () => {
  if (typeof sessionStorage === 'undefined') {
    return
  }

  sessionStorage.removeItem(
    LOGOUT_PENDING_KEY
  )
}

const getFriendlyApiError = (error, fallback) => {
  if (!error.response) {
    return 'No se pudo conectar con el backend. Verifica que el servidor esté encendido.'
  }

  return error.response?.data?.error || fallback
}

export const useAuthStore = defineStore('auth', {
  state: () => ({
    account: null,
    user: null,

    // false = todavía no sabemos si existe una sesión.
    // true = la sesión ya fue resuelta.
    initialized: false,

    // Mantiene visible la transición global mientras
    // se destruye la sesión local / Microsoft.
    loggingOut: hasPendingLogout(),

    loading: false,
    error: null,
    errorStatus: null
  }),

  getters: {
    isAuthenticated: (state) => !!state.account,
    isAdmin: (state) => state.user?.isAdmin === true,
    isBlocked: (state) => state.user?.isBlocked === true
  },

  actions: {
    initializeSession() {
      return this.loadAuthUser()
    },

    loadAuthUser({ force = false } = {}) {
      if (this.loggingOut) {
        return Promise.resolve(null)
      }

      const pending = authLoads.get(this)
      if (pending) {
        return pending
      }

      if (this.initialized && !force) {
        return Promise.resolve(this.user)
      }

      const epoch = authEpoch(this)
      this.loading = true
      this.error = null
      this.errorStatus = null

      const request = (async () => {
        try {
          const account = await getCurrentAccount()

          if (authEpoch(this) !== epoch || this.loggingOut) {
            return null
          }

          this.account = account

          if (!account) {
            this.user = null
            return null
          }

          const response = await api.get('/me')

          if (authEpoch(this) !== epoch || this.loggingOut) {
            return null
          }

          this.user = response.data
          clearDevRutResetFlag()
          return this.user
        } catch (error) {
          if (authEpoch(this) !== epoch || this.loggingOut) {
            return null
          }

          this.error = getFriendlyApiError(
            error,
            'No se pudo cargar tu sesión.'
          )
          this.errorStatus = error.response?.status || null
          this.user = null
          return null
        } finally {
          if (authEpoch(this) === epoch && !this.loggingOut) {
            this.loading = false
            this.initialized = true
          }
        }
      })()

      authLoads.set(this, request)
      const release = () => {
        if (authLoads.get(this) === request) {
          authLoads.delete(this)
        }
      }
      request.then(release, release)

      return request
    },

    async logoutUser() {
      if (this.loggingOut) {
        return
      }

      invalidateAuth(this)
      markLogoutPending()
      this.loggingOut = true
      this.loading = false

      this.account = null
      this.user = null
      this.initialized = true
      this.error = null
      this.errorStatus = null

      try {
        await logout()
      } catch (error) {
        clearLogoutPending()
        this.loggingOut = false

        this.error =
          error?.message ||
          'No se pudo cerrar la sesión.'

        throw error
      }
    },

    finishLogout() {
      invalidateAuth(this)
      clearLogoutPending()

      this.loggingOut = false

      // Después de cerrar sesión ya conocemos
      // definitivamente el estado de autenticación:
      // no existe una sesión activa.
      this.account = null
      this.user = null
      this.initialized = true

      this.loading = false
      this.error = null
      this.errorStatus = null
    },

    async updateRut(rut) {
      this.error = null

      try {
        const response = await api.patch('/me/rut', {
          rut
        })

        this.user = response.data

        return this.user
      } catch (error) {
        this.error = getFriendlyApiError(
          error,
          'No se pudo actualizar el RUT.'
        )

        throw new Error(this.error)
      }
    }
  }
})
