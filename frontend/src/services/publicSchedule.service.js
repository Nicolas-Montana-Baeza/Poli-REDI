// La pantalla pública usa fetch nativo, sin interceptores MSAL, cookies
// ni encabezados de identidad. No utiliza el cliente API autenticado.
const apiBase = (import.meta.env.VITE_API_BASE_URL || 'http://localhost:3000/api')
  .replace(/\/+$/, '')

export const fetchPublicSchedule = async ({ signal, date } = {}) => {
  const query = date
    ? `?date=${encodeURIComponent(date)}`
    : ''

  const response = await fetch(
    `${apiBase}/public/schedule${query}`, {
    method: 'GET',
    cache: 'no-store',
    credentials: 'omit',
    signal
  })

  if (!response.ok) {
    const error = new Error('No se pudo consultar el cronograma')
    error.status = response.status
    throw error
  }

  const data = await response.json()
  if (!data || !Array.isArray(data.entries) ||
      !Array.isArray(data.resources) ||
      !/^\d{4}-\d{2}-\d{2}$/.test(data.date)) {
    throw new Error('Respuesta de cronograma no válida')
  }

  return data
}
