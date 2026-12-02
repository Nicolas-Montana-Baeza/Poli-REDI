<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import ScheduleGrid from '@/components/availability/ScheduleGrid.vue'
import { fetchPublicSchedule } from '@/services/publicSchedule.service'
import { getBusinessDateKey } from '@/utils/businessTime'
import {
  formatReservationTimeRange,
  getReservationStartMinutes
} from '@/utils/reservationTime'

const shiftDate = (value, days) => {
  const date = new Date(`${value}T12:00:00Z`)
  date.setUTCDate(date.getUTCDate() + days)
  return date.toISOString().slice(0, 10)
}

const today = ref(getBusinessDateKey())
const selectedDate = ref(today.value)
const minDate = computed(() => shiftDate(today.value, -7))
const maxDate = computed(() => shiftDate(today.value, 7))

const now = ref(new Date())
const schedule = ref({ date: '', entries: [] })
const loading = ref(true)
const error = ref('')
const resourceFilter = ref('')
const selectedEntry = ref(null)

const tvMode = ref(false)
const tvPageIndex = ref(0)
const tvColumns = ref(3)
const zoom = ref(1)
const pauseUntil = ref(0)
let rotationTimer = null

const pauseRotation = () => {
  pauseUntil.value = Date.now() + 45000
}

let controller = null
let refreshTimer = null

const dateLabel = computed(() =>
  new Intl.DateTimeFormat('es-CL', {
    timeZone: 'UTC',
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric'
  }).format(new Date(`${selectedDate.value}T12:00:00Z`))
)

const clockLabel = computed(() =>
  new Intl.DateTimeFormat('es-CL', {
    timeZone: 'America/Santiago',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false
  }).format(now.value)
)

// Proyección explícita: no transferir datos personales al calendario.
const entries = computed(() =>
  (Array.isArray(schedule.value.entries) ? schedule.value.entries : [])
    .map((item, index) => {
      const minute = getReservationStartMinutes(item.startTime)
      const duration = Number(item.durationMinutes)
      const resourceId = Number(item.resourceId)

      if (!Number.isInteger(resourceId) || resourceId <= 0 ||
          !Number.isFinite(minute) ||
          !Number.isFinite(duration) || duration <= 0 ||
          typeof item.resourceName !== 'string' ||
          !item.resourceName.trim()) return null

      const kind = ['reservation', 'institutional', 'blocked']
        .includes(item.kind) ? item.kind : 'reservation'

      const label = kind === 'blocked'
        ? 'No disponible'
        : kind === 'institutional'
          ? item.label === 'Taller deportivo'
            ? 'Taller deportivo'
            : 'Actividad institucional'
          : 'Reserva particular'

      return {
        id: `public-${index}`,
        resourceId,
        resourceName: item.resourceName,
        startTime: item.startTime,
        durationMinutes: duration,
        kind,
        label,
        status: 'CONFIRMED'
      }
    })
    .filter(Boolean)
)

const resources = computed(() =>
  (Array.isArray(schedule.value.resources)
    ? schedule.value.resources : [])
    .filter(item =>
      Number.isInteger(item.resourceId) &&
      item.resourceId > 0 &&
      typeof item.resourceName === 'string' &&
      item.resourceName.trim())
    .map(item => ({
      id: item.resourceId,
      name: item.resourceName,
      type: 'Instalación deportiva',
      bookingEnabled: false,
      status: 'available'
    }))
    .sort((a, b) => a.name.localeCompare(b.name, 'es'))
)

const visibleResources = computed(() =>
  resourceFilter.value
    ? resources.value.filter(item =>
        String(item.id) === resourceFilter.value)
    : resources.value
)

const startHour = computed(() =>
  Math.max(0, Math.min(8, ...entries.value.map(item =>
    Math.floor(getReservationStartMinutes(item.startTime) / 60))))
)

const endHour = computed(() =>
  Math.min(24, Math.max(22, ...entries.value.map(item =>
    Math.ceil((
      getReservationStartMinutes(item.startTime) +
      item.durationMinutes
    ) / 60))))
)

