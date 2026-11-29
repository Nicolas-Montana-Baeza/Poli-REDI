<script setup>
import { ref } from 'vue'
import { computed, nextTick, watch } from 'vue'

import ReservationBlock from './ReservationBlock.vue'
import {
  getBusinessDateKey,
  getReservationStartMinutes as getReservationStartMinutesFromTime,
  parseReservationDateTime
} from '@/utils/reservationTime'
import {
  RESERVATION_CLOSING_HOUR,
  RESERVATION_OPENING_HOUR,
  snapToReservationSlot
} from '@/utils/reservationRules'
import { hasReservationConflict } from '@/utils/availabilityRules'

const props = defineProps({
  publicMode: {
    type: Boolean,
    default: false
  },
  resource: {
    type: Object,
    required: true
  },

  reservations: {
    type: Array,
    default: () => []
  },

  allReservations: {
    type: Array,
    default: () => []
  },

  currentUserId: {
    type: Number,
    default: 0
  },

  slotIntervalMinutes: {
    type: Number,
    default: 15
  },

  startHour: {
    type: Number,
    default: RESERVATION_OPENING_HOUR
  },

  endHour: {
    type: Number,
    default: RESERVATION_CLOSING_HOUR
  },

  selectedDate: {
    type: String,
    default: ''
  },

  pixelsPerMinute: {
    type: Number,
    default: 1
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

const reservationBlockRefs = new Map()

const setReservationBlockRef = (reservationId, component) => {
  const key = String(reservationId)

  if (component) {
    reservationBlockRefs.set(key, component)
    return
  }

  reservationBlockRefs.delete(key)
}

const timelineTopPadding = 18
const timelineBottomPadding = 24

const now = computed(() => new Date())

const isToday = computed(() => {
  return props.selectedDate === getBusinessDateKey(now.value)
})

const currentMinuteOfDay = computed(() => {
  return getReservationStartMinutesFromTime(now.value)
})

const pastOverlayHeight = computed(() => {
  if (!isToday.value) {
    return 0
  }

  const startMinute =
    props.startHour * 60

  const endMinute =
    props.endHour * 60

  const clampedMinute =
    Math.min(
      Math.max(currentMinuteOfDay.value, startMinute),
      endMinute
    )

  return (
    timelineTopPadding +
    (clampedMinute - startMinute) *
    props.pixelsPerMinute
  )
})

const nowLineTop = computed(() => {
  if (
    !isToday.value ||
    currentMinuteOfDay.value < props.startHour * 60 ||
    currentMinuteOfDay.value > props.endHour * 60
  ) {
    return null
  }

  return (
    timelineTopPadding +
    (currentMinuteOfDay.value - props.startHour * 60) *
    props.pixelsPerMinute
  )
})

const isPastMinute = (minuteOfDay) => {
  return (
    isToday.value &&
    minuteOfDay <= currentMinuteOfDay.value
  )
}

const isOpenUse = computed(() => {
  return props.resource.reservationMode === 'OPEN_USE'
})

/* HEIGHT */
const totalMinutes = computed(() => {
  return (
    props.endHour - props.startHour
  ) * 60
})

const timelineHeight = computed(() => {
  return `${
    totalMinutes.value * props.pixelsPerMinute +
    timelineTopPadding +
    timelineBottomPadding
  }px`
})

/* HOUR LINES */
const hourLines = computed(() => {
  const lines = []

  for (
    let hour = props.startHour;
    hour <= props.endHour;
    hour++
  ) {
    lines.push({
      hour,
      label: `${String(hour).padStart(2, '0')}:00`,
      top:
        timelineTopPadding +
        (hour - props.startHour) *
        60 *
        props.pixelsPerMinute
    })
  }

  return lines
})

/* RESERVATIONS */
const resourceReservations = computed(() => {
  return props.reservations.filter(
    reservation =>
      Number(reservation.resourceId) === Number(props.resource.id) &&
      reservation.status !== 'CANCELLED'
  )
})

const occupancyStatus = computed(() => {
  if (props.resource.status !== 'available') return props.resource.status
  const opening = props.startHour * 60
  const closing = props.endHour * 60
  const periods = resourceReservations.value
    .map(item => {
      const start = getReservationStartMinutesFromTime(item.startTime)
      if (!Number.isFinite(start)) return null
      return [Math.max(opening, start),
        Math.min(closing, start + Number(item.durationMinutes || 0))]
    })
    .filter(range => range && range[1] > range[0])
    .sort((a,b) => a[0] - b[0])
  if (!periods.length) return 'available'
  let coveredUntil = opening
  for (const [start, end] of periods) {
    if (start > coveredUntil) return 'partially-busy'
    coveredUntil = Math.max(coveredUntil, end)
    if (coveredUntil >= closing) return 'busy'
  }
  return 'partially-busy'
})

watch(
  () => props.focusReservationId,
  async (reservationId) => {
    if (reservationId === null || reservationId === undefined) {
      return
    }

    const reservation = resourceReservations.value.find(
      item => String(item.id) === String(reservationId)
    )

    if (!reservation) {
      return
    }

    await nextTick()

    const block = reservationBlockRefs.get(String(reservation.id))

    if (block?.focusAndScroll?.()) {
      emit('reservation-focused', reservationId)
    }
  },
  { flush: 'post' }
)

/* HELPERS */
const getReservationStartMinutes = (reservation) => {
  return getReservationStartMinutesFromTime(
    reservation.startTime
  )
}

const isMinuteReserved = (minuteOfDay) => {
  const hour = formatMinuteToHour(minuteOfDay)
  const start = parseReservationDateTime(
    `${props.selectedDate}T${hour}:00`
  )
  const end = new Date(
    start.getTime() + props.slotIntervalMinutes * 60000
  )

  return hasReservationConflict({
    items: props.allReservations,
    resource: props.resource,
    userId: props.currentUserId,
    start,
    end
  })
}

const formatMinuteToHour = (minuteOfDay) => {
  const hour =
    Math.floor(minuteOfDay / 60)

  const minutes =
    minuteOfDay % 60

  return `${String(hour).padStart(2, '0')}:${String(minutes).padStart(2, '0')}`
}

const heatmapSegments = computed(() => {
  if (!isOpenUse.value) {
    return []
  }

  const segmentMinutes = props.slotIntervalMinutes
  const segments = []
  const startMinute = props.startHour * 60
  const endMinute = props.endHour * 60

  for (
    let minute = startMinute;
    minute < endMinute;
    minute += segmentMinutes
  ) {
    const segmentEnd = Math.min(
      minute + segmentMinutes,
      endMinute
    )

    const count = resourceReservations.value.filter((reservation) => {
      const reservationStart =
        getReservationStartMinutes(reservation)

      if (reservationStart === null) {
        return false
      }

      const reservationEnd =
        reservationStart + Number(reservation.durationMinutes || 60)

      return reservationStart < segmentEnd && reservationEnd > minute
    }).length

    segments.push({
      minute,
      count,
      top:
        timelineTopPadding +
        (minute - startMinute) *
        props.pixelsPerMinute,
      height:
        (segmentEnd - minute) *
        props.pixelsPerMinute
    })
  }

  return segments
})

const heatmapClass = (count) => {
  if (count >= 4) {
    return 'high'
  }

  if (count >= 2) {
    return 'medium'
  }

  if (count === 1) {
    return 'low'
  }

  return 'empty'
}

const handleReservationSelected = (reservation) => {
  emit('reservation-selected', reservation)
}

/* CLICK TO SELECT TIME */
const handleTimelineClick = (event) => {
  if (props.publicMode || props.resource.bookingEnabled === false) {
    return
  }

  const rect =
    event.currentTarget.getBoundingClientRect()

  const y =
    event.clientY - rect.top - timelineTopPadding

  const minutesFromStart = snapToReservationSlot(
    y / props.pixelsPerMinute,
    props.slotIntervalMinutes
  )

  const minuteOfDay =
    props.startHour * 60 +
    minutesFromStart

  const isOutsideRange =
    minuteOfDay < props.startHour * 60 ||
    minuteOfDay >= props.endHour * 60

  if (isOutsideRange) {
    return
  }

  if (isPastMinute(minuteOfDay)) {
    return
  }

  if (isMinuteReserved(minuteOfDay)) {
    return
  }

  emit('slot-selected', {
    resource: props.resource,
    hour: formatMinuteToHour(minuteOfDay)
  })
}

/* BACK-020: alternativa nativa para navegación por teclado */
const keyboardHour = ref(
  formatMinuteToHour(props.startHour * 60)
)
const keyboardError = ref('')

const handleKeyboardSelect = () => {
  if (props.publicMode) return
  keyboardError.value = ''

  if (props.resource.bookingEnabled === false) {
    return
  }

  const match = String(keyboardHour.value || '')
    .match(/^([01]\d|2[0-3]):([0-5]\d)$/)

  if (!match) {
    keyboardError.value = 'Selecciona una hora válida dentro de la jornada.'
    return
  }

  const minuteOfDay =
    Number(match[1]) * 60 + Number(match[2])

  const firstMinute = props.startHour * 60
  const lastMinute = props.endHour * 60
  const interval = Number(props.slotIntervalMinutes)

  if (
    !Number.isFinite(interval) ||
    interval <= 0 ||
    minuteOfDay < firstMinute ||
    minuteOfDay >= lastMinute ||
    (minuteOfDay - firstMinute) % interval !== 0
  ) {
    keyboardError.value =
      'Selecciona un horario dentro de la jornada y sus intervalos.'
    return
  }

  if (
    isPastMinute(minuteOfDay) ||
    isMinuteReserved(minuteOfDay)
  ) {
    keyboardError.value =
      'El horario seleccionado no está disponible.'
    return
  }

  emit('slot-selected', {
    resource: props.resource,
    hour: formatMinuteToHour(minuteOfDay)
  })
}

const statusLabel = (status) => {
  switch (status) {
    case 'available':
      return 'Disponible'

    case 'busy':
      return 'Ocupado todo el día'

    case 'partially-busy':
      return 'Con ocupación'

    case 'maintenance':
      return 'Mantención'

    default:
      return 'Disponible'
  }
}

const modeLabel = (mode) => {
  switch (mode) {
    case 'ADMIN_ONLY':
      return 'Solo administrador'

    case 'INFORMATIVE':
      return 'Informativo'

    case 'OPEN_USE':
      return 'Uso libre'

    default:
      return 'Reservable'
  }
}
</script>

<template>
  <div class="resource-timeline">

    <!-- HEADER -->
    <div class="resource-header">

      <div>

        <h3>
          {{ resource.name }}
        </h3>

        <p>
          {{ resource.type }}
        </p>

      </div>

      <span
        v-if="publicMode"
        class="resource-status partially-busy"
      >Programación pública</span>
      <span
        v-else
        class="resource-status"
        :class="occupancyStatus"
      >
        {{ statusLabel(occupancyStatus) }}
      </span>

    </div>

    <!-- MODE -->
    <div
      v-if="!publicMode && resource.reservationMode"
      class="mode"
    >
      Modo:
      <strong>
        {{ modeLabel(resource.reservationMode) }}
      </strong>
    </div>

    <!-- TIMELINE -->
    <p
      v-if="!publicMode && resource.bookingEnabled === false"
      class="booking-reason"
      role="status"
    >
      {{ resource.bookingReason || 'No disponible' }}
    </p>

    <details
      v-if="!publicMode && resource.bookingEnabled !== false"
      class="keyboard-booking"
    >
      <summary>Elegir horario con teclado</summary>

      <div class="keyboard-booking-controls">
        <label :for="`keyboard-hour-${resource.id}`">
          Hora de inicio
        </label>

        <input
          :id="`keyboard-hour-${resource.id}`"
          v-model="keyboardHour"
          class="keyboard-hour"
          type="time"
          :min="formatMinuteToHour(startHour * 60)"
          :max="formatMinuteToHour(
            endHour * 60 - slotIntervalMinutes
          )"
          :step="slotIntervalMinutes * 60"
          @change="keyboardError = ''"
        />

        <button
          type="button"
          @click="handleKeyboardSelect"
        >
          Seleccionar horario
        </button>
      </div>

      <p
        v-if="keyboardError"
        class="keyboard-booking-error"
        role="alert"
      >
        {{ keyboardError }}
      </p>
    </details>

    <div
      class="timeline"
      role="group"
      :class="{
        'booking-disabled': !publicMode && resource.bookingEnabled === false,
        'public-readonly': publicMode
      }"
      :aria-disabled="!publicMode && resource.bookingEnabled === false"
      :aria-label="!publicMode && resource.bookingEnabled === false
        ? `${resource.name}: ${resource.bookingReason || 'No disponible'}`
        : `Horarios de ${resource.name}`"
      :style="{ height: timelineHeight }"
      @click="handleTimelineClick"
    >

      <div
        v-if="!publicMode && pastOverlayHeight > timelineTopPadding"
        class="past-overlay"
        :style="{ height: `${pastOverlayHeight}px` }"
      />

      <div
        v-if="nowLineTop !== null"
        class="now-line"
        :style="{ top: `${nowLineTop}px` }"
      >
        <span>
          Ahora
        </span>
      </div>

      <!-- HOUR LINES -->
      <div
        v-for="line in hourLines"
        :key="line.label"
        class="hour-line"
        :style="{ top: `${line.top}px` }"
      >
        <span>
          {{ line.label }}
        </span>
      </div>

      <!-- RESERVATIONS -->
      <ReservationBlock
        v-for="reservation in resourceReservations"
        :key="reservation.availabilityKey || reservation.id"
        :reservation="reservation"
        :public-mode="publicMode"
        :start-hour="startHour"
        :pixels-per-minute="pixelsPerMinute"
        :top-offset="timelineTopPadding"
        :end-hour="endHour"
        :ref="component => setReservationBlockRef(reservation.id, component)"
        @select="handleReservationSelected"
      />
     
    </div>

  </div>
</template>

<style scoped>
.resource-timeline {
  min-width: 300px;

  background: var(--color-surface);

  border-radius: var(--radius-xl);

  border: 1px solid var(--color-border);

  overflow: hidden;

  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.05);

  display: flex;
  flex-direction: column;
}

