import { useState } from 'react'

export type Audience = { min: string; max: string; sort: string }
export const defaultAudience: Audience = { min: '', max: '', sort: 'name' }

export function FollowerFilters({ value, onChange }: { value: Audience; onChange: (value: Audience) => void }) {
  const [draft, setDraft] = useState(value)
  const invalid = draft.min !== '' && draft.max !== '' && Number(draft.min) > Number(draft.max)
  return (
    <form className="audience-filters" onSubmit={(event) => {
      event.preventDefault()
      if (!invalid) onChange(draft)
    }}>
      <label>
        Подписчики от
        <input type="number" min="0" step="1" value={draft.min}
          onChange={(event) => setDraft({ ...draft, min: event.target.value })} />
      </label>
      <label>
        Подписчики до
        <input type="number" min="0" step="1" value={draft.max}
          onChange={(event) => setDraft({ ...draft, max: event.target.value })} />
      </label>
      <label>
        Сортировка
        <select value={draft.sort} onChange={(event) => setDraft({ ...draft, sort: event.target.value })}>
          <option value="name">По имени</option>
          <option value="followers_asc">Сначала меньше подписчиков</option>
          <option value="followers_desc">Сначала больше подписчиков</option>
        </select>
      </label>
      <button className="button secondary" type="submit" disabled={invalid}>Применить</button>
      {invalid && <span role="alert">Значение «от» не должно превышать «до».</span>}
    </form>
  )
}
