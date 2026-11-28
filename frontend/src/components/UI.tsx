import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import type { Job, Status } from '../lib/api'

export const statuses: Record<Status, string> = {
  created: 'Создано',
  running: 'Выполняется',
  completed: 'Завершено',
  cancelled: 'Отменено',
  failed: 'Ошибка',
}
export function StatusBadge({ status }: { status: Status }) {
  return (
    <span className={`status status-${status}`}>
      <i />
      {statuses[status]}
    </span>
  )
}
export function Tags({ tags }: { tags: string[] }) {
  return (
    <div className="tags">
      {tags.map((tag) => (
        <span key={tag}>#{tag}</span>
      ))}
    </div>
  )
}
export function PageTitle({ title, action }: { title: string; action?: ReactNode }) {
  return (
    <header className="page-heading">
      <div>
        <h1>{title}</h1>
      </div>
      {action}
    </header>
  )
}
export function Notice({ children, error = false }: { children: ReactNode; error?: boolean }) {
  return (
    <div role={error ? 'alert' : 'status'} className={`notice ${error ? 'notice-error' : ''}`}>
      {children}
    </div>
  )
}
export function Empty({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className="empty">
      <div className="empty-icon">♫</div>
      <h3>{title}</h3>
      <p>{children || 'Попробуйте изменить фильтры или запустите новое задание.'}</p>
    </div>
  )
}
export function ExternalLink({ href, children }: { href: string; children: ReactNode }) {
  return /^https:\/\//i.test(href) ? (
    <a href={href} target="_blank" rel="noreferrer">
      {children} <span aria-hidden="true">↗</span>
    </a>
  ) : (
    <span>{children}</span>
  )
}
export function Pagination({
  page,
  total,
  size = 20,
  onChange,
}: {
  page: number
  total: number
  size?: number
  onChange: (page: number) => void
}) {
  const pages = Math.max(1, Math.ceil(total / size))
  return (
    <div className="pagination">
      <span>Всего: {total}</span>
      <div>
        <button
          className="button secondary small"
          disabled={page <= 1}
          onClick={() => onChange(page - 1)}
        >
          ← Назад
        </button>
        <span>
          {page} / {pages}
        </span>
        <button
          className="button secondary small"
          disabled={page >= pages}
          onClick={() => onChange(page + 1)}
        >
          Далее →
        </button>
      </div>
    </div>
  )
}
export function JobSelector({
  jobs,
  value,
  onChange,
  current,
}: {
  jobs: Job[]
  value: string
  onChange: (id: string) => void
  current: Job | null
}) {
  const choices = current && !jobs.some((job) => job.id === current.id) ? [current, ...jobs] : jobs
  return (
    <div className="job-selector">
      <label>
        Задание
        <select value={value} onChange={(event) => onChange(event.target.value)}>
          <option value="" disabled>
            Выберите задание
          </option>
          {choices.map((job) => (
            <option key={job.id} value={job.id}>
              №{job.id} · {job.tags.join(', ')} · {statuses[job.status]}
            </option>
          ))}
        </select>
      </label>
      {current && <StatusBadge status={current.status} />}
    </div>
  )
}
export function NoJobs() {
  return (
    <Empty title="Пока нет заданий">
      Создайте первое задание, чтобы найти музыку и исполнителей.
      <br />
      <Link className="button primary" to="/create">
        Создать задание
      </Link>
    </Empty>
  )
}
export function dateTime(value: string | null) {
  return value
    ? new Date(value).toLocaleString('ru-RU', {
        day: '2-digit',
        month: 'short',
        hour: '2-digit',
        minute: '2-digit',
      })
    : '—'
}
export function ErrorNotice({ message, retry }: { message: string; retry?: () => void }) {
  return (
    <Notice error>
      {message}
      {retry && (
        <button className="text-button" onClick={retry}>
          Повторить
        </button>
      )}
    </Notice>
  )
}