const tvPages = computed(() => {
  const pages = []
  const resources = visibleResources.value

  for (let i = 0; i < resources.length; i += tvColumns.value) {
    const group = resources.slice(i, i + tvColumns.value)
    for (let hour = startHour.value; hour < endHour.value; hour += 4) {
      pages.push({
        resources: group,
        start: hour,
        end: Math.min(hour + 4, endHour.value)
      })
    }
  }
  return pages
})

const tvPage = computed(() =>
  tvPages.value[tvPageIndex.value] || tvPages.value[0] || null
)

const displayedResources = computed(() =>
  tvMode.value ? tvPage.value?.resources || [] : visibleResources.value
)

const displayedEntries = computed(() => {
  if (!tvMode.value || !tvPage.value) return entries.value

  const ids = new Set(displayedResources.value.map(item => item.id))
  const from = tvPage.value.start * 60
  const to = tvPage.value.end * 60

  return entries.value.filter(item => {
    const start = getReservationStartMinutes(item.startTime)
    return ids.has(item.resourceId) &&
      start < to && start + item.durationMinutes > from
  })
})

const displayStart = computed(() =>
  tvMode.value && tvPage.value ? tvPage.value.start : startHour.value
)
const displayEnd = computed(() =>
  tvMode.value && tvPage.value ? tvPage.value.end : endHour.value
)

const navigateTv = (direction) => {
  if (!tvPages.value.length) return
  tvPageIndex.value = (
    tvPageIndex.value + direction + tvPages.value.length
  ) % tvPages.value.length
  pauseRotation()
}

const toggleTv = () => {
  tvMode.value = !tvMode.value
  tvPageIndex.value = 0
  selectedEntry.value = null
  pauseUntil.value = Date.now() + 12000
}

const resizeTv = () => {
  tvColumns.value = window.innerWidth >= 1350
    ? 3 : window.innerWidth >= 850 ? 2 : 1
  tvPageIndex.value = 0
}

const enterFullscreen = () => {
  const result = document.documentElement.requestFullscreen?.()
  result?.catch?.(() => {})
}

watch(resourceFilter, () => {
  tvPageIndex.value = 0
  pauseRotation()
})

const loadSchedule = async () => {
  controller?.abort()
  controller = new AbortController()
  const signal = controller.signal

  loading.value = true
  schedule.value = { date: '', entries: [] }

  try {
    const date = selectedDate.value
    const result = await fetchPublicSchedule({
      signal,
      ...(date === today.value ? {} : { date })
    })

    if (signal.aborted) return
    if (result.date !== date) throw new Error('Fecha inesperada')

    schedule.value = result
    error.value = ''
  } catch (err) {
    if (signal.aborted) return

    error.value = [401, 404].includes(err?.status)
      ? 'Pantalla informativa no habilitada.'
      : 'No se pudo actualizar el cronograma.'
  } finally {
    if (!signal.aborted) loading.value = false
  }
}

const moveDate = (days) => {
  const next = shiftDate(selectedDate.value, days)
  if (next >= minDate.value && next <= maxDate.value) {
    selectedDate.value = next
  }
}

const openDetails = (entry) => {
  pauseRotation()
  selectedEntry.value = {
    resourceName: entry.resourceName,
    label: entry.label,
    startTime: entry.startTime,
    durationMinutes: entry.durationMinutes
  }
}

watch(selectedDate, (date) => {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(date) ||
      date < minDate.value || date > maxDate.value) {
    selectedDate.value = today.value
    return
  }

  selectedEntry.value = null
  resourceFilter.value = ''
  tvPageIndex.value = 0
  void loadSchedule()
})

onMounted(() => {
  resizeTv()
  window.addEventListener('resize', resizeTv)
  void loadSchedule()

  rotationTimer = setInterval(() => {
    if (
      tvMode.value &&
      !selectedEntry.value &&
      !document.hidden &&
      Date.now() >= pauseUntil.value &&
      tvPages.value.length > 1
    ) {
      tvPageIndex.value = (tvPageIndex.value + 1) % tvPages.value.length
    }
  }, 12000)

  refreshTimer = setInterval(() => {
    now.value = new Date()
    const newToday = getBusinessDateKey(now.value)

    if (newToday !== today.value) {
      if (selectedDate.value === today.value) {
        selectedDate.value = newToday
      }
      today.value = newToday
    }

    void loadSchedule()
  }, 60000)
})

