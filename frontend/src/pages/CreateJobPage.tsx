import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../lib/api'
import { ErrorNotice, PageTitle } from '../components/UI'

export default function CreateJobPage() {
  const [tags, setTags] = useState<string[]>([])
  const [input, setInput] = useState('')
  const [limit, setLimit] = useState('100')
  const [mode, setMode] = useState('graph')
  const [seeds, setSeeds] = useState('5')
  const [tracksPerArtist, setTracksPerArtist] = useState('3')
  const [profileLimit, setProfileLimit] = useState('100')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [savedId, setSavedId] = useState('')
  const navigate = useNavigate()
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
      (mode === 'graph' && (!Number.isInteger(Number(seeds)) || Number(seeds) < 1 || Number(seeds) > 100 || !Number.isInteger(Number(tracksPerArtist)) || Number(tracksPerArtist) < 1 || Number(tracksPerArtist) > 20 || !Number.isInteger(Number(profileLimit)) || Number(profileLimit) < 1 || Number(profileLimit) > 100000))
    ) {
      setError(mode === 'graph' ? 'Укажите 1–10 запросов, 1–100 исполнителей, 1–20 треков на исполнителя и лимит от 1 до 100 000 человек' : 'Укажите от 1 до 10 тегов и целый лимит от 1 до 1000 треков')
      return
    }
    setBusy(true)
    setError('')
    try {
      const job = savedId ? { id: savedId } : await api.createJob(selected, amount, mode === 'graph' ? { seed_artist_limit: Number(seeds), tracks_per_artist: Number(tracksPerArtist), profile_limit: Number(profileLimit) } : undefined)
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
      <PageTitle title="Создание задания" />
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
          <select id="crawl-mode" value={mode} onChange={(event) => setMode(event.target.value)}>
            <option value="graph">Исполнители → комментаторы и подписчики</option>
            <option value="tracks">По тегам треков</option>
          </select>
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
              placeholder="Добавить тег…"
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
            <div className="limit-input"><input id="seed-limit" type="number" min="1" max="100" step="1" value={seeds} onChange={(event)=>setSeeds(event.target.value)} /></div>
            <label htmlFor="tracks-per-artist" className="label-spaced">Треков на исполнителя (M)</label>
            <div className="limit-input"><input id="tracks-per-artist" type="number" min="1" max="20" step="1" value={tracksPerArtist} onChange={(event)=>setTracksPerArtist(event.target.value)} /></div>
            <label htmlFor="profile-limit" className="label-spaced">Максимум обрабатываемых людей</label>
            <div className="limit-input"><input id="profile-limit" type="number" min="1" max="100000" step="1" value={profileLimit} onChange={(event)=>setProfileLimit(event.target.value)} /></div>
            <p className="field-help">От 1 до 100 000 человек суммарно: исходные исполнители, комментаторы и подписчики. Профили без Telegram и ошибки проверки тоже учитываются.</p>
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
