import { useId, useState } from 'react'

export function AlgorithmHint({ mode }: { mode: string }) {
  const [open, setOpen] = useState(false)
  const id = useId()
  return <span className="algorithm-hint"
    onMouseEnter={() => setOpen(true)}
    onMouseLeave={(event) => { if (!event.currentTarget.contains(document.activeElement)) setOpen(false) }}
    onFocus={() => setOpen(true)}
    onBlur={() => setOpen(false)}
    onKeyDown={(event) => { if (event.key === 'Escape') { setOpen(false); event.stopPropagation() } }}
  >
    <button className="algorithm-hint-trigger" type="button" aria-describedby={open ? id : undefined} onClick={() => setOpen(true)}>Алгоритм</button>
    {open && <span className="algorithm-hint-popup" id={id} role="tooltip">
      {mode === 'graph' ? <>
        <strong>Как ищутся контакты</strong>
        <span>1. По запросам выбираем до N уникальных исполнителей из поиска SoundCloud. Это поиск профилей, а не проверка тегов их треков.</span>
        <span>2. У каждого смотрим до M первых доступных треков. Добавляем авторов комментариев к ним и подписчиков исходного исполнителя.</span>
        <span>3. Проверяем исходных исполнителей и найденных людей: ищем Telegram в описании и внешних ссылках профиля, убираем повторы.</span>
        <span>4. Останавливаемся при достижении лимита людей или исчерпании профилей. Дальше по комментаторам и подписчикам не углубляемся.</span>
        <span>Если включена проверка тега, Telegram сохраняется только при наличии собственного трека хотя бы с одним из введённых тегов. Все проверенные люди учитываются в лимите.</span>
      </> : <>
        <strong>Поиск по тегам треков</strong>
        <span>Ищем треки по введённым тегам и проверяем точное совпадение хотя бы одного тега без учёта регистра.</span>
        <span>У авторов подходящих треков ищем Telegram в описании и внешних ссылках профиля. Комментаторов и подписчиков не обходим.</span>
        <span>Поиск заканчивается при достижении лимита обработанных треков или исчерпании выдачи.</span>
      </>}
    </span>}
  </span>
}
