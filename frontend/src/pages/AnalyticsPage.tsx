import { useSelectedJob, useResource } from '../lib/hooks'
import type { Statistics } from '../lib/api'
import {
  dateTime,
  Empty,
  ErrorNotice,
  JobSelector,
  NoJobs,
  Notice,
  PageTitle,
  Tags,
} from '../components/UI'

export default function AnalyticsPage() {
  const selected = useSelectedJob()
  const resource = useResource<Statistics>(
    selected.jobId ? `/jobs/${selected.jobId}/statistics` : null,
    3000,
  )
  const stats = resource.data
  const analytics = stats?.analytics
  const maximum = Math.max(1, ...(analytics?.intervals.map((item) => item.count) || []))
  const metrics = stats
    ? [
        {
          label: stats.job.crawl_mode === 'graph' ? 'Просмотрено треков' : 'Обработано треков',
          value: stats.job.crawl_mode === 'graph' ? `${stats.job.processed_tracks} / ${stats.job.seed_artist_limit * stats.job.tracks_per_artist}` : `${stats.job.processed_tracks} / ${stats.job.track_limit}`,
        },
        {
          label: stats.job.crawl_mode === 'graph' ? 'Проверено профилей' : 'Подходящих треков',
          value: stats.job.crawl_mode === 'graph' ? `${stats.job.processed_profiles}${stats.job.profile_limit ? ` / ${stats.job.profile_limit}` : ''}` : stats.job.matched_tracks,
        },
        ...(stats.job.crawl_mode === 'graph' ? [{ label: 'Не удалось проверить профили', value: stats.job.failed_profiles }] : []),
        { label: 'Найдено исполнителей', value: stats.job.found_artists },
        {
          label: 'Контактов Telegram',
          value: stats.job.found_contacts,
        },
        {
          label: 'Ошибок запросов',
          value: analytics?.available ? analytics.request_errors : '—',
        },
      ]
    : []
  return (
    <>
      <PageTitle title="Статистика и аналитика" />
      {(resource.error || selected.error) && (
        <ErrorNotice message={resource.error || selected.error} retry={resource.refresh} />
      )}
      {selected.jobs.data && !selected.jobs.data.items.length && !selected.jobId ? (
        <NoJobs />
      ) : (
        <>
          <JobSelector
            jobs={selected.jobs.data?.items || []}
            value={selected.jobId}
            current={selected.job}
            onChange={selected.select}
          />
          {!stats && !resource.error && (
            <div className="loading" role="status">
              Загружаем статистику…
            </div>
          )}
          {stats && (
            <>
              {!analytics?.available && (
                <Notice>
                  Аналитика временно недоступна. Прогресс и найденные результаты показаны из
                  сохранённых данных.
                </Notice>
              )}
              <div className="metrics-grid">
                {metrics.map((metric) => (
                  <div className="metric-card" key={metric.label}>
                    <div className="metric-top">
                      <span>{metric.label}</span>
                    </div>
                    <strong>{metric.value}</strong>
                  </div>
                ))}
              </div>
              <div className="analytics-grid">
                <section className="card chart-card">
                  <div className="card-title-row">
                    <div>
                      <h2>{stats.job.crawl_mode === 'graph' ? 'Проверка профилей' : 'Обработка треков'}</h2>
                      <p>{stats.job.crawl_mode === 'graph' ? 'Количество проверенных профилей за 30 секунд' : 'Количество обработанных треков за 30 секунд'}</p>
                    </div>
                    <span className="chart-legend">
                      <i />
                      {stats.job.crawl_mode === 'graph' ? 'Профили' : 'Треки'}
                    </span>
                  </div>
                  {!analytics?.available || !analytics.intervals.length ? (
                    <Empty title="Ожидаем события обработки">
                      События поступают с задержкой. График появится после начала поиска.
                    </Empty>
                  ) : (
                    <div
                      className="chart"
                      role="img"
                      aria-label={`${stats.job.crawl_mode === 'graph' ? 'Проверенные профили' : 'Обработанные треки'} по 30-секундным интервалам: ${analytics.intervals.map((item) => `${item.from_seconds} секунд — ${item.count}`).join(', ')}`}
                    >
                      <div className="chart-bars">
                        {analytics.intervals.map((item) => (
                          <div className="chart-column" key={item.from_seconds}>
                            <strong>{item.count}</strong>
                            <div
                              style={{ height: `${Math.max(3, (item.count / maximum) * 150)}px` }}
                              title={`${item.from_seconds}–${item.from_seconds + 30} с: ${item.count} ${stats.job.crawl_mode === 'graph' ? 'профилей' : 'треков'}`}
                            />
                            <small>{item.from_seconds} с</small>
                          </div>
                        ))}
                      </div>
                    </div>
                  )}
                  <div className="chart-caption">
                    С начала задания · обновление каждые 3 секунды
                  </div>
                </section>
                <section className="card detail-card">
                  <h2>Параметры и время</h2>
                  <dl>
                    <div>
                      <dt>Теги поиска</dt>
                      <dd>
                        <Tags tags={stats.job.tags} />
                      </dd>
                    </div>
                    <div>
                      <dt>Начало</dt>
                      <dd>{dateTime(stats.job.started_at)}</dd>
                    </div>
                    <div>
                      <dt>Завершение</dt>
                      <dd>{dateTime(stats.job.finished_at)}</dd>
                    </div>
                    <div>
                      <dt>Длительность</dt>
                      <dd>{stats.duration_seconds.toFixed(1)} с</dd>
                    </div>
                    <div>
                      <dt>Среднее время запроса</dt>
                      <dd>
                        {analytics?.available && analytics.updated_at
                          ? `${analytics.average_request_ms.toFixed(0)} мс`
                          : '—'}
                      </dd>
                    </div>
                    <div>
                      <dt>Максимальное время</dt>
                      <dd>
                        {analytics?.available && analytics.updated_at
                          ? `${analytics.max_request_ms} мс`
                          : '—'}
                      </dd>
                    </div>
                  </dl>
                  {stats.job.error_message && <Notice error>{stats.job.error_message}</Notice>}
                </section>
              </div>
              <section className="card">
                <div className="card-title-row">
                  <div>
                    <h2>Журнал ошибок запросов</h2>
                    <p>Последние 20 событий задания</p>
                  </div>
                  <span className="muted">
                    {analytics?.updated_at
                      ? `События до ${dateTime(analytics.updated_at)}`
                      : 'Ожидаем события'}
                  </span>
                </div>
                {analytics?.errors.length ? (
                  <div className="table-scroll">
                    <table>
                      <thead>
                        <tr>
                          <th>Время</th>
                          <th>Объект</th>
                          <th>HTTP</th>
                          <th>Сообщение</th>
                        </tr>
                      </thead>
                      <tbody>
                        {analytics.errors.map((error, index) => (
                          <tr key={`${error.occurred_at}-${index}`}>
                            <td>{dateTime(error.occurred_at)}</td>
                            <td>{error.entity_id}</td>
                            <td>{error.http_status || 'Сеть'}</td>
                            <td>{error.message}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                ) : (
                  <div className="no-errors">
                    {analytics?.available
                      ? '✓ Ошибок запросов не зафиксировано'
                      : 'Журнал станет доступен после восстановления аналитики'}
                  </div>
                )}
              </section>
            </>
          )}
        </>
      )}
    </>
  )
}
