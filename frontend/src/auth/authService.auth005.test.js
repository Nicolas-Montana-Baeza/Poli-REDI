import { describe, expect, it } from 'vitest'
import { getSafeRedirectPath } from './authService'

describe('AUTH-005: sanitización del destino', () => {
  it('conserva rutas internas con query y fragmento', () => {
    expect(
      getSafeRedirectPath('/reservations?tab=history#detalle')
    ).toBe('/reservations?tab=history#detalle')
  })

  it('usa el inicio cuando el destino está vacío', () => {
    for (const value of [undefined, null, '', '  ']) {
      expect(getSafeRedirectPath(value)).toBe('/')
    }
  })

  it('rechaza rutas públicas de autenticación', () => {
    const forbidden = [
      '/login',
      '/login?redirect=/settings',
      '/login/extra',
      '/auth/callback',
      '/auth/callback/extra',
      '/blocked',
      '/blocked?reason=403'
    ]

    for (const value of forbidden) {
      expect(
        getSafeRedirectPath(value),
        `Destino prohibido: ${value}`
      ).toBe('/')
    }
  })

  it('rechaza destinos externos y relativos inseguros', () => {
    const forbidden = [
      'https://example.invalid',
      '//example.invalid/path',
      'settings',
      'javascript:alert(1)',
      '/\\example.invalid/path'
    ]

    for (const value of forbidden) {
      expect(
        getSafeRedirectPath(value),
        `Destino inseguro: ${value}`
      ).toBe('/')
    }
  })
})
