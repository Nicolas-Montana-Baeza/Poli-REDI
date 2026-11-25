import { describe, expect, it } from 'vitest'

import {
  getResourceCapacity,
  getResourceModeLabel
} from '../../utils/reservationUx'

describe('UX-001: información previa de reserva', () => {
  it('presenta etiquetas humanas para modalidades', () => {
    const cases = {
      RESERVABLE: 'Reserva con horario',
      OPEN_USE: 'Uso libre',
      ADMIN_ONLY: 'Gestionada por administración',
      INFORMATIVE: 'Solo informativa'
    }

    for (const [reservationMode, label] of Object.entries(cases)) {
      expect(getResourceModeLabel({ reservationMode }))
        .toBe(label)
    }
  })

  it('admite el formato de modalidad legacy', () => {
    expect(getResourceModeLabel({
      reservation_mode: 'open_use'
    })).toBe('Uso libre')
  })

  it('no muestra códigos de modalidad desconocidos', () => {
    expect(getResourceModeLabel({
      reservationMode: 'UNKNOWN_INTERNAL_MODE'
    })).toBe('Modalidad no especificada')
  })

  it('muestra capacidad solo cuando es positiva y entera', () => {
    expect(getResourceCapacity({ capacity: 20 })).toBe(20)
    expect(getResourceCapacity({ capacity: '15' })).toBe(15)
    expect(getResourceCapacity({ capacity: 0 })).toBeNull()
    expect(getResourceCapacity({ capacity: -1 })).toBeNull()
    expect(getResourceCapacity({ capacity: 2.5 })).toBeNull()
    expect(getResourceCapacity({ capacity: null })).toBeNull()
    expect(getResourceCapacity({})).toBeNull()
  })
})
