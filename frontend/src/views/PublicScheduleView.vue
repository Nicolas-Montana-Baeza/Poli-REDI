<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { fetchPublicSchedule } from '@/services/publicSchedule.service'
import { formatReservationTimeRange } from '@/utils/reservationTime'

const schedule = ref({ date: '', entries: [], generatedAt: '' })
const loading = ref(true)
const error = ref('')
const unavailable = ref(false)
const now = ref(new Date())
let intervalId = null
let controller = null

const dateLabel = computed(() => {
  const date = schedule.value.date
  if (!date) return 'Programación de hoy'
  const instant = new Date(`${date}T12:00:00Z`)
  return new Intl.DateTimeFormat('es-CL', {
    timeZone: 'UTC', weekday: 'long', day: 'numeric',
    month: 'long', year: 'numeric'
  }).format(instant)
})

const currentTimeLabel = computed(() => new Intl.DateTimeFormat('es-CL', {
  timeZone: 'America/Santiago', hour: '2-digit', minute: '2-digit',
  hour12: false
}).format(now.value))

const entries = computed(() => [...schedule.value.entries].sort((a, b) =>
  Date.parse(a.startTime) - Date.parse(b.startTime) ||
  String(a.resourceName).localeCompare(String(b.resourceName), 'es')
))

const refresh = async () => {
  if (controller) controller.abort()
  controller = new AbortController()
  const signal = controller.signal
  try {
    const data = await fetchPublicSchedule({ signal })
    if (signal.aborted) return
    schedule.value = data
    error.value = ''
    unavailable.value = false
  } catch (err) {
    if (signal.aborted) return
    // No mostrar programación obsoleta si la consulta deja de ser confiable.
    schedule.value = { date: '', entries: [], generatedAt: '' }
    unavailable.value = err?.status === 404
    error.value = unavailable.value
      ? 'Pantalla informativa no habilitada.'
      : 'No se pudo actualizar el cronograma.'
  } finally {
    if (!signal.aborted) loading.value = false
  }
}

onMounted(() => {
  void refresh()
  intervalId = setInterval(() => {
    now.value = new Date()
    void refresh()
  }, 60000)
})

onUnmounted(() => {
  if (intervalId) clearInterval(intervalId)
  if (controller) controller.abort()
})
</script>

<template>
  <main class="public-schedule" aria-label="Cronograma informativo del polideportivo">
    <header class="display-header">
      <div>
        <p class="eyebrow">POLI-REDI · POLIDEPORTIVO</p>
        <h1>Cronograma de ocupación</h1>
        <p class="date">{{ dateLabel }}</p>
      </div>
      <div class="clock" aria-label="Hora local de Santiago">
        <span>{{ currentTimeLabel }}</span>
        <small>Hora de Santiago</small>
      </div>
    </header>

    <section class="schedule-content" aria-live="polite" aria-busy="false">
      <p v-if="loading" class="notice">Cargando cronograma…</p>
      <p v-else-if="error" class="notice error" role="status">{{ error }}</p>
      <p v-else-if="entries.length === 0" class="notice">No hay ocupaciones programadas para hoy.</p>
      <div v-else class="agenda">
        <div class="agenda-heading" aria-hidden="true">
          <span>Horario</span><span>Instalación</span><span>Ocupación</span>
        </div>
        <article v-for="(item, index) in entries"
          :key="`${item.resourceId}-${item.startTime}-${index}`"
          class="agenda-row" :class="`kind-${item.kind}`">
          <strong class="time">{{ formatReservationTimeRange(item.startTime, item.durationMinutes) }}</strong>
          <span class="resource">{{ item.resourceName }}</span>
          <span class="type">{{ item.label }}</span>
        </article>
      </div>
    </section>

    <footer class="display-footer">
      <span>Información referencial de ocupación · Sin funciones de reserva</span>
      <span>Actualización automática cada minuto</span>
    </footer>
  </main>
</template>

<style scoped>
.public-schedule {
  box-sizing: border-box;
  min-height: 100dvh;
  background: #0c1930;
  color: #f8fafc;
  padding: clamp(22px, 3vw, 54px);
  display: flex;
  flex-direction: column;
  gap: 30px;
  font-family: system-ui, sans-serif;
}
.display-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 30px;
  border-bottom: 2px solid #38506d;
  padding-bottom: 22px;
}
.eyebrow { color: #99bbff; letter-spacing: .15em; font-size: 15px; font-weight: 800; }
h1 { margin: 4px 0 10px; font-size: clamp(30px, 4vw, 64px); line-height: 1.05; }
.date { margin: 0; color: #cbd5e1; font-size: clamp(18px, 2vw, 29px); text-transform: capitalize; }
.clock { display: flex; flex-direction: column; align-items: end; gap: 4px; white-space: nowrap; }
.clock span { font-size: clamp(32px, 4vw, 62px); font-weight: 900; font-variant-numeric: tabular-nums; }
.clock small { color: #cbd5e1; font-size: 16px; }
.schedule-content { flex: 1; min-height: 0; }
.agenda { display: grid; gap: 9px; }
.agenda-heading, .agenda-row {
  display: grid; grid-template-columns: minmax(155px, .9fr) minmax(180px, 1.2fr) minmax(160px, 1.4fr);
  align-items: center; gap: 24px; padding: 16px 24px;
}
.agenda-heading { color: #acc7e8; font-weight: 800; letter-spacing: .04em; }
.agenda-row { background: #172b47; border-radius: 12px; border-left: 8px solid #568de5; }
.agenda-row.kind-blocked { border-color: #f5a65c; }
.agenda-row.kind-institutional { border-color: #58c8aa; }
.time { font-size: clamp(20px, 2vw, 31px); font-variant-numeric: tabular-nums; }
.resource { font-size: clamp(19px, 1.7vw, 27px); font-weight: 750; }
.type { font-size: clamp(18px, 1.6vw, 25px); color: #d5e2f1; }
.notice { font-size: clamp(24px, 2.5vw, 36px); text-align: center; padding: 10vh 15px; }
.error { color: #fed7aa; }
.display-footer { display: flex; justify-content: space-between; flex-wrap: wrap; gap: 10px; color: #a6c0df; font-size: 15px; border-top: 1px solid #38506d; padding-top: 20px; }
@media (max-width: 720px) {
  .display-header { align-items: start; flex-direction: column; }
  .clock { align-items: start; }
  .agenda-heading { display: none; }
  .agenda-row { grid-template-columns: 1fr; gap: 8px; padding: 18px; }
}
</style>