onUnmounted(() => {
  window.removeEventListener('resize', resizeTv)
  if (rotationTimer) clearInterval(rotationTimer)
  if (refreshTimer) clearInterval(refreshTimer)
  controller?.abort()
})
</script>

<template>
  <main class="public-calendar">
    <header class="public-header">
      <div class="brand">
        <span class="brand-icon">P</span>
        <div>
          <strong>Poli-REDI</strong>
          <small>Polideportivo · Calendario informativo</small>
        </div>
      </div>

      <div class="header-actions">
        <div class="clock">
          <strong>{{ clockLabel }}</strong>
          <small>Hora de Santiago</small>
        </div>

        <a
          class="app-button primary login-link"
          href="/login?redirect=%2Favailability"
        >
          Iniciar sesión
        </a>
      </div>
    </header>

    <div class="calendar-content">
      <div class="page-heading">
        <h1>Calendario de ocupación</h1>
        <p>{{ dateLabel }}</p>
      </div>

      <div class="toolbar">
        <div class="date-controls">
          <button
            class="app-button secondary"
            type="button"
            aria-label="Día anterior"
            :disabled="selectedDate <= minDate"
            @click="moveDate(-1)"
          >‹</button>

          <input
            v-model="selectedDate"
            type="date"
            aria-label="Fecha del calendario"
            :min="minDate"
            :max="maxDate"
          />

          <button
            class="app-button secondary"
            type="button"
            aria-label="Día siguiente"
            :disabled="selectedDate >= maxDate"
            @click="moveDate(1)"
          >›</button>

          <button
            type="button"
            class="app-button primary"
            @click="selectedDate = today"
          >Hoy</button>
        </div>

        <label class="resource-filter">
          Instalación
          <select v-model="resourceFilter">
            <option value="">Todas las instalaciones</option>
            <option
              v-for="resource in resources"
              :key="resource.id"
              :value="String(resource.id)"
            >
              {{ resource.name }}
            </option>
          </select>
        </label>
      </div>

      <div class="tv-toolbar">
        <button
          type="button"
          class="app-button secondary"
          data-test="tv-toggle"
          @click="toggleTv"
        >
          {{ tvMode ? 'Volver a explorar' : 'Modo televisión' }}
        </button>
        <button
          type="button"
          class="app-button secondary"
          @click="enterFullscreen"
        >Pantalla completa</button>
        <button
          type="button"
          class="app-button secondary"
          aria-label="Reducir escala"
          :disabled="tvMode || zoom <= 0.7"
          @click="zoom = Math.max(0.7, zoom - 0.15)"
        >−</button>
        <span class="zoom-label">Escala {{ Math.round(zoom * 100) }}%</span>
        <button
          type="button"
          class="app-button secondary"
          aria-label="Ampliar escala"
          :disabled="tvMode || zoom >= 1.6"
          @click="zoom = Math.min(1.6, zoom + 0.15)"
        >+</button>
      </div>

      <div
        v-if="tvMode && !loading && !error && tvPage"
        class="tv-navigation"
        data-test="tv-navigation"
      >
        <span>
          Horario: {{ String(displayStart).padStart(2, '0') }}:00
          – {{ String(displayEnd).padStart(2, '0') }}:00
          · Página {{ tvPageIndex + 1 }} de {{ tvPages.length }}
        </span>
        <div class="tv-navigation-buttons">
          <button class="app-button secondary" type="button"
            @click="navigateTv(-1)">Anterior</button>
          <button class="app-button secondary" type="button"
            data-test="tv-next" @click="navigateTv(1)">Siguiente</button>
        </div>
      </div>

      <p v-if="loading" class="state-card" role="status">
        Cargando cronograma…
      </p>
      <p v-else-if="error" class="state-card error" role="status">
        {{ error }}
      </p>
      <p v-else-if="entries.length === 0" class="state-card">
        No hay ocupaciones programadas para este día.
      </p>
      <ScheduleGrid
        v-if="!loading && !error && resources.length > 0"
        public-mode
        :resources="displayedResources"
        :reservations="displayedEntries"
        :selected-date="selectedDate"
        :start-hour="displayStart"
        :end-hour="displayEnd"
        :pixels-per-minute="tvMode ? 1.35 : zoom"
        @reservation-selected="openDetails"
      />

      <footer class="footer">
        Información referencial. Los espacios sin ocupación registrada
        no garantizan disponibilidad para reservar.
      </footer>
    </div>

    <div
      v-if="selectedEntry"
      class="dialog-backdrop"
      @click.self="selectedEntry = null"
    >
      <section class="detail-dialog" role="dialog" aria-modal="true">
        <h2>Detalle de ocupación</h2>
        <p><strong>Instalación:</strong> {{ selectedEntry.resourceName }}</p>
        <p><strong>Tipo:</strong> {{ selectedEntry.label }}</p>
        <p>
          <strong>Horario:</strong>
          {{ formatReservationTimeRange(
            selectedEntry.startTime,
            selectedEntry.durationMinutes
          ) }}
        </p>
        <button
          type="button"
          class="app-button primary"
          @click="selectedEntry = null"
        >Cerrar</button>
      </section>
    </div>
  </main>