/* HEADER */
.resource-header {
  padding: var(--space-4);

  display: flex;
  align-items: flex-start;
  justify-content: space-between;

  gap: 12px;

  border-bottom: 1px solid var(--color-border-soft);
}

.resource-header h3 {
  margin: 0;

  font-size: 17px;
  font-weight: 800;

  color: var(--color-text);
}

.resource-header p {
  margin-top: 4px;

  font-size: 13px;

  color: var(--color-text-muted);
}

/* STATUS */
.resource-status {
  padding: 6px 10px;

  border-radius: 999px;

  font-size: 12px;
  font-weight: 700;

  white-space: nowrap;
}

.available {
  background: #dcfce7;
  color: #15803d;
}

.busy {
  background: #fee2e2;
  color: #dc2626;
}

.partially-busy {
  background: #ffedd5;
  color: #c2410c;
}

.maintenance {
  background: #fef3c7;
  color: #b45309;
}

/* MODE */
.mode {
  margin: 12px 16px 0;

  padding: 8px 10px;

  border-radius: var(--radius-md);

  background: var(--color-surface-muted);

  color: var(--color-text-muted);

  font-size: 13px;
}

.mode strong {
  color: var(--color-text);
}

/* TIMELINE */
.timeline {
  position: relative;

  margin: var(--space-4);

  background: #ffffff;

  border-radius: var(--radius-lg);

  border: 1px solid var(--color-border);

  cursor: crosshair;

  overflow: hidden;
}

