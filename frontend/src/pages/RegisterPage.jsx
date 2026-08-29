import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import { authAPI, errorMessage } from '../services/api'

const MIN_PASSWORD_LENGTH = 8

export default function RegisterPage() {
  const [form, setForm] = useState({ email: '', password: '', confirm: '' })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const navigate = useNavigate()
  const { login } = useAuth()

  async function handleSubmit(event) {
    event.preventDefault()
    setError('')

    // Проверяем на клиенте то же, что и сервер, чтобы не гонять запрос зря.
    if (form.password.length < MIN_PASSWORD_LENGTH) {
      setError(`Пароль должен быть не короче ${MIN_PASSWORD_LENGTH} символов.`)
      return
    }
    if (form.password !== form.confirm) {
      setError('Пароли не совпадают.')
      return
    }

    setLoading(true)
    try {
      const { data } = await authAPI.register(form.email, form.password)
      login({ id: data.id, email: data.email }, data.token)
      navigate('/', { replace: true })
    } catch (err) {
      setError(errorMessage(err, 'Не удалось создать аккаунт.'))
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-gradient-to-br from-blue-600 to-blue-800 px-4">
      <div className="w-full max-w-md rounded-xl bg-white p-8 shadow-xl">
        <h1 className="text-center text-2xl font-bold">Сокращатель ссылок</h1>
        <p className="mb-8 mt-1 text-center text-slate-600">Создайте аккаунт</p>

        {error && <div className="alert-error mb-4">{error}</div>}

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="label" htmlFor="email">Email</label>
            <input
              id="email"
              type="email"
              autoComplete="email"
              className="input-field"
              value={form.email}
              onChange={(e) => setForm({ ...form, email: e.target.value })}
              required
            />
          </div>

          <div>
            <label className="label" htmlFor="password">Пароль</label>
            <input
              id="password"
              type="password"
              autoComplete="new-password"
              minLength={MIN_PASSWORD_LENGTH}
              className="input-field"
              value={form.password}
              onChange={(e) => setForm({ ...form, password: e.target.value })}
              required
            />
            <p className="mt-1 text-xs text-slate-500">Минимум {MIN_PASSWORD_LENGTH} символов.</p>
          </div>

          <div>
            <label className="label" htmlFor="confirm">Повторите пароль</label>
            <input
              id="confirm"
              type="password"
              autoComplete="new-password"
              className="input-field"
              value={form.confirm}
              onChange={(e) => setForm({ ...form, confirm: e.target.value })}
              required
            />
          </div>

          <button type="submit" disabled={loading} className="btn-primary w-full">
            {loading ? 'Создаём…' : 'Создать аккаунт'}
          </button>
        </form>

        <p className="mt-6 text-center text-slate-600">
          Уже зарегистрированы?{' '}
          <Link to="/login" className="font-medium text-blue-600 hover:underline">
            Войдите
          </Link>
        </p>
      </div>
    </div>
  )
}
