import { useEffect, useState, type FormEvent } from 'react'
import { ErrorNotice, PageTitle } from '../components/UI'
import { request, type SearchLimits, type User } from '../lib/api'
import { useAuth } from '../lib/auth'

type Overview = { users: number; jobs: number; running_jobs: number; failed_jobs: number }

export default function AdminPage() {
  const auth = useAuth()
  const [users, setUsers] = useState<User[]>([])
  const [limits, setLimits] = useState<SearchLimits | null>(null)
  const [overview, setOverview] = useState<Overview | null>(null)
  const [page, setPage] = useState(1)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const [busy, setBusy] = useState(false)
  useEffect(() => {
    const abort = new AbortController()
    setError('')
    Promise.all([
      request<User[]>(`/admin/users?page=${page}&page_size=20`, { signal: abort.signal }),
      request<SearchLimits>('/admin/limits', { signal: abort.signal }),
      request<Overview>('/admin/overview', { signal: abort.signal }),
    ]).then(([nextUsers, nextLimits, nextOverview]) => {
      if (abort.signal.aborted) return
      setUsers(nextUsers)
      setLimits(nextLimits)
      setOverview(nextOverview)
    }).catch((failure) => { if (!abort.signal.aborted) setError(failure instanceof Error ? failure.message : 'Не удалось загрузить данные') })
    return () => abort.abort()
  }, [page])
  const perform = async (action: () => Promise<unknown>) => {
    if (busy) return
    setBusy(true)
    setError('')
    setMessage('')
    try {
      await action()
      await auth.reload()
      setMessage('Изменения сохранены')
    } catch (failure) {
      setError(failure instanceof Error ? failure.message : 'Не удалось сохранить изменения')
    } finally {
      setBusy(false)
    }
  }
  const updateUser = (id: string, patch: Partial<User>) => setUsers((previous) => previous.map((user) => user.id === id ? { ...user, ...patch } : user))
  const saveLimits = (event: FormEvent) => {
    event.preventDefault()
    void perform(() => request('/admin/limits', { method: 'POST', body: JSON.stringify(limits) }))
  }
  return <>
    <PageTitle title="Управление" />
    {error && <ErrorNotice message={error} />}
    {message && <div className="notice" role="status">{message}</div>}
    {overview && <div className="admin-overview">
      <span>Пользователей: <strong>{overview.users}</strong></span>
      <span>Заданий: <strong>{overview.jobs}</strong></span>
      <span>Выполняется: <strong>{overview.running_jobs}</strong></span>
      <span>С ошибкой: <strong>{overview.failed_jobs}</strong></span>
    </div>}
    <section className="card admin-card">
      <h2>Ограничения пользователей</h2>
      {limits && <form onSubmit={saveLimits}>
        <fieldset disabled={busy} className="admin-limits">
          {([
            ['seed_limit', 'Исполнителей из поиска', 100],
            ['tracks_per_artist', 'Треков на исполнителя', 20],
            ['profile_limit', 'Обработанных людей', 100000],
            ['concurrent_jobs', 'Одновременных заданий', 100],
          ] as const).map(([key, label, max]) => <div key={key}>
            <label htmlFor={`admin-${key}`}>{label}</label>
            <input id={`admin-${key}`} type="number" required min={1} max={max} step={1} value={limits[key]} onChange={(event) => setLimits({ ...limits, [key]: Number(event.target.value) })} />
          </div>)}
        </fieldset>
        <button className="button primary" disabled={busy} type="submit">Сохранить ограничения</button>
      </form>}
    </section>
    <section className="card admin-card">
      <h2>Пользователи</h2>
      <div className="table-scroll"><table>
        <thead><tr><th>Логин</th><th>Роль</th><th>Доступ</th><th>Действие</th></tr></thead>
        <tbody>{users.map((user) => <tr key={user.id}>
          <td>{user.login}{user.id === auth.user?.id ? ' (вы)' : ''}</td>
          <td><select aria-label={`Роль ${user.login}`} disabled={busy} value={user.role} onChange={(event) => updateUser(user.id, { role: event.target.value as User['role'] })}><option value="user">Пользователь</option><option value="admin">Администратор</option></select></td>
          <td><label className="admin-checkbox"><input type="checkbox" disabled={busy} checked={user.blocked} onChange={(event) => updateUser(user.id, { blocked: event.target.checked })} />Заблокирован</label></td>
          <td><button className="button secondary small" disabled={busy} onClick={() => void perform(() => request(`/admin/users/${user.id}`, { method: 'POST', body: JSON.stringify({ role: user.role, blocked: user.blocked }) }))}>Сохранить</button></td>
        </tr>)}</tbody>
      </table></div>
      <div className="admin-pagination"><button className="button secondary small" disabled={busy || page === 1} onClick={() => setPage(page - 1)}>Назад</button><span>Страница {page}</span><button className="button secondary small" disabled={busy || users.length < 20} onClick={() => setPage(page + 1)}>Далее</button></div>
    </section>
  </>
}
