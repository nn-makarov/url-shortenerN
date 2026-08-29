import axios from 'axios'

// Адрес API берётся из окружения, а не зашивается в код.
// Пустое значение = запросы идут на тот же origin (dev-прокси Vite
// или nginx, отдающий и статику, и /api).
const baseURL = (import.meta.env.VITE_API_URL || '').replace(/\/$/, '')

const api = axios.create({
  baseURL,
  headers: { 'Content-Type': 'application/json' },
})

export const TOKEN_KEY = 'token'
export const USER_KEY = 'user'

api.interceptors.request.use((config) => {
  const token = localStorage.getItem(TOKEN_KEY)
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// Токен живёт сутки. Раньше по его истечении приложение просто переставало
// работать: ошибки уходили в console.error, а пользователь видел пустой экран.
api.interceptors.response.use(
  (response) => response,
  (error) => {
    const status = error.response?.status
    const isAuthRequest = error.config?.url?.includes('/api/auth/')

    if (status === 401 && !isAuthRequest) {
      localStorage.removeItem(TOKEN_KEY)
      localStorage.removeItem(USER_KEY)
      if (window.location.pathname !== '/login') {
        window.location.assign('/login')
      }
    }

    return Promise.reject(error)
  },
)

/**
 * Достаёт читаемое сообщение из ответа бэкенда.
 * Раньше во фронте стояло alert(err.response?.data): когда сервер отдавал
 * объект, пользователь видел «[object Object]».
 */
export function errorMessage(error, fallback = 'Что-то пошло не так. Попробуйте ещё раз.') {
  const data = error?.response?.data

  if (typeof data === 'string' && data.trim()) return data.trim()
  if (data?.error?.message) return data.error.message
  if (data?.message) return data.message

  if (error?.code === 'ERR_NETWORK') {
    return 'Не удалось связаться с сервером. Проверьте, запущен ли бэкенд.'
  }

  return fallback
}

export const authAPI = {
  register: (email, password) => api.post('/api/auth/register', { email, password }),
  login: (email, password) => api.post('/api/auth/login', { email, password }),
}

export const linksAPI = {
  /**
   * Отправляет только заполненные поля: бэкенд отвергает неизвестные
   * и пустые значения, а expires_at ждёт RFC 3339.
   */
  create: (form) => {
    const payload = { original_url: form.original_url?.trim() }

    if (form.description?.trim()) payload.description = form.description.trim()
    if (form.custom_alias?.trim()) payload.custom_alias = form.custom_alias.trim().toLowerCase()
    if (form.password?.trim()) payload.password = form.password.trim()
    if (form.expires_at) payload.expires_at = new Date(form.expires_at).toISOString()

    return api.post('/api/links', payload)
  },

  list: ({ page = 1, limit = 20 } = {}) => api.get('/api/links', { params: { page, limit } }),
  get: (id) => api.get(`/api/links/${id}`),
  update: (id, patch) => api.put(`/api/links/${id}`, patch),
  remove: (id) => api.delete(`/api/links/${id}`),
  analytics: (id) => api.get(`/api/links/${id}/analytics`),
}

export default api
