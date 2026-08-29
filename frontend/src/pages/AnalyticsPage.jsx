import { useEffect, useState } from 'react'
import { Link as RouterLink, useParams } from 'react-router-dom'
import { ArrowLeft } from 'lucide-react'
import {
  Bar, BarChart, CartesianGrid, Line, LineChart,
  ResponsiveContainer, Tooltip, XAxis, YAxis,
} from 'recharts'
import { errorMessage, linksAPI } from '../services/api'

function StatCard({ label, value }) {
  return (
    <div className="card">
      <div className="text-3xl font-bold text-blue-600">{value}</div>
      <div className="mt-1 text-sm text-slate-500">{label}</div>
    </div>
  )
}

function BreakdownList({ title, rows, nameKey, emptyHint }) {
  return (
    <div className="card">
      <h2 className="mb-4 font-bold">{title}</h2>
      {rows.length === 0 ? (
        <p className="text-sm text-slate-500">{emptyHint}</p>
      ) : (
        <ul className="space-y-2">
          {rows.map((row, index) => (
            <li key={index} className="flex justify-between gap-4 text-sm">
              <span className="truncate text-slate-700">{row[nameKey] || 'Неизвестно'}</span>
              <span className="font-semibold tabular-nums">{row.count}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

export default function AnalyticsPage() {
  const { id } = useParams()
  const [link, setLink] = useState(null)
  const [stats, setStats] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    let cancelled = false

    async function load() {
      setLoading(true)
      setError('')

      try {
        // Запросы независимы — тянем их параллельно.
        const [linkResponse, statsResponse] = await Promise.all([
          linksAPI.get(id),
          linksAPI.analytics(id),
        ])
        if (cancelled) return
        setLink(linkResponse.data)
        setStats(statsResponse.data)
      } catch (err) {
        // Раньше ошибка уходила в console.error, а пользователь видел
        // бесконечное "Loading..." без объяснений.
        if (!cancelled) setError(errorMessage(err, 'Не удалось загрузить статистику.'))
      } finally {
        if (!cancelled) setLoading(false)
      }
    }

    load()
    return () => { cancelled = true }
  }, [id])

  if (loading) {
    return <div className="flex min-h-screen items-center justify-center text-slate-500">Загружаем статистику…</div>
  }

  if (error || !stats) {
    return (
      <div className="mx-auto max-w-2xl px-4 py-16">
        <div className="alert-error mb-4">{error || 'Статистика недоступна.'}</div>
        <RouterLink to="/" className="btn-secondary">
          <ArrowLeft size={16} />
          К списку ссылок
        </RouterLink>
      </div>
    )
  }

  // Бэкенд отдаёт дни от новых к старым; график читается слева направо.
  const byDay = [...(stats.by_day ?? [])].reverse()
  const byBrowser = stats.by_browser ?? []

  return (
    <div className="min-h-screen bg-slate-50 py-8">
      <div className="mx-auto max-w-5xl px-4">
        <RouterLink to="/" className="mb-4 inline-flex items-center gap-2 text-sm text-blue-600 hover:underline">
          <ArrowLeft size={16} />
          К списку ссылок
        </RouterLink>

        <div className="card mb-6">
          <h1 className="font-mono text-xl font-bold">{stats.short_url}</h1>
          {link && <p className="mt-1 break-all text-sm text-slate-600">{link.original_url}</p>}
        </div>

        <div className="mb-6 grid grid-cols-2 gap-4 lg:grid-cols-4">
          <StatCard label="Всего переходов" value={stats.total_clicks} />
          <StatCard label="Уникальных" value={stats.unique_clicks} />
          <StatCard label="Типов устройств" value={(stats.by_device ?? []).length} />
          <StatCard label="Источников" value={(stats.top_referrers ?? []).length} />
        </div>

        {stats.total_clicks === 0 ? (
          <div className="card text-center">
            <p className="font-medium">Переходов пока нет</p>
            <p className="mt-1 text-sm text-slate-500">
              Поделитесь ссылкой — статистика появится после первого перехода.
            </p>
          </div>
        ) : (
          <div className="grid gap-6 lg:grid-cols-2">
            <div className="card">
              <h2 className="mb-4 font-bold">Переходы по дням</h2>
              <ResponsiveContainer width="100%" height={280}>
                <LineChart data={byDay}>
                  <CartesianGrid strokeDasharray="3 3" stroke="#e2e8f0" />
                  <XAxis dataKey="date" tick={{ fontSize: 12 }} />
                  <YAxis allowDecimals={false} tick={{ fontSize: 12 }} />
                  <Tooltip />
                  <Line type="monotone" dataKey="count" name="Всего" stroke="#2563eb" strokeWidth={2} />
                  <Line type="monotone" dataKey="unique" name="Уникальных" stroke="#16a34a" strokeWidth={2} />
                </LineChart>
              </ResponsiveContainer>
            </div>

            <div className="card">
              <h2 className="mb-4 font-bold">Браузеры</h2>
              {byBrowser.length === 0 ? (
                <p className="text-sm text-slate-500">Данных пока нет.</p>
              ) : (
                <ResponsiveContainer width="100%" height={280}>
                  <BarChart data={byBrowser}>
                    <CartesianGrid strokeDasharray="3 3" stroke="#e2e8f0" />
                    <XAxis dataKey="browser" tick={{ fontSize: 12 }} />
                    <YAxis allowDecimals={false} tick={{ fontSize: 12 }} />
                    <Tooltip />
                    <Bar dataKey="count" name="Переходов" fill="#2563eb" radius={[4, 4, 0, 0]} />
                  </BarChart>
                </ResponsiveContainer>
              )}
            </div>

            <BreakdownList
              title="Устройства"
              rows={stats.by_device ?? []}
              nameKey="device"
              emptyHint="Данных пока нет."
            />

            <BreakdownList
              title="Откуда переходили"
              rows={stats.top_referrers ?? []}
              nameKey="referrer"
              emptyHint="Все переходы были прямыми."
            />

            <BreakdownList
              title="Страны"
              rows={stats.by_country ?? []}
              nameKey="country"
              emptyHint="Определение страны по IP не подключено."
            />
          </div>
        )}
      </div>
    </div>
  )
}
