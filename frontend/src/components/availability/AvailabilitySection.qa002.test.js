import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, shallowMount } from '@vue/test-utils'
import { nextTick, reactive } from 'vue'

import AvailabilitySection from './AvailabilitySection.vue'
import CalendarToolbar from './CalendarToolbar.vue'
import ScheduleGrid from './ScheduleGrid.vue'
import ReservationForm from '../forms/ReservationForm.vue'

const mocks = vi.hoisted(() => ({
  resources: null,
  reservations: null,
  auth: null,
  activities: null,
  policy: null,
  route: null,
  router: null
}))

vi.mock('vue-router', () => ({
  useRoute: () => mocks.route,
  useRouter: () => mocks.router
}))

vi.mock('@/stores/resources', () => ({
  useResourcesStore: () => mocks.resources
}))
vi.mock('@/stores/reservations', () => ({
  useReservationsStore: () => mocks.reservations
}))
vi.mock('@/stores/auth', () => ({
  useAuthStore: () => mocks.auth
}))
vi.mock('@/stores/activities', () => ({
  useActivitiesStore: () => mocks.activities
}))
vi.mock('@/stores/reservationPolicy', () => ({
  useReservationPolicyStore: () => mocks.policy
}))

const court = {
  id: 1,
  name: 'Cancha 1',
  reservationMode: 'RESERVABLE',
  isActive: true,
  status: 'available'
}

const informative = {
  id: 2,
  name: 'Sala informativa',
  reservationMode: 'INFORMATIVE',
  isActive: true,
  status: 'available'
}

let wrapper

beforeEach(() => {
  mocks.resources = reactive({
    resources: [court, informative],
    loading: false,
    error: null,
    fetchResources: vi.fn().mockResolvedValue()
  })

  mocks.reservations = reactive({
    availabilityReservations: [],
    availabilityRangeKey: null,
    availabilityLoading: false,
    availabilityLoadingError: null,
    actionError: null,
    actionSuccess: null,
    loading: false,

    clearActionError: vi.fn(() => {
      mocks.reservations.actionError = null
    }),
    clearActionSuccess: vi.fn(() => {
      mocks.reservations.actionSuccess = null
    }),
    setActionError: vi.fn(message => {
      mocks.reservations.actionError = message
    }),
    fetchAvailabilityReservations: vi.fn(async ({ from }) => {
      mocks.reservations.availabilityRangeKey = from
      return true
    }),
    fetchReservationDetail: vi.fn().mockResolvedValue(null)
  })

  mocks.auth = reactive({
    user: {
      id: 7,
      rut: '12345678-5',
      isAdmin: false
    },
    loading: false,
    loadAuthUser: vi.fn().mockResolvedValue()
  })

  mocks.activities = reactive({
    activities: [],
    error: null,
    fetchActivities: vi.fn().mockResolvedValue()
  })

  mocks.policy = reactive({
    loading: false,
    error: null,
    policy: {
      reservableWindowDays: 14,
      openingMinute: 480,
      closingMinute: 1320,
      slotIntervalMinutes: 15,
      allowedDurations: [60],
      resourceIds: [1]
    },
    fetchCurrentPolicy: vi.fn().mockResolvedValue()
  })

  mocks.route = reactive({ query: {} })
  mocks.router = {
    replace: vi.fn().mockResolvedValue()
  }
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

const mountSection = async () => {
  wrapper = shallowMount(AvailabilitySection)
  await flushPromises()
  return wrapper
}

const selectTomorrow = async () => {
  wrapper.getComponent(CalendarToolbar).vm.$emit('next-day')
  await nextTick()
  await flushPromises()
}

const selectSlot = async resource => {
  wrapper.getComponent(ScheduleGrid).vm.$emit('slot-selected', {
    resource,
    hour: '10:00'
  })
  await nextTick()
}

describe('QA-002: AvailabilitySection', () => {
  it('renderiza disponibilidad y consulta el día', async () => {
    await mountSection()

    expect(wrapper.text()).toContain('Disponibilidad')
    expect(mocks.resources.fetchResources).toHaveBeenCalledOnce()
    expect(mocks.policy.fetchCurrentPolicy).toHaveBeenCalledOnce()
    expect(
      mocks.reservations.fetchAvailabilityReservations
    ).toHaveBeenCalledOnce()

    expect(wrapper.getComponent(ScheduleGrid).exists()).toBe(true)
  })

  it('presenta carga y recupera la vista', async () => {
    mocks.reservations.availabilityLoading = true

    await mountSection()

    expect(wrapper.find(
      '[aria-label="Cargando disponibilidad"]'
    ).exists()).toBe(true)

    mocks.reservations.availabilityLoading = false
    await nextTick()

    expect(wrapper.getComponent(ScheduleGrid).exists()).toBe(true)
  })

  it('mantiene error de disponibilidad y bloquea apertura', async () => {
    await mountSection()
    await selectTomorrow()

    mocks.reservations.availabilityLoadingError =
      'No se pudo consultar la disponibilidad.'

    await nextTick()

    expect(wrapper.get('.state-card.warning').text()).toContain(
      'No se pudo consultar la disponibilidad.'
    )

    await selectSlot(court)

    expect(mocks.reservations.actionError).toContain(
      'no se pudo validar la disponibilidad actual'
    )
    expect(
      wrapper.getComponent(ReservationForm).props('visible')
    ).toBe(false)
  })

  it('usuario normal sin RUT no abre el formulario', async () => {
    mocks.auth.user.rut = null

    await mountSection()
    await selectTomorrow()
    await selectSlot(court)

    expect(mocks.reservations.actionError).toContain(
      'Debes registrar tu RUT'
    )
    expect(
      wrapper.getComponent(ReservationForm).props('visible')
    ).toBe(false)
  })

  it('recurso informativo no abre el formulario', async () => {
    await mountSection()
    await selectTomorrow()
    await selectSlot(informative)

    expect(mocks.reservations.actionError).toContain(
      'no crear reservas particulares'
    )
    expect(
      wrapper.getComponent(ReservationForm).props('visible')
    ).toBe(false)
  })

  it('recurso elegible permite abrir el formulario', async () => {
    await mountSection()
    await selectTomorrow()
    await selectSlot(court)

    const form = wrapper.getComponent(ReservationForm)

    expect(form.props('visible')).toBe(true)
    expect(form.props('slot')).toMatchObject({
      resource: court,
      hour: '10:00'
    })
    expect(mocks.reservations.actionError).toBeNull()
  })
})
