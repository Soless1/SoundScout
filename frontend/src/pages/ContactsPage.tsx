import { FollowerFilters, defaultAudience, type Audience } from '../components/FollowerFilters'
import { useState } from 'react'
import { query, type Contact, type Page } from '../lib/api'
import { useResource, useSelectedJob } from '../lib/hooks'
import {
  dateTime,
  Empty,
  ErrorNotice,
  ExternalLink,
  JobSelector,
  NoJobs,
  PageTitle,
  Pagination,
  Tags,
} from '../components/UI'

export default function ContactsPage() {
  const selected = useSelectedJob()
  const [tag, setTag] = useState('')
  const [audience, setAudience] = useState<Audience>(defaultAudience)
  const [page, setPage] = useState(1)
  const resource = useResource<Page<Contact>>(
    selected.jobId ? `/jobs/${selected.jobId}/contacts?${query({ tag, min_followers:audience.min, max_followers:audience.max, sort:audience.sort, page })}` : null,
    2000,
  )
  return (
    <>
      <PageTitle title="Контакты Telegram" />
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
            onChange={(id) => {
              selected.select(id)
              setAudience(defaultAudience)
              setTag('')
              setPage(1)
            }}
          />
          <section className="card">
            <div className="filters">
              <label>
                {selected.job?.crawl_mode === 'graph' ? 'Запрос поиска' : 'Музыкальный тег'}
                <select
                  value={tag}
                  onChange={(event) => {
                    setTag(event.target.value)
                    setPage(1)
                  }}
                >
                  <option value="">Все теги</option>
                  {selected.job?.tags.map((tag) => (
                    <option key={tag} value={tag}>
                      #{tag}
                    </option>
                  ))}
                </select>
              </label>
              <FollowerFilters key={selected.jobId} value={audience} onChange={(value)=>{setAudience(value);setPage(1)}} />
              <span className="results-count">{resource.data?.total ?? '—'} контактов</span>
            </div>
            {!resource.data ? (
              !resource.error && (
                <div className="loading" role="status">
                  Загружаем контакты…
                </div>
              )
            ) : !resource.data.items.length ? (
              <Empty title="Контакты пока не найдены">
                У исполнителей может не быть публичного Telegram для сотрудничества. Попробуйте
                другие теги.
              </Empty>
            ) : (
              <div className="table-scroll">
                <table>
                  <thead>
                    <tr>
                      <th>Исполнитель</th>
                      <th>Подписчики SC</th>
                      <th>Telegram</th>
                      <th>Теги</th>
                      <th>Источник</th>
                      <th>Найден</th>
                    </tr>
                  </thead>
                  <tbody>
                    {resource.data.items.map((contact) => (
                      <tr key={contact.id}>
                        <td>
                          <div className="artist-cell">
                            <div className="avatar">{contact.alias.slice(0, 2).toUpperCase()}</div>
                            <strong>{contact.alias}</strong>
                          </div>
                        </td>
                        <td>{contact.followers_count?.toLocaleString('ru-RU') ?? '—'}</td>
                        <td>
                          <ExternalLink href={contact.url}>
                            @{contact.url.split('/').slice(-1)[0]}
                          </ExternalLink>
                        </td>
                        <td>
                          <Tags tags={contact.tags} />
                        </td>
                        <td>
                          <ExternalLink href={contact.source_url}>Профиль</ExternalLink>
                        </td>
                        <td className="muted">{dateTime(contact.discovered_at)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
            {resource.data && (
              <Pagination page={page} total={resource.data.total} onChange={setPage} />
            )}
          </section>
        </>
      )}
    </>
  )
}
