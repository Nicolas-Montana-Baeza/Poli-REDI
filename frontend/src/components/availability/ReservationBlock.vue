<script setup>
import { computed, ref } from 'vue'
import {
  formatReservationTimeRange,
  getReservationStartMinutes
} from '@/utils/reservationTime'
import { focusReservationBlock } from '@/utils/reservationFocus'
import { getAvailabilityCategory } from '@/utils/reservationUx'

const props = defineProps({
  publicMode: {
    type: Boolean,
    default: false
  },
  reservation: {
    type: Object,
    required: true
  },

  startHour: {
    type: Number,
    default: 8
  },

  endHour: {
    type: Number,
    default: 22
  },

  pixelsPerMinute: {
    type: Number,
    default: 1
  },

  topOffset: {
    type: Number,
    default: 0
  }
})

const emit = defineEmits([
  'select'
])

const blockElement = ref(null)

const focusAndScroll = () => {
  return focusReservationBlock(blockElement.value)
}

defineExpose({ focusAndScroll })

const startMinutes = computed(() => {
  const minutesFromMidnight =
    getReservationStartMinutes(
      props.reservation.startTime
    )

  if (minutesFromMidnight === null) {
    return 0
  }

  return minutesFromMidnight -
    props.startHour * 60
})

const duration = computed(() => {
  return props.reservation.durationMinutes || 60
})

const visibleBounds = computed(() => {
  const start = getReservationStartMinutes(props.reservation.startTime)
  if (start === null) return null

  return {
    start: Math.max(start, props.startHour * 60),
    end: Math.min(start + duration.value, props.endHour * 60)
  }
})

const blockStyle = computed(() => {
  if (props.publicMode && visibleBounds.value) {
    const bounds = visibleBounds.value
    return {
      top: `${props.topOffset +
        (bounds.start - props.startHour * 60) * props.pixelsPerMinute}px`,
      height: `${Math.max(0, bounds.end - bounds.start) *
        props.pixelsPerMinute}px`
    }
  }

  return {
    top: `${props.topOffset + startMinutes.value * props.pixelsPerMinute}px`,
    height: `${duration.value * props.pixelsPerMinute}px`
  }
})

const reservationTitle = computed(() => {
  return props.publicMode
    ? props.reservation.label || 'Ocupación'
    : props.reservation.title || 'Reserva'
})

const reservationTime = computed(() => {
  return formatReservationTimeRange(
    props.reservation.startTime,
    duration.value
  )
})

const isCompact = computed(() => {
  if (props.publicMode && visibleBounds.value) {
    return visibleBounds.value.end - visibleBounds.value.start < 60
  }
  return duration.value < 60
})

const availabilityCategory = computed(() =>
  getAvailabilityCategory(props.reservation)
)

const statusClass = computed(() => {
  if (props.publicMode) {
    if (props.reservation.kind === 'blocked') return 'blocked'
    if (props.reservation.kind === 'institutional') return 'scheduled'
    return 'confirmed'
  }

  if (availabilityCategory.value === 'maintenance') {
    return 'maintenance'
  }

  if (availabilityCategory.value === 'blocked') {
    return 'blocked'
  }

  if (availabilityCategory.value === 'institutional') {
    return (
      props.reservation.isWorkshop ||
      props.reservation.activityType === 'WORKSHOP'
    ) ? 'workshop' : 'scheduled'
  }

  if (props.reservation.status === 'PENDING') {
    return 'pending'
  }

  if (props.reservation.status === 'CANCELLED') {
    return 'cancelled'
  }

  if (props.reservation.type === 'priority') {
    return 'priority'
  }

  return 'confirmed'
})

const blockActionLabel = computed(() => {
  if (props.publicMode) return 'Consultar ocupación'

  switch (availabilityCategory.value) {
    case 'maintenance':
      return 'Ver mantención'
    case 'blocked':
      return 'Ver bloqueo'
    case 'institutional':
      return 'Ver actividad institucional'
    default:
      return props.reservation.status === 'PENDING'
        ? 'Ver reserva pendiente'
        : 'Ver reserva'
  }
})
</script>

<template>
  <button
    ref="blockElement"
    class="reservation-block"
    type="button"
    :class="[
      statusClass,
      { compact: isCompact }
    ]"
    :style="blockStyle"
    :aria-label="`${blockActionLabel} ${reservationTitle}`"
    @click.stop="emit('select', reservation)"
  >
    <strong>
      {{ reservationTitle }}
    </strong>

    <span>
      {{ reservationTime }}
    </span>
  </button>
</template>

<style scoped>
.reservation-block {
  position: absolute;

  left: 10px;
  right: 10px;

  border-radius: var(--radius-md);

  padding: 9px 11px;

  display: flex;
  flex-direction: column;
  gap: 4px;

  overflow: hidden;

  z-index: 3;

  box-shadow: 0 8px 16px rgba(37, 99, 235, 0.14);

  border: 1px solid transparent;

  text-align: left;
  cursor: pointer;
}

.reservation-block:focus-visible {
  outline: 3px solid rgba(37,99,235,0.35);
  outline-offset: 2px;
}

.reservation-block.compact {
  justify-content: center;

  gap: 2px;

  padding: 5px 9px;
}

.reservation-block strong {
  font-size: 13px;
  font-weight: 800;

  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.reservation-block.compact strong {
  font-size: 12px;

  line-height: 1.15;
}

.reservation-block span {
  font-size: 12px;
  font-weight: 600;

  opacity: 0.9;
}

.reservation-block.compact span {
  font-size: 11px;

  line-height: 1.15;
}

/* STATUS */
.confirmed {
  background: #d8e8ff;

  color: #1e4fb8;

  border-color: #a9c9ff;
}

.pending {
  background: #fef3c7;

  color: #b45309;

  border-color: #fde68a;
}

.priority {
  background: #ffedd5;

  color: #c2410c;

  border-color: #fed7aa;
}

.workshop {
  background: #fff3e6;

  color: #c2410c;

  border-color: #fdba74;
}

.scheduled {
  background: #ffedd5;

  color: #c2410c;

  border-color: #fb923c;
}

.blocked {
  background: #fee2e2;
  color: #991b1b;
  border-color: #fca5a5;
}

.maintenance {
  background: #fef3c7;
  color: #92400e;
  border-color: #fcd34d;
}

.cancelled {
  background: #e2e8f0;

  color: #64748b;

  border-color: #cbd5e1;

  opacity: 0.7;
}
</style>
