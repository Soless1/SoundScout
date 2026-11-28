import { createContext, useContext, useEffect, useState, type ReactNode } from 'react'
import { loginSession, logoutSession, refreshSession, request, type SearchLimits, type User } from './api'

type AuthState = {
  user: User | null
  limits: SearchLimits | null
  loading: boolean
  error: string
  signIn: (login: string, password: string, register: boolean) => Promise<void>
  signOut: () => Promise<void>
  reload: () => Promise<void>
}

const AuthContext = createContext<AuthState | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [limits, setLimits] = useState<SearchLimits | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const reload = async () => {
    const result = await request<{ user: User; limits: SearchLimits }>('/auth/me')
    setUser(result.user)
    setLimits(result.limits)
  }
  useEffect(() => {
    let disposed = false
    const changed = (event: Event) => {
      const next = (event as CustomEvent<User | null>).detail
      setUser(next)
      if (!next) setLimits(null)
    }
    window.addEventListener('soundscout-session', changed)
    refreshSession()
      .then(() => { if (!disposed) return reload() })
      .catch((failure) => { if (!disposed) setError(failure instanceof Error ? failure.message : 'Не удалось восстановить сессию') })
      .finally(() => { if (!disposed) setLoading(false) })
    return () => {
      disposed = true
      window.removeEventListener('soundscout-session', changed)
    }
  }, [])
  useEffect(() => {
    if (!user) return
    const timer = window.setInterval(() => { void reload().catch(() => {}) }, 30000)
    return () => window.clearInterval(timer)
  }, [user?.id])
  const signIn = async (login: string, password: string, register: boolean) => {
    await loginSession(login, password, register)
    setError('')
    await reload()
  }
  const signOut = async () => {
    await logoutSession()
    setError('')
  }
  return <AuthContext.Provider value={{ user, limits, loading, error, signIn, signOut, reload }}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const value = useContext(AuthContext)
  if (!value) throw new Error('AuthProvider is required')
  return value
}
