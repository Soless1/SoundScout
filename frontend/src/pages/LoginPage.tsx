import { useState, type FormEvent } from 'react'
import { ErrorNotice } from '../components/UI'
import { ThemeToggle } from '../components/ThemeToggle'
import { useAuth } from '../lib/auth'

export default function LoginPage() {
  const auth = useAuth()
  const [register, setRegister] = useState(false)
  const [login, setLogin] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const submit = async (event: FormEvent) => {
    event.preventDefault()
    if (busy) return
    setError('')
    if (register) {
      const passwordLength = new TextEncoder().encode(password).length
      if (passwordLength < 12) {
        setError('Пароль слишком короткий. Введите более длинный пароль.')
        return
      }
      if (passwordLength > 72) {
        setError('Пароль слишком длинный. Введите более короткий пароль.')
        return
      }
    }
    setBusy(true)
    try {
      await auth.signIn(login, password, register)
    } catch (failure) {
      setError(failure instanceof Error ? failure.message : 'Не удалось войти')
    } finally {
      setBusy(false)
    }
  }
  return <main className="auth-page">
    <div className="auth-theme"><ThemeToggle /></div>
    <section className="card auth-card">
      <div className="brand"><img className="brand-mark" src="/logo.svg" alt="" width="34" height="34" /><span>SoundScout</span></div>
      <h1>{register ? 'Регистрация' : 'Вход'}</h1>
      {error && <ErrorNotice message={error} />}
      <form onSubmit={(event) => void submit(event)}>
        <fieldset disabled={busy}>
          <label htmlFor="login">Логин</label>
          <input id="login" autoComplete="username" required minLength={3} maxLength={64} pattern="[A-Za-z0-9][A-Za-z0-9_.\-]{2,63}" value={login} onChange={(event) => setLogin(event.target.value)} />
          {register && <p className="field-help">3–64 символа: латинские буквы, цифры, точка, дефис и подчёркивание.</p>}
          <label htmlFor="password" className="label-spaced">Пароль</label>
          <input id="password" type="password" autoComplete={register ? 'new-password' : 'current-password'} required value={password} onChange={(event) => setPassword(event.target.value)} />
        </fieldset>
        <button className="button primary" disabled={busy} type="submit">{busy ? 'Подождите…' : register ? 'Создать аккаунт' : 'Войти'}</button>
      </form>
      <button className="text-button" disabled={busy} onClick={() => { setRegister(!register); setError(''); setPassword('') }}>{register ? 'Уже есть аккаунт? Войти' : 'Создать аккаунт'}</button>
    </section>
  </main>
}
