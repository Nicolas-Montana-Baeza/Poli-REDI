import test from 'node:test'
import assert from 'node:assert/strict'

import {
  validatePolicyDraft
} from './policyAdministration.js'

import {
  normalizeReservationPolicy
} from './reservationRules.js'

const resources = [{
  id: 1,
  name: 'Cancha de prueba',
  capacity: 20,
  reservationMode: 'RESERVABLE',
  isActive: true
}]

const baseDraft = {
  reservableWindowDays: 7,
  requestFrequencyDays: 7,
  confirmationDeadlineMinutes: 60,
  minimumParticipants: 10,
  openingMinute: 480,
  closingMinute: 1320,
  slotIntervalMinutes: 15,
  resourceIds: [1],
  groupResources: [{
    resourceId: 1,
    minimumParticipants: 10
  }]
}

test('UX-001: admite intervalos de 15 y 30', () => {
  for (const interval of [15, 30]) {
    const result = validatePolicyDraft(
      {
        ...baseDraft,
        slotIntervalMinutes: interval
      },
      '30, 60',
      resources
    )

    assert.deepEqual(result.errors, [])
    assert.equal(
      result.payload?.slotIntervalMinutes,
      interval
    )
  }
})

test('UX-001: rechaza intervalos arbitrarios', () => {
  for (const interval of [1, 7, 20, 45, 1440]) {
    const result = validatePolicyDraft(
      {
        ...baseDraft,
        slotIntervalMinutes: interval
      },
      '30, 60',
      resources
    )

    assert.equal(result.payload, null)
    assert.ok(
      result.errors.some(error =>
        error.includes('15 o 30 minutos')
      ),
      `Falta error de intervalo para ${interval}`
    )
  }
})

test('UX-001: rechaza intervalos inválidos', () => {
  for (const interval of ['', null, -1, 'abc']) {
    const result = validatePolicyDraft(
      {
        ...baseDraft,
        slotIntervalMinutes: interval
      },
      '30, 60',
      resources
    )

    assert.equal(result.payload, null)
    assert.ok(result.errors.length > 0)
  }
})

test('UX-001: políticas históricas siguen legibles', () => {
  const historical = normalizeReservationPolicy({
    reservableWindowDays: 7,
    openingMinute: 480,
    closingMinute: 1320,
    slotIntervalMinutes: 20,
    allowedDurations: [60],
    resourceIds: [1]
  })

  assert.ok(historical)
  assert.equal(historical.slotIntervalMinutes, 20)
})