.past-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  z-index: 2;
  border-bottom: 1px solid rgba(100, 116, 139, 0.28);
  background:
    repeating-linear-gradient(
      -45deg,
      rgba(148, 163, 184, 0.16),
      rgba(148, 163, 184, 0.16) 7px,
      rgba(226, 232, 240, 0.28) 7px,
      rgba(226, 232, 240, 0.28) 14px
  );
  pointer-events: none;
}

.now-line {
  position: absolute;
  left: 0;
  right: 0;
  z-index: 4;
  height: 2px;
  background: #f97316;
  pointer-events: none;
}

.now-line::before {
  content: "";
  position: absolute;
  top: -4px;
  left: 10px;
  width: 10px;
  height: 10px;
  border-radius: var(--radius-pill);
  background: #f97316;
}

.now-line span {
  position: absolute;
  top: -13px;
  right: 10px;
  padding: 3px 7px;
  border-radius: var(--radius-pill);
  background: #f97316;
  color: #ffffff;
  font-size: 10px;
  font-weight: 900;
  letter-spacing: 0;
}

/* HOUR LINE */
.hour-line {
  position: absolute;

  left: 0;
  right: 0;

  height: 1px;

  background: var(--color-border-soft);

  z-index: 3;
}

.hour-line span {
  position: absolute;

  top: -9px;
  left: 10px;

  background: #ffffff;

  padding: 0 6px;

  font-size: 11px;
  font-weight: 700;

  color: var(--color-text-soft);
}

