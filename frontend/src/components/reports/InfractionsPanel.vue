<script setup>
import { computed, ref } from 'vue'
import {
  createUserInfraction,
  listUserInfractions
} from '@/services/infractions'

const enabled =
  import.meta.env.VITE_REP002_ADMIN_UI_ENABLED === 'true'

const userID = ref('')
const reservationID = ref('')
const reason = ref('')

const infractions = ref([])
const loadedUserID = ref('')

const loading = ref(false)
const saving = ref(false)
const reviewing = ref(false)

const error = ref('')
const success = ref('')

const validUserID = computed(() =>
  /^[1-9]\d*$/.test(userID.value.trim()) &&
  Number.isSafeInteger(Number(userID.value.trim()))
)

const reasonLength = computed(
  () => Array.from(reason.value.trim()).length
)

const validReason = computed(
  () => reasonLength.value >= 10 &&
    reasonLength.value <= 2000 &&
    !reason.value.includes('\u0000')
)

const validReservation = computed(
  () => {
    const value = reservationID.value.trim()

    return value === '' ||
      (
        /^[1-9]\d*$/.test(value) &&
        Number.isSafeInteger(Number(value))
      )
  }
)

const validForm = computed(
  () => validUserID.value &&
    validReason.value &&
    validReservation.value
)

const visibleHistory = computed(
  () => loadedUserID.value === userID.value.trim()
)

function resetHistory() {
  infractions.value = []
  loadedUserID.value = ''
  reviewing.value = false
  error.value = ''
  success.value = ''
}

function resetReview() {
  reviewing.value = false
  error.value = ''
  success.value = ''
}

function describeError(err) {
  const status = err?.response?.status

  if (status === 401) {
    return 'Tu sesión no está autenticada.'
  }

  if (status === 403) {
    return 'No tienes autorización para esta operación.'
  }

  if (status === 404 || status === 503) {
    return 'El servicio de infracciones todavía no está disponible.'
  }

  if (status === 400) {
    return 'Revisa los datos ingresados.'
  }

  return 'No fue posible completar la operación.'
}

async function loadHistory() {
  if (!enabled || !validUserID.value || loading.value) {
    return
  }

  const targetID = userID.value.trim()

  error.value = ''
  success.value = ''
  loading.value = true
  loadedUserID.value = ''
  infractions.value = []

  try {
    const result = await listUserInfractions(targetID)

    infractions.value = result
    loadedUserID.value = targetID
  } catch (err) {
    error.value = describeError(err)
  } finally {
    loading.value = false
  }
}

function reviewInfraction() {
  error.value = ''
  success.value = ''

  if (!enabled || !validForm.value || saving.value) {
    error.value = 'Revisa el usuario, la reserva y el motivo.'
    return
  }

  reviewing.value = true
}

async function saveInfraction() {
  if (
    !enabled ||
    !reviewing.value ||
    !validForm.value ||
    saving.value
  ) {
    return
  }

  saving.value = true
  error.value = ''
  success.value = ''

  const targetID = userID.value.trim()

  const payload = {
    reason: reason.value.trim()
  }

  if (reservationID.value.trim()) {
    payload.reservation_id = reservationID.value.trim()
  }

  try {
    await createUserInfraction(targetID, payload)

    reviewing.value = false
    reason.value = ''
    reservationID.value = ''

    // No reintentar automáticamente una operación
    // administrativa que podría haberse confirmado.
    success.value = 'Infracción registrada correctamente.'

    infractions.value = []
    loadedUserID.value = ''

    try {
      infractions.value = await listUserInfractions(targetID)
      loadedUserID.value = targetID
    } catch {
      success.value =
        'Infracción registrada. No fue posible actualizar el historial.'
    }
  } catch (err) {
    error.value = describeError(err)
  } finally {
    saving.value = false
  }
}

function formatDate(value) {
  const date = new Date(value)

  if (Number.isNaN(date.getTime())) {
    return 'Fecha no disponible'
  }

  return date.toLocaleString('es-CL')
}
</script>