</template>

<style scoped>
.public-calendar { min-height: 100dvh; background: var(--color-bg); color: var(--color-text); }
.public-header { display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 18px; padding: 16px 28px; background: white; border-bottom: 1px solid var(--color-border); }
.brand, .header-actions, .date-controls, .toolbar { display: flex; align-items: center; gap: 12px; }
.brand-icon { display: grid; place-items: center; width: 48px; height: 48px; background: var(--color-primary); color: white; border-radius: var(--radius-lg); font-size: 24px; font-weight: 900; }
.brand strong, .brand small, .clock strong, .clock small { display: block; }
.brand strong { font-size: 22px; }
.brand small, .clock small { color: var(--color-text-muted); font-size: 12px; }
.clock { text-align: right; }
.clock strong { font-size: 26px; }
.login-link { text-decoration: none; }
.calendar-content { max-width: 1800px; margin: auto; padding: 26px; }
.page-heading { margin-bottom: 20px; }
.page-heading h1 { font-size: 29px; }
.page-heading p { margin-top: 6px; color: var(--color-text-muted); text-transform: capitalize; }
.toolbar { justify-content: space-between; flex-wrap: wrap; padding: 14px; margin-bottom: 22px; background: white; border: 1px solid var(--color-border); border-radius: var(--radius-lg); }
.date-controls input, .resource-filter select { min-height: 42px; padding: 8px; border: 1px solid var(--color-border); border-radius: var(--radius-md); }
.resource-filter { display: flex; align-items: center; gap: 8px; font-weight: 700; }
.footer { padding: 18px 0; margin-top: 20px; color: var(--color-text-muted); font-size: 13px; }
.dialog-backdrop { position: fixed; z-index: 1000; inset: 0; padding: 20px; display: grid; place-items: center; background: rgba(15,23,42,.5); }
.detail-dialog { display: grid; gap: 16px; width: min(100%, 440px); padding: 26px; background: white; border-radius: var(--radius-xl); box-shadow: var(--shadow-modal); }
.detail-dialog button { justify-self: end; }
@media (max-width: 720px) {
  .public-header, .calendar-content { padding: 16px; }
  .header-actions, .toolbar, .date-controls { flex-wrap: wrap; }
  .resource-filter { width: 100%; }
  .resource-filter select { min-width: 0; flex: 1; }
}
.tv-toolbar, .tv-navigation, .tv-navigation-buttons {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}
.tv-toolbar { margin-bottom: 16px; }
.zoom-label { font-size: 13px; color: var(--color-text-muted); }
.tv-navigation {
  justify-content: space-between;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  padding: 12px 16px;
  margin-bottom: 16px;
  font-weight: 700;
}
@media (max-width: 720px) {
  .tv-navigation { align-items: flex-start; }
}
</style>
