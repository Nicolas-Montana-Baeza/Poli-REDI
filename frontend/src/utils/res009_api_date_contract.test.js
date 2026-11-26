import { describe, expect, it } from 'vitest'
import { santiagoLocalToISOString } from './availabilityBlockTime'

const cases = [
  {
    name: 'verano',
    wall: '2026-11-24T10:00',
    api: '2026-11-24T10:00:00-03:00',
    utc: '2026-11-24T13:00:00.000Z'
  },
  {
    name: 'invierno',
    wall: '2026-06-21T10:00',
    api: '2026-06-21T10:00:00-04:00',
    utc: '2026-06-21T14:00:00.000Z'
  }
]

const formatter = new Intl.DateTimeFormat('en-US', {
  timeZone: 'America/Santiago',
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23'
})

const parts = value => Object.fromEntries(
  formatter.formatToParts(new Date(value))
    .filter(part => part.type !== 'literal')
    .map(part => [part.type, part.value])
)

describe('RES-009: contrato JSON de fechas API/frontend', () => {
  for (const scenario of cases) {
    it(`mantiene el instante y la hora chilena en ${scenario.name}`, () => {
      expect(new Date(scenario.api).toISOString()).toBe(scenario.utc)
      expect(santiagoLocalToISOString(scenario.wall)).toBe(scenario.utc)

      const local = parts(scenario.api)

      expect(
        `${local.year}-${local.month}-${local.day}T${local.hour}:${local.minute}`
      ).toBe(scenario.wall)
    })
  }
})
