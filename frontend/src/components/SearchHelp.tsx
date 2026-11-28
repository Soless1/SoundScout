import { useRef } from 'react'

export function SearchHelp() {
  const dialog = useRef<HTMLDialogElement>(null)
  return <>
    <button className="button search-help-button" type="button" aria-haspopup="dialog" onClick={() => dialog.current?.showModal()}>
      <span aria-hidden="true">?</span>
      Зачем это надо и что это делает?
    </button>
    <dialog ref={dialog} className="search-help-dialog" aria-labelledby="search-help-title">
      <h2 id="search-help-title">Зачем нужен SoundScout</h2>
      <p>Допустим, ты битмейкер и пишешь биты в стиле madk1d. Ты хочешь предложить их исполнителям, которые делают похожую музыку, но пока не знаешь, кого искать и куда им написать.</p>
      <p>SoundScout помогает собрать таких кандидатов в SoundCloud и найти их публичные Telegram-контакты.</p>
      <ol>
        <li>Вводишь имя исполнителя или тег, например <strong>madk1d</strong> или <strong>qwekiller</strong>.</li>
        <li>Приложение находит исходных исполнителей, смотрит выбранное количество их треков и добавляет в проверку комментаторов и подписчиков. Так можно найти людей из близкого музыкального круга.</li>
        <li>В описаниях и внешних ссылках профилей ищет Telegram. Если включить проверку тега, контакт попадёт в список только при наличии у человека собственного трека с указанным тегом.</li>
        <li>Ты открываешь результаты, слушаешь треки и выбираешь, кому предложить свои биты. Фильтр по подписчикам помогает искать исполнителей подходящего масштаба.</li>
      </ol>
      <p className="field-help">Подписка или комментарий сами по себе не подтверждают, что человек пишет похожую музыку. SoundScout собирает кандидатов и контакты; решение, кому написать, остаётся за тобой. Сообщения в Telegram приложение не отправляет.</p>
      <form method="dialog"><button className="button primary" type="submit">Понятно</button></form>
    </dialog>
  </>
}
