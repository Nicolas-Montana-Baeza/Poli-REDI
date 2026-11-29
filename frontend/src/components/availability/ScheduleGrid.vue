<script setup>
import ResourceTimeline from './ResourceTimeline.vue'
import { availabilityLegend } from '@/utils/reservationUx'
import { getReservationDateKey } from '@/utils/reservationTime'
import {
  RESERVATION_CLOSING_HOUR,
  RESERVATION_OPENING_HOUR
} from '@/utils/reservationRules'

const props = defineProps({
  publicMode: {
    type: Boolean,
    default: false
  },
  resources: {
    type: Array,
    default: () => []
  },

  reservations: {
    type: Array,
    default: () => []
  },

  selectedDate: {
    type: String,
    default: ''
  },

  startHour: {
    type: Number,
    default: RESERVATION_OPENING_HOUR
  },

  endHour: {
    type: Number,
    default: RESERVATION_CLOSING_HOUR
  },

  pixelsPerMinute: {
    type: Number,
    default: 1
  },

  currentUserId: {
    type: Number,
    default: 0
  },

  slotIntervalMinutes: {
    type: Number,
    default: 15
  },

  focusReservationId: {
    type: [Number, String],
    default: null
  }
})

const emit = defineEmits([
  'slot-selected',
  'reservation-selected',
  'reservation-focused'
])

/* DATE FILTER */
const getDateFromReservation = (reservation) => {
  return getReservationDateKey(reservation.startTime)
}

const filteredReservations = (resourceId) => {
  return props.reservations.filter((reservation) => {
    const sameResource =
      Number(reservation.resourceId) === Number(resourceId)

    const notCancelled =
      reservation.status !== 'CANCELLED'

    const sameDate =
      !props.selectedDate ||
      getDateFromReservation(reservation) === props.selectedDate

    return sameResource && notCancelled && sameDate
  })
}

/* SLOT SELECT */
const handleSlotSelected = (slot) => {
  emit('slot-selected', slot)
}

const handleReservationSelected = (reservation) => {
  emit('reservation-selected', reservation)
}

const handleReservationFocused = (reservationId) => {
  emit('reservation-focused', reservationId)
}
</script>

<template>
  <section class="schedule-section">

    <!-- HEADER -->
    <div class="section-header">

      <div>

        <h2>
          {{ publicMode ? 'Cronograma informativo' : 'Disponibilidad' }}
        </h2>

        <p>
          {{ publicMode
            ? 'Selecciona una ocupación para consultar sus horarios.'
            : 'Selecciona cualquier punto de la línea de tiempo para crear una reserva.' }}
        </p>

      </div>

    </div>

    <!-- UX-001: leyenda de estados -->
    <div
      v-if="!publicMode"
      class="availability-legend"
      role="group"
      aria-label="Leyenda de disponibilidad"
    >
      <span
        v-for="item in availabilityLegend"
        :key="item.key"
        class="legend-item"
      >
        <span
          class="legend-swatch"
          :class="`legend-${item.key}`"
          aria-hidden="true"
        />
        {{ item.label }}
      </span>
    </div>

    <div
      v-if="publicMode"
      class="availability-legend"
      aria-label="Tipos de ocupación"
    >
      <span class="legend-item">
        <span class="legend-swatch legend-reserved" />
        Reserva particular
      </span>
      <span class="legend-item">
        <span class="legend-swatch legend-institutional" />
        Actividad institucional
      </span>
      <span class="legend-item">
        <span class="legend-swatch legend-blocked" />
        No disponible
      </span>
    </div>

    <p
      v-if="resources.length > 1 && !publicMode"
      class="mobile-focus-hint"
    >
      En móvil, utiliza el filtro Recurso para ver
      una instalación a la vez.
    </p>

    <!-- EMPTY -->
    <div
      v-if="resources.length === 0"
      class="empty"
    >
      No hay recursos disponibles.
    </div>

    <!-- TIMELINES -->
    <div
      v-else
      class="timelines-wrapper"
      :class="{ 'single-resource': resources.length === 1 }"
    >

      <ResourceTimeline
        v-for="resource in resources"
        :key="resource.id"

        :resource="resource"
        :public-mode="publicMode"

        :reservations="
          filteredReservations(resource.id)
        "

        :all-reservations="reservations"

        :current-user-id="currentUserId"

        :slot-interval-minutes="slotIntervalMinutes"

        :start-hour="startHour"

        :end-hour="endHour"

        :selected-date="selectedDate"

        :pixels-per-minute="pixelsPerMinute"

        :focus-reservation-id="focusReservationId"

        @slot-selected="
          handleSlotSelected
        "

        @reservation-selected="
          handleReservationSelected
        "

        @reservation-focused="
          handleReservationFocused
        "
      />

    </div>

  </section>
</template>

<style scoped>
.schedule-section {
  display: flex;
  flex-direction: column;

  gap: 20px;
}

/* HEADER */
.section-header h2 {
  margin: 0;

  font-size: 24px;
  font-weight: 800;

  color: var(--color-text);
}

.section-header p {
  margin-top: 4px;

  font-size: 14px;

  color: var(--color-text-muted);
}

/* EMPTY */
.empty {
  background: var(--color-surface);

  border-radius: var(--radius-lg);

  padding: var(--space-5);

  border: 1px dashed var(--color-border);

  color: #64748b;

  font-weight: 600;
}

/* WRAPPER */
.timelines-wrapper {
  display: flex;

  gap: var(--space-4);

  overflow-x: auto;

  padding: 2px 2px 12px;

  scroll-behavior: smooth;
}

/* SCROLLBAR */
.timelines-wrapper::-webkit-scrollbar {
  height: 8px;
}

.timelines-wrapper::-webkit-scrollbar-thumb {
  background: #b9c7da;

  border-radius: 999px;
}

/* MOBILE */
@media (max-width: 768px) {
  .timelines-wrapper {
    gap: 16px;
  }
}

/* UX-001: leyenda alineada con los bloques reales */
.availability-legend {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 16px;
  align-items: center;
  padding: 12px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-surface);
}

.legend-item {
  display: inline-flex;
  gap: 7px;
  align-items: center;
  font-size: 13px;
  color: var(--color-text);
  font-weight: 600;
}

.legend-swatch {
  display: inline-block;
  flex: 0 0 13px;
  width: 13px;
  height: 13px;
  border: 1px solid transparent;
  border-radius: 4px;
}

.legend-available {
  background: #dcfce7;
  border-color: #86efac;
}

.legend-reserved {
  background: #d8e8ff;
  border-color: #a9c9ff;
}

.legend-blocked {
  background: #fee2e2;
  border-color: #fca5a5;
}

.legend-maintenance {
  background: #fef3c7;
  border-color: #fcd34d;
}

.legend-institutional {
  background: #ffedd5;
  border-color: #fb923c;
}

.mobile-focus-hint {
  display: none;
}

@media (max-width: 768px) {
  .schedule-section {
    min-width: 0;
    width: 100%;
  }

  .mobile-focus-hint {
    display: block;
    margin: 0;
    font-size: 13px;
    color: var(--color-text-muted);
  }

  .timelines-wrapper.single-resource {
    gap: 0;
    min-width: 0;
    width: 100%;
    overflow-x: visible;
    padding-inline: 0;
  }

  .timelines-wrapper.single-resource :deep(.resource-timeline) {
    flex: 1 1 0%;
    width: 100%;
    min-width: 0;
    max-width: 100%;
  }
}

</style>
