import { FollowerFilters, defaultAudience, type Audience } from '../components/FollowerFilters'
import { Fragment, useState } from 'react'
import { Link } from 'react-router-dom'
import { query, type Artist, type Page, type Track } from '../lib/api'
import { useResource, useSelectedJob } from '../lib/hooks'
import {
  Empty,
  ErrorNotice,
  ExternalLink,
  JobSelector,
  NoJobs,
  PageTitle,
  Pagination,
  Tags,
} from '../components/UI'

function Tracks({ jobId, artistId, tag }: { jobId: string; artistId: string; tag: string }) {
  const [page, setPage] = useState(1)
  const resource = useResource<Page<Track>>(
    `/jobs/${jobId}/artists/${artistId}/tracks?${query({ tag, page })}`,
    3000,
  )
  return (
    <div className="tracks-panel">
      <div className="eyebrow">НАЙДЕННЫЕ ТРЕКИ</div>
      {resource.error && <ErrorNotice message={resource.error} retry={resource.refresh} />}
      {!resource.data && !resource.error && <p role="status">Загружаем треки…</p>}
      {resource.data?.items.map((track) => (
        <div className="track-row" key={track.id}>
          <span className="track-icon">♫</span>
          <div>
            <ExternalLink href={track.url}>{track.title}</ExternalLink>
            <Tags tags={track.tags} />
          </div>
        </div>
      ))}
      {resource.data && resource.data.total > 20 && (
        <Pagination page={page} total={resource.data.total} onChange={setPage} />
      )}
    </div>
  )
}

export default function CatalogPage() {
  const selected = useSelectedJob()
  const [tag, setTag] = useState('')
  const [audience, setAudience] = useState<Audience>(defaultAudience)
  const [hasContact, setHasContact] = useState('')
  const [page, setPage] = useState(1)
  const [expanded, setExpanded] = useState('')
  const resource = useResource<Page<Artist>>(
    selected.jobId
      ? `/jobs/${selected.jobId}/artists?${query({ tag, has_contact: hasContact, min_followers:audience.min, max_followers:audience.max, sort:audience.sort, page })}`
      : null,
    2000,
  )
  const changeJob = (id: string) => {
    selected.select(id)
    setAudience(defaultAudience)
    setTag('')
    setHasContact('')
    setPage(1)
    setExpanded('')
  }
  return (
    <>
      <PageTitle title="Исполнители и треки" />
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
            onChange={changeJob}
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
                    setExpanded('')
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
              <label>
                Контакт Telegram
                <select
                  value={hasContact}
                  onChange={(event) => {
                    setHasContact(event.target.value)
                    setPage(1)
                  }}
                >
                  <option value="">Все исполнители</option>
                  <option value="true">С контактом</option>
                  <option value="false">Без контакта</option>
                </select>
              </label>
              <FollowerFilters key={selected.jobId} value={audience} onChange={(value)=>{setAudience(value);setPage(1);setExpanded('')}} />
              <span className="results-count">{resource.data?.total ?? '—'} исполнителей</span>
            </div>
            {!resource.data ? (
              !resource.error && (
                <div className="loading" role="status">
                  Загружаем исполнителей…
                </div>
              )
            ) : !resource.data.items.length ? (
              <Empty title="Исполнители пока не найдены" />
            ) : (
              <div className="table-scroll">
                <table className="catalog-table">
                  <thead>
                    <tr>
                      <th>Исполнитель</th>
                      <th>Подписчики SC</th>
                      <th>{selected.job?.crawl_mode === 'graph' ? 'Теги / запросы' : 'Музыкальные теги'}</th>
                      {selected.job?.crawl_mode === 'graph' && <th>Источник профиля</th>}
                      <th>Треки</th>
                      <th>Telegram</th>
                      <th />
                    </tr>
                  </thead>
                  <tbody>
                    {resource.data.items.map((artist) => (
                      <Fragment key={artist.id}>
                        <tr>
                          <td>
                            <div className="artist-cell">
                              <div className="avatar">{artist.alias.slice(0, 2).toUpperCase()}</div>
                              <div>
                                <strong>{artist.alias}</strong>
                                <small>
                                  <ExternalLink href={artist.profile_url}>
                                    Профиль SoundCloud
                                  </ExternalLink>
                                </small>
                              </div>
                            </div>
                          </td>
                          <td>{artist.followers_count?.toLocaleString('ru-RU') ?? '—'}</td>
                          <td>
                            <Tags tags={artist.tags} />
                          </td>
                          {selected.job?.crawl_mode === 'graph' && <td>{artist.origin_url ? <ExternalLink href={artist.origin_url}>{{ search: 'Из поиска', comment: 'Комментарий', follower: 'Подписчик' }[artist.origin_kind] || 'Источник'}</ExternalLink> : '—'}</td>}
                          <td>{artist.track_count}</td>
                          <td>
                            {artist.has_contact ? (
                              <Link
                                className="contact-found"
                                to={`/contacts?job=${selected.jobId}`}
                              >
                                Контакт найден ↗
                              </Link>
                            ) : (
                              <span className="muted">Не найден</span>
                            )}
                          </td>
                          <td>
                            <button
                              className="text-button"
                              aria-expanded={expanded === artist.id}
                              onClick={() => setExpanded(expanded === artist.id ? '' : artist.id)}
                            >
                              {expanded === artist.id ? 'Скрыть ↑' : 'Треки ↓'}
                            </button>
                          </td>
                        </tr>
                        {expanded === artist.id && (
                          <tr>
                            <td colSpan={selected.job?.crawl_mode === 'graph' ? 7 : 6} className="expanded-cell">
                              <Tracks
                                key={`${selected.jobId}-${artist.id}-${tag}`}
                                jobId={selected.jobId}
                                artistId={artist.id}
                                tag={tag}
                              />
                            </td>
                          </tr>
                        )}
                      </Fragment>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
            {resource.data && (
              <Pagination
                page={page}
                total={resource.data.total}
                onChange={(value) => {
                  setPage(value)
                  setExpanded('')
                }}
              />
            )}
          </section>
        </>
      )}
    </>
  )
}