<template>
  <section
    v-if="enabled"
    class="infractions-panel"
    aria-labelledby="rep002-heading"
  >
    <header class="panel-heading">
      <h2 id="rep002-heading">
        Infracciones por usuario
      </h2>

      <p>
        Consulta el historial y registra infracciones
        administrativas.
      </p>
    </header>

    <form
      class="infraction-form"
      @submit.prevent="reviewInfraction"
    >
      <div class="form-grid">
        <div class="form-field">
          <label for="rep002-user">
            ID del usuario
          </label>

          <input
            id="rep002-user"
            v-model.trim="userID"
            type="text"
            inputmode="numeric"
            autocomplete="off"
            required
            :disabled="saving"
            @input="resetHistory"
          />
        </div>

        <div class="form-field">
          <label for="rep002-reservation">
            ID de reserva (opcional)
          </label>

          <input
            id="rep002-reservation"
            v-model.trim="reservationID"
            type="text"
            inputmode="numeric"
            autocomplete="off"
            :disabled="saving"
            @input="resetReview"
          />
        </div>
      </div>

      <div class="form-field">
        <label for="rep002-reason">
          Motivo de la infracción
        </label>

        <textarea
          id="rep002-reason"
          v-model="reason"
          rows="4"
          maxlength="2000"
          required
          :disabled="saving"
          aria-describedby="rep002-reason-help"
          @input="resetReview"
        />

        <small id="rep002-reason-help">
          Entre 10 y 2000 caracteres.
          Actual: {{ reasonLength }}.
        </small>
      </div>

      <div class="panel-actions">
        <button
          type="button"
          class="secondary-button"
          :disabled="!validUserID || loading || saving"
          @click="loadHistory"
        >
          {{ loading ? 'Consultando...' : 'Consultar historial' }}
        </button>

        <button
          type="submit"
          :disabled="!validForm || loading || saving"
        >
          Revisar infracción
        </button>
      </div>

      <div
        v-if="reviewing"
        class="confirmation"
        aria-labelledby="rep002-confirmation-title"
      >
        <h3 id="rep002-confirmation-title">
          Confirmar registro
        </h3>

        <p>
          Se registrará una infracción para el
          usuario <strong>{{ userID }}</strong>.
        </p>

        <p v-if="reservationID">
          Reserva asociada:
          <strong>{{ reservationID }}</strong>.
        </p>

        <p>
          <strong>Motivo:</strong> {{ reason.trim() }}
        </p>

        <div class="panel-actions">
          <button
            type="button"
            class="secondary-button"
            :disabled="saving"
            @click="reviewing = false"
          >
            Cancelar
          </button>

          <button
            type="button"
            :disabled="saving"
            @click="saveInfraction"
          >
            {{
              saving
                ? 'Registrando...'
                : 'Confirmar registro'
            }}
          </button>
        </div>
      </div>
    </form>

    <p v-if="error" role="alert" class="error-message">
      {{ error }}
    </p>

    <p v-if="success" role="status" class="success-message">
      {{ success }}
    </p>

    <section
      v-if="visibleHistory"
      class="history"
      aria-labelledby="rep002-history-heading"
    >
      <h3 id="rep002-history-heading">
        Historial del usuario {{ loadedUserID }}
      </h3>

      <p v-if="infractions.length === 0">
        No se encontraron infracciones.
      </p>

      <ul v-else class="history-list">
        <li
          v-for="item in infractions"
          :key="item.id"
          class="history-item"
        >
          <div class="history-header">
            <strong>Infracción #{{ item.id }}</strong>
            <time :datetime="item.created_at">
              {{ formatDate(item.created_at) }}
            </time>
          </div>

          <p>{{ item.reason }}</p>

          <small>
            Administrador: {{ item.actor_user_id }}
            <template v-if="item.reservation_id">
              · Reserva: {{ item.reservation_id }}
            </template>
          </small>
        </li>
      </ul>

      <p class="history-note">
        Se muestran hasta 20 registros recientes.
      </p>
    </section>
  </section>
</template>

<style scoped>
.infractions-panel {
  margin-top: 2rem;
  padding: 1.25rem;
  border: 1px solid var(--border-color, #8b8b8b55);
  border-radius: 1rem;
  color: inherit;
}

.panel-heading h2 {
  margin: 0 0 0.5rem;
}

.panel-heading p {
  margin: 0 0 1.5rem;
  opacity: 0.8;
}

.infraction-form,
.form-field,
.history {
  display: grid;
  gap: 0.75rem;
}

.infraction-form {
  gap: 1.25rem;
}

.form-grid {
  display: grid;
  grid-template-columns:
    repeat(auto-fit, minmax(min(100%, 15rem), 1fr));
  gap: 1rem;
}

.form-field label {
  font-weight: 600;
}

.form-field input,
.form-field textarea {
  box-sizing: border-box;
  width: 100%;
  min-width: 0;
  padding: 0.75rem;
  border: 1px solid #8b8b8b88;
  border-radius: 0.5rem;
  background: var(--input-bg, transparent);
  color: inherit;
  font: inherit;
}

.form-field small,
.history-note {
  font-size: 0.8rem;
  opacity: 0.75;
}

.panel-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
}

button {
  padding: 0.7rem 1rem;
  border: 1px solid transparent;
  border-radius: 0.5rem;
  background: #6556c7;
  color: white;
  font: inherit;
  font-weight: 600;
  cursor: pointer;
}

button.secondary-button {
  color: inherit;
  background: transparent;
  border-color: #8b8b8b88;
}

button:disabled {
  cursor: not-allowed;
  opacity: 0.55;
}

button:focus-visible,
input:focus-visible,
textarea:focus-visible {
  outline: 3px solid #a393ff;
  outline-offset: 2px;
}

.confirmation {
  padding: 1rem;
  border: 1px solid #8b8b8b88;
  border-radius: 0.75rem;
}

.confirmation h3 {
  margin-top: 0;
}

.error-message {
  color: #e06969;
}

.success-message {
  color: #4ca87c;
}

.history {
  margin-top: 1.5rem;
}

.history-list {
  display: grid;
  gap: 0.75rem;
  padding: 0;
  list-style: none;
}

.history-item {
  padding: 1rem;
  border: 1px solid #8b8b8b55;
  border-radius: 0.65rem;
  overflow-wrap: anywhere;
}

.history-header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 0.5rem;
}

.history-item p {
  white-space: pre-wrap;
}

@media (max-width: 360px) {
  .infractions-panel {
    padding: 0.85rem;
  }

  .panel-actions button {
    width: 100%;
  }
}
</style>
