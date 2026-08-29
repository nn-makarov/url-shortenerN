import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link as RouterLink, useNavigate } from 'react-router-dom'
import { BarChart3, Check, Copy, Link2, LogOut, Lock, Plus, Trash2 } from 'lucide-react'
import { useAuth } from '../context/AuthContext'
import { errorMessage, linksAPI } from '../services/api'

// Префикс короткой ссылки. Берётся из той же переменной, что BASE_URL у бэкенда.
// Если она не задана — вытягиваем адрес из уже созданных ссылок.
const SHORT_BASE = (import.meta.env.VITE_SHORT_BASE_URL || '').replace(/\/$/, '')

const PAGE_SIZE = 10
const EMPTY_FORM = {
  original_url: '',
  description: '',
  custom_alias: '',
  password: '',
  expires_at: '',
}

export default function DashboardPage() {
  const [links, setLinks] = useState([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(true)
  const [listError, setListError] = useState('')

  const [showForm, setShowForm] = useState(false)

  // Показываем хост рядом с полем: иначе «Свой адрес» читается как приглашение
  // вставить URL целиком, и пользователь получает ошибку валидации.
  const shortHost = useMemo(() => {
    const raw = SHORT_BASE || links[0]?.short_url || ''
    if (!raw) return ''
    try {
      return new URL(raw).host + '/'
    } catch {
      return ''
    }
  }, [links])
  const [form, setForm] = useState(EMPTY_FORM)
  const [formError, setFormError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const [copiedId, setCopiedId] = useState(null)
  const { logout, user } = useAuth()
  const navigate = useNavigate()

  const loadLinks = useCallback(async (targetPage) => {
    setLoading(true)
    setListError('')

    try {
      const { data } = await linksAPI.list({ page: targetPage, limit: PAGE_SIZE })
      setLinks(data.data ?? [])
      setTotal(data.total ?? 0)
    } catch (err) {
      setListError(errorMessage(err, 'Не удалось загрузить ссылки.'))
      setLinks([])
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    loadLinks(page)
  }, [page, loadLinks])

  async function handleCreate(event) {
    event.preventDefault()
    setFormError('')
    setSubmitting(true)

    try {
      await linksAPI.create(form)
      setForm(EMPTY_FORM)
      setShowForm(false)
      if (page === 1) {
        await loadLinks(1)
      } else {
        setPage(1) // новая ссылка окажется на первой странице
      }
    } catch (err) {
      setFormError(errorMessage(err, 'Не удалось создать ссылку.'))
    } finally {
      setSubmitting(false)
    }
  }

  async function handleDelete(link) {
    if (!window.confirm(`Удалить ссылку /${link.short_code}? Статистика по ней тоже исчезнет.`)) {
      return
    }

    try {
      await linksAPI.remove(link.id)
      // Если удалили последнюю запись на странице — отступаем назад.
      const nextPage = links.length === 1 && page > 1 ? page - 1 : page
      nextPage === page ? await loadLinks(page) : setPage(nextPage)
    } catch (err) {
      setListError(errorMessage(err, 'Не удалось удалить ссылку.'))
    }
  }

  async function handleToggleActive(link) {
    try {
      const { data } = await linksAPI.update(link.id, { is_active: !link.is_active })
      setLinks((current) => current.map((item) => (item.id === data.id ? data : item)))
    } catch (err) {
      setListError(errorMessage(err, 'Не удалось изменить статус ссылки.'))
    }
  }

  async function handleCopy(link) {
    try {
      await navigator.clipboard.writeText(link.short_url)
      setCopiedId(link.id)
      setTimeout(() => setCopiedId(null), 2000)
    } catch {
      setListError('Браузер не дал доступ к буферу обмена. Скопируйте ссылку вручную.')
    }
  }

  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE))

  return (
    <div className="min-h-screen bg-slate-50">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-5xl flex-col gap-4 px-4 py-5 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-center gap-3">
            <Link2 className="text-blue-600" size={28} />
            <div>
              <h1 className="text-xl font-bold">Сокращатель ссылок</h1>
              <p className="text-sm text-slate-500">
                {total > 0 ? `Ссылок: ${total}` : 'Пока ни одной ссылки'}
              </p>
            </div>
          </div>

          <div className="flex items-center gap-3">
            <span className="truncate text-sm text-slate-600">{user?.email}</span>
            <button
              type="button"
              onClick={() => { logout(); navigate('/login', { replace: true }) }}
              className="btn-secondary"
            >
              <LogOut size={16} />
              Выйти
            </button>
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-5xl px-4 py-8">
        {!showForm && (
          <button type="button" onClick={() => setShowForm(true)} className="btn-primary mb-6 w-full">
            <Plus size={18} />
            Создать ссылку
          </button>
        )}

        {showForm && (
          <div className="card mb-6">
            <h2 className="mb-4 text-lg font-bold">Новая ссылка</h2>
            {formError && <div className="alert-error mb-4">{formError}</div>}

            <form onSubmit={handleCreate} className="space-y-4">
              <div>
                <label className="label" htmlFor="original_url">Длинная ссылка</label>
                <input
                  id="original_url"
                  type="url"
                  required
                  className="input-field"
                  placeholder="https://example.com/очень/длинный/адрес"
                  value={form.original_url}
                  onChange={(e) => setForm({ ...form, original_url: e.target.value })}
                />
              </div>

              <div>
                <label className="label" htmlFor="description">Описание</label>
                <input
                  id="description"
                  type="text"
                  maxLength={500}
                  className="input-field"
                  placeholder="Чтобы потом вспомнить, что это за ссылка"
                  value={form.description}
                  onChange={(e) => setForm({ ...form, description: e.target.value })}
                />
              </div>

              <div className="grid gap-4 sm:grid-cols-2">
                <div>
                  <label className="label" htmlFor="custom_alias">Свой короткий код</label>
                  <div className="flex items-stretch overflow-hidden rounded-lg border border-slate-300 focus-within:border-blue-500 focus-within:ring-2 focus-within:ring-blue-200">
                    {shortHost && (
                      <span className="flex select-none items-center whitespace-nowrap border-r border-slate-200 bg-slate-50 px-3 text-sm text-slate-500">
                        {shortHost}
                      </span>
                    )}
                    <input
                      id="custom_alias"
                      type="text"
                      minLength={3}
                      maxLength={32}
                      pattern="[a-zA-Z0-9_-]+"
                      title="Латиница, цифры, дефис и подчёркивание. От 3 до 32 символов."
                      className="w-full min-w-0 px-4 py-2 placeholder:text-slate-400 focus:outline-none"
                      placeholder="my-link"
                      value={form.custom_alias}
                      onChange={(e) => setForm({ ...form, custom_alias: e.target.value })}
                    />
                  </div>
                  <p className="mt-1 text-xs text-slate-500">
                    Только сам код, без адреса сайта. Латиница, цифры, дефис
                    и подчёркивание, 3–32 символа.
                  </p>
                </div>

                <div>
                  <label className="label" htmlFor="expires_at">Действует до</label>
                  <input
                    id="expires_at"
                    type="datetime-local"
                    className="input-field"
                    value={form.expires_at}
                    onChange={(e) => setForm({ ...form, expires_at: e.target.value })}
                  />
                  <p className="mt-1 text-xs text-slate-500">Оставьте пустым, чтобы ссылка жила бессрочно.</p>
                </div>
              </div>

              <div>
                <label className="label" htmlFor="link_password">Пароль на переход</label>
                <input
                  id="link_password"
                  type="password"
                  minLength={8}
                  autoComplete="new-password"
                  className="input-field"
                  placeholder="Минимум 8 символов"
                  value={form.password}
                  onChange={(e) => setForm({ ...form, password: e.target.value })}
                />
                <p className="mt-1 text-xs text-slate-500">
                  С паролем переход открывается только после его ввода.
                </p>
              </div>

              <div className="flex gap-3">
                <button type="submit" disabled={submitting} className="btn-primary flex-1">
                  {submitting ? 'Создаём…' : 'Создать'}
                </button>
                <button
                  type="button"
                  className="btn-secondary"
                  onClick={() => { setShowForm(false); setForm(EMPTY_FORM); setFormError('') }}
                >
                  Отмена
                </button>
              </div>
            </form>
          </div>
        )}

        {listError && <div className="alert-error mb-4">{listError}</div>}

        {loading ? (
          <div className="card text-center text-slate-500">Загружаем ссылки…</div>
        ) : links.length === 0 ? (
          <div className="card text-center">
            <Link2 className="mx-auto mb-3 text-slate-300" size={40} />
            <p className="font-medium">Здесь появятся ваши ссылки</p>
            <p className="mt-1 text-sm text-slate-500">
              Создайте первую — и сможете следить за переходами по ней.
            </p>
          </div>
        ) : (
          <div className="space-y-4">
            {links.map((link) => (
              <article key={link.id} className="card">
                <div className="mb-4 flex flex-wrap items-center gap-2">
                  {/* Короткий адрес приходит с сервера: раньше он был зашит
                      в код константой с IP боевого сервера. */}
                  <a
                    href={link.short_url}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="break-all font-mono font-semibold text-blue-600 hover:underline"
                  >
                    {link.short_url}
                  </a>

                  <button
                    type="button"
                    onClick={() => handleCopy(link)}
                    className="rounded-md p-1.5 text-slate-500 hover:bg-slate-100"
                    aria-label="Скопировать ссылку"
                    title="Скопировать"
                  >
                    {copiedId === link.id ? <Check size={16} className="text-green-600" /> : <Copy size={16} />}
                  </button>

                  {link.has_password && (
                    <span className="inline-flex items-center gap-1 rounded-full bg-amber-100 px-2 py-0.5 text-xs text-amber-800">
                      <Lock size={11} /> под паролем
                    </span>
                  )}
                  {!link.is_active && (
                    <span className="rounded-full bg-slate-200 px-2 py-0.5 text-xs text-slate-700">выключена</span>
                  )}
                  {link.expires_at && new Date(link.expires_at) < new Date() && (
                    <span className="rounded-full bg-red-100 px-2 py-0.5 text-xs text-red-800">истекла</span>
                  )}
                </div>

                <p className="break-all text-sm text-slate-600">{link.original_url}</p>
                {link.description && (
                  <p className="mt-1 text-sm italic text-slate-500">{link.description}</p>
                )}

                <div className="mt-4 flex flex-wrap gap-4 text-sm text-slate-500">
                  <span>{link.click_count} переходов</span>
                  <span>{link.unique_click_count} уникальных</span>
                  <span>от {new Date(link.created_at).toLocaleDateString('ru-RU')}</span>
                </div>

                <div className="mt-4 flex flex-wrap gap-2">
                  <RouterLink to={`/analytics/${link.id}`} className="btn-secondary">
                    <BarChart3 size={16} />
                    Статистика
                  </RouterLink>
                  <button type="button" onClick={() => handleToggleActive(link)} className="btn-secondary">
                    {link.is_active ? 'Выключить' : 'Включить'}
                  </button>
                  <button type="button" onClick={() => handleDelete(link)} className="btn-danger">
                    <Trash2 size={16} />
                    Удалить
                  </button>
                </div>
              </article>
            ))}
          </div>
        )}

        {/* Пагинация появилась вместе с честным total: раньше сервер отдавал
            размер страницы вместо общего числа, и пролистать было нечем. */}
        {totalPages > 1 && (
          <nav className="mt-6 flex items-center justify-center gap-4">
            <button
              type="button"
              className="btn-secondary"
              disabled={page <= 1}
              onClick={() => setPage((p) => Math.max(1, p - 1))}
            >
              Назад
            </button>
            <span className="text-sm text-slate-600">
              Страница {page} из {totalPages}
            </span>
            <button
              type="button"
              className="btn-secondary"
              disabled={page >= totalPages}
              onClick={() => setPage((p) => p + 1)}
            >
              Вперёд
            </button>
          </nav>
        )}
      </main>
    </div>
  )
}
