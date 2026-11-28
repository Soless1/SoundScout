import { useEffect, useState } from 'react'
import { useAuth } from '../lib/auth'
import { useNavigate } from 'react-router-dom'
import { api } from '../lib/api'
import { ErrorNotice, PageTitle } from '../components/UI'
import { SearchHelp } from '../components/SearchHelp'
import { AlgorithmHint } from '../components/AlgorithmHint'

export default function CreateJobPage() {
  const auth = useAuth()
  const maxSeeds = auth.user?.role === 'admin' ? 100 : auth.limits?.seed_limit || 100
  const maxTracks = auth.user?.role === 'admin' ? 20 : auth.limits?.tracks_per_artist || 20
  const maxProfiles = auth.user?.role === 'admin' ? 100000 : auth.limits?.profile_limit || 1000
  const [tags, setTags] = useState<string[]>([])
  const [input, setInput] = useState('')
  const [limit, setLimit] = useState('100')
  const [mode, setMode] = useState('graph')
  const [seeds, setSeeds] = useState('5')
  const [tracksPerArtist, setTracksPerArtist] = useState('3')
  const [profileLimit, setProfileLimit] = useState('100')
  const [requireTaggedTrack, setRequireTaggedTrack] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [savedId, setSavedId] = useState('')
  const navigate = useNavigate()
  useEffect(() => {
    setSeeds((value) => String(Math.min(Number(value), maxSeeds)))
    setTracksPerArtist((value) => String(Math.min(Number(value), maxTracks)))
    setProfileLimit((value) => String(Math.min(Number(value), maxProfiles)))
  }, [maxSeeds, maxTracks, maxProfiles])
  const normalized = (value: string) =>
    value
      .split(',')
      .map((tag) => tag.trim().replace(/^#/, '').toLowerCase())
      .filter(Boolean)
  const addTags = () => {
    const next = [...new Set([...tags, ...normalized(input)])]
    if (next.length > 10) {
      setError('Можно указать не больше 10 тегов')
      return
    }
    setTags(next)
    setInput('')
    setError('')
  }
  const submit = async (start: boolean) => {
    if (busy) return
    const selected = [...new Set([...tags, ...normalized(input)])]
    const amount = Number(limit)
    if (
      !selected.length ||
      selected.length > 10 ||
      (mode === 'tracks' && (!Number.isInteger(amount) || amount < 1 || amount > 1000)) ||
      (mode === 'graph' && (!Number.isInteger(Number(seeds)) || Number(seeds) < 1 || Number(seeds) > maxSeeds || !Number.isInteger(Number(tracksPerArtist)) || Number(tracksPerArtist) < 1 || Number(tracksPerArtist) > maxTracks || !Number.isInteger(Number(profileLimit)) || Number(profileLimit) < 1 || Number(profileLimit) > maxProfiles))
    ) {
      setError(mode === 'graph' ? `Укажите 1–10 запросов, 1–${maxSeeds} исполнителей, 1–${maxTracks} треков на исполнителя и лимит от 1 до ${maxProfiles} человек` : 'Укажите от 1 до 10 тегов и целый лимит от 1 до 1000 треков')
      return
    }
    setBusy(true)
    setError('')
    try {
      const job = savedId ? { id: savedId } : await api.createJob(selected, amount, mode === 'graph' ? { seed_artist_limit: Number(seeds), tracks_per_artist: Number(tracksPerArtist), profile_limit: Number(profileLimit), require_tagged_track: requireTaggedTrack } : undefined)
      setSavedId(job.id)
      if (start) await api.startJob(job.id)
      navigate('/history', {
        state: { message: start ? `Задание №${job.id} запущено` : `Задание №${job.id} сохранено` },
      })
    } catch (error) {
      setError(error instanceof Error ? error.message : 'Не удалось создать задание')
    } finally {
      setBusy(false)
    }
  }
  return (
    <>
      <PageTitle title="Создание задания" action={<SearchHelp />} />
      <section className="card create-card">
        <div className="card-heading">
          <h2>Параметры поиска</h2>
        </div>
        {error && <ErrorNotice message={error} />}
        {savedId && (
          <div className="notice">
            Задание №{savedId} уже сохранено. Можно повторить запуск через историю.
          </div>
        )}
        <fieldset disabled={busy || !!savedId}>
          <label htmlFor="crawl-mode">Способ поиска</label>
          <div className="search-mode-row">
            <select id="crawl-mode" value={mode} onChange={(event) => setMode(event.target.value)}>
              <option value="graph">Исполнители → комментаторы и подписчики</option>
              <option value="tracks">По тегам треков</option>
            </select>
            <AlgorithmHint mode={mode} />
          </div>
          <label htmlFor="tags">
            {mode === 'graph' ? 'Поиск исполнителей' : 'Музыкальные теги'} <span className="required">*</span>
          </label>
          <div className="tag-input">
            <div className="tags removable">
              {tags.map((tag) => (
                <span key={tag}>
                  {tag}
                  <button
                    type="button"
                    aria-label={`Удалить ${tag}`}
                    onClick={() => setTags(tags.filter((value) => value !== tag))}
                  >
                    ×
                  </button>
                </span>
              ))}
            </div>
            <input
              id="tags"
              value={input}
              placeholder="Введите тег, например qwekiller"
              aria-describedby="tags-help"
              onChange={(event) => setInput(event.target.value)}
              onKeyDown={(event) => {
                if (event.key === 'Enter' || event.key === ',') {
                  event.preventDefault()
                  addTags()
                }
              }}
              onBlur={addTags}
            />
          </div>
          <p className="field-help" id="tags-help">
            {mode === 'graph' ? 'От 1 до 10 запросов поиска исполнителей. Enter или запятая — добавить.' : 'От 1 до 10 тегов. Enter или запятая — добавить тег. Поиск по любому из тегов, без учёта регистра.'}
          </p>
          {mode === 'graph' ? <>
            <label htmlFor="seed-limit" className="label-spaced">Исполнителей из поиска (N)</label>
            <div className="limit-input"><input id="seed-limit" type="number" min="1" max={maxSeeds} step="1" value={seeds} onChange={(event)=>setSeeds(event.target.value)} /></div>
            <label htmlFor="tracks-per-artist" className="label-spaced">Треков на исполнителя (M)</label>
            <div className="limit-input"><input id="tracks-per-artist" type="number" min="1" max={maxTracks} step="1" value={tracksPerArtist} onChange={(event)=>setTracksPerArtist(event.target.value)} /></div>
            <label htmlFor="profile-limit" className="label-spaced">Максимум обрабатываемых людей</label>
            <div className="limit-input"><input id="profile-limit" type="number" min="1" max={maxProfiles} step="1" value={profileLimit} onChange={(event)=>setProfileLimit(event.target.value)} /></div>
            <p className="field-help">От 1 до {maxProfiles.toLocaleString('ru-RU')} человек суммарно: исходные исполнители, комментаторы и подписчики. Профили без Telegram и ошибки проверки тоже учитываются.</p>
            <label className="search-checkbox" htmlFor="require-tagged-track">
              <input id="require-tagged-track" type="checkbox" checked={requireTaggedTrack} onChange={(event) => setRequireTaggedTrack(event.target.checked)} aria-describedby="require-tagged-track-help" />
              Проверить, что у контактов есть трек с таким тегом
            </label>
            <p className="field-help" id="require-tagged-track-help">
              Если включено, Telegram-контакт добавляется только при наличии у человека собственного трека хотя бы с одним из введённых тегов. Ищем точное совпадение тега без учёта регистра, до первого совпадения или конца доступных треков. Эта проверка не ограничена M и может замедлить поиск. Все проверенные люди учитываются в лимите, даже если подходящего трека нет.
            </p>
          </> : <>
          <label htmlFor="limit" className="label-spaced">
            Максимум обрабатываемых треков <span className="required">*</span>
          </label>
          <div className="limit-input">
            <input
              id="limit"
              type="number"
              min="1"
              max="1000"
              step="1"
              value={limit}
              aria-describedby="limit-help"
              onChange={(event) => setLimit(event.target.value)}
            />
          </div>
          <p className="field-help" id="limit-help">
            Целое число от 1 до 1000.
          </p>
          </>}
        </fieldset>
        <div className="form-actions">
          <button
            className="button primary"
            disabled={busy || !!savedId}
            onClick={() => void submit(true)}
          >
            {busy ? 'Сохраняем…' : 'Запустить поиск'}
          </button>
          <button
            className="button secondary"
            disabled={busy || !!savedId}
            onClick={() => void submit(false)}
          >
            Сохранить задание
          </button>
          {savedId && (
            <button className="text-button" onClick={() => navigate('/history')}>
              Открыть историю →
            </button>
          )}
        </div>
      </section>
    </>
  )
}
