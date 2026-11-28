import { useAuth } from '../lib/auth'
import { useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { api, query, type Job, type Page } from '../lib/api'
import { useResource } from '../lib/hooks'
import {
  dateTime,
  Empty,
  ErrorNotice,
  Notice,
  PageTitle,
  Pagination,
  StatusBadge,
  statuses,
  Tags,
} from '../components/UI'

export default function HistoryPage() {
  const auth = useAuth()
  const [status, setStatus] = useState('')
  const [tagInput, setTagInput] = useState('')
  const [tag, setTag] = useState('')
  const [page, setPage] = useState(1)
  const [busy, setBusy] = useState('')
  const [error, setError] = useState('')
  const location = useLocation()
  const resource = useResource<Page<Job>>(`/jobs?${query({ status, tag, page })}`, 2000)
  const action = async (job: Job, start: boolean) => {
    setBusy(job.id)
    setError('')
    try {
      if (start) await api.startJob(job.id)
      else await api.cancelJob(job.id)
      resource.refresh()
    } catch (error) {
      setError(error instanceof Error ? error.message : 'Не удалось изменить задание')
    } finally {
      setBusy('')
    }
  }
  return (
    <>
      <PageTitle
        title="История заданий"
        action={
          <Link className="button primary" to="/create">
            + Новое задание
          </Link>
        }
      />
      {(location.state as { message?: string } | null)?.message && (
        <Notice>{(location.state as { message: string }).message}</Notice>
      )}
      {(error || resource.error) && (
        <ErrorNotice message={error || resource.error} retry={resource.refresh} />
      )}
      <section className="card">
        <div className="filters">
          <label>
            Статус
            <select
              value={status}
              onChange={(event) => {
                setStatus(event.target.value)
                setPage(1)
              }}
            >
              <option value="">Все статусы</option>
              {Object.entries(statuses).map(([value, title]) => (
                <option key={value} value={value}>
                  {title}
                </option>
              ))}
            </select>
          </label>
          <form
            onSubmit={(event) => {
              event.preventDefault()
              setTag(tagInput.trim())
              setPage(1)
            }}
          >
            <label>
              Музыкальный тег
              <div className="search-field">
                <input
                  aria-label="Фильтр по тегу"
                  placeholder="Все теги"
                  value={tagInput}
                  onChange={(event) => setTagInput(event.target.value)}
                />
                <button className="button secondary small">Найти</button>
              </div>
            </label>
          </form>
          <button
            className="text-button reset-filter"
            onClick={() => {
              setTagInput('')
              setTag('')
              setStatus('')
              setPage(1)
            }}
          >
            Сбросить
          </button>
          <span className="auto-update">
            <i />
            Автообновление · 2 с
          </span>
        </div>
        {!resource.data ? (
          !resource.error && (
            <div className="loading" role="status">
              Загружаем задания…
            </div>
          )
        ) : !resource.data.items.length ? (
          <Empty title="Задания не найдены" />
        ) : (
          <div className="table-scroll">
            <table>
              <thead>
                <tr>
                  <th>Задание / создано</th>
                  <th>Теги</th>
                  <th>Статус</th>
                  <th>Обработано</th>
                  <th>Результаты</th>
                  <th>Действия</th>
                </tr>
              </thead>
              <tbody>
                {resource.data.items.map((job) => (
                  <tr key={job.id}>
                    <td>
                      <strong>№{job.id}</strong>
                      <small>{dateTime(job.created_at)}</small>
                    </td>
                    <td>
                      <Tags tags={job.tags} />
                      {auth.user?.role === 'admin' && <small>Пользователь №{job.user_id}</small>}
                      {job.crawl_mode === 'graph' && job.require_tagged_track && <small>Telegram только с треком по тегу</small>}
                      {job.crawl_mode === 'graph' && <small>N={job.seed_artist_limit} · M={job.tracks_per_artist} · Лимит людей: {job.profile_limit || 'без лимита'}</small>}
                    </td>
                    <td>
                      <StatusBadge status={job.status} />
                      {job.completion_reason && (
                        <small>
                          {job.completion_reason === 'limit_reached'
                            ? 'Достигнут лимит'
                            : job.crawl_mode === 'graph' ? 'Обход завершён' : 'Поиск исчерпан'}
                        </small>
                      )}
                      {job.error_message && (
                        <small className="error-text" title={job.error_message}>
                          {job.error_message}
                        </small>
                      )}
                    </td>
                    <td>
                      <strong>
                        {job.crawl_mode === 'graph' ? `${job.processed_profiles}${job.profile_limit ? ` / ${job.profile_limit}` : ''} профилей · ${job.processed_tracks} треков` : <>{job.processed_tracks}<span className="muted"> / {job.track_limit}</span></>}
                      </strong>
                      <div className="progress">
                        <div
                          style={{
                            width: `${job.crawl_mode === 'graph' ? (job.status === 'completed' ? 100 : 0) : Math.min(100, (job.processed_tracks / job.track_limit) * 100)}%`,
                          }}
                        />
                      </div>
                    </td>
                    <td>
                      <span>{job.found_artists} исполнителей</span>
                      <small>
                        {job.matched_tracks} треков · {job.found_contacts} контактов
                      </small>
                    </td>
                    <td>
                      <div className="row-actions">
                        {job.status === 'created' && (
                          <button
                            disabled={!!busy}
                            className="text-button"
                            onClick={() => void action(job, true)}
                          >
                            Запустить
                          </button>
                        )}
                        {(job.status === 'created' || job.status === 'running') && (
                          <button
                            disabled={!!busy}
                            className="text-button danger"
                            onClick={() => void action(job, false)}
                          >
                            Отменить
                          </button>
                        )}
                        <Link to={`/catalog?job=${job.id}`}>Результаты ↗</Link>
                        <Link className="muted" to={`/analytics?job=${job.id}`}>
                          Аналитика
                        </Link>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        {resource.data && <Pagination page={page} total={resource.data.total} onChange={setPage} />}
      </section>
    </>
  )
}