.heatmap-layer {
  position: absolute;
  inset: 0;
  z-index: 1;
  pointer-events: none;
}

.heatmap-segment {
  position: absolute;
  left: 0;
  right: 0;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding-right: 10px;
  border-bottom: 1px solid rgba(148, 163, 184, 0.16);
}

.heatmap-segment.empty {
  background: rgba(22, 163, 74, 0.04);
}

.heatmap-segment.low {
  background: rgba(34, 197, 94, 0.16);
}

.heatmap-segment.medium {
  background: rgba(249, 115, 22, 0.18);
}

.heatmap-segment.high {
  background: rgba(239, 68, 68, 0.2);
}

.heatmap-segment span {
  min-width: 20px;
  height: 20px;
  border-radius: var(--radius-pill);
  background: rgba(255, 255, 255, 0.84);
  color: var(--color-text);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  font-weight: 900;
}

/* MOBILE */
@media (max-width: 768px) {
  .resource-timeline {
    min-width: 85vw;
  }
}
.timeline.public-readonly {
  cursor: default;
}

.timeline.booking-disabled {
  cursor: not-allowed;
  background-color: #f8fafc;
}

.booking-reason {
  margin: 8px 0;
  color: #9a3412;
  font-size: 13px;
  font-weight: 600;
}

.keyboard-booking {
  margin: 10px 0;
  padding: 10px 12px;
  border: 1px solid #cbd5e1;
  border-radius: 10px;
}

.keyboard-booking summary {
  cursor: pointer;
  font-weight: 600;
}

.keyboard-booking-controls {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  margin-top: 12px;
}

.keyboard-booking input,
.keyboard-booking button {
  min-height: 40px;
  padding: 8px;
  font: inherit;
}

.keyboard-booking :focus-visible {
  outline: 3px solid #2563eb;
  outline-offset: 3px;
}

.keyboard-booking-error {
  color: #9a3412;
  font-weight: 600;
}

</style>
