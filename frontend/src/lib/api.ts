export type Status = 'created' | 'running' | 'completed' | 'cancelled' | 'failed'
export type Job = {
  id: string
  user_id: string
  status: Status
  tags: string[]
  track_limit: number
  crawl_mode: 'tracks' | 'graph'
  seed_artist_limit: number
  tracks_per_artist: number
  profile_limit: number
  require_tagged_track: boolean
  processed_profiles: number
  failed_profiles: number
  created_at: string
  started_at: string | null
  finished_at: string | null
  completion_reason: string
  error_message: string
  processed_tracks: number
  matched_tracks: number
  found_artists: number
  found_contacts: number
}
export type Page<T> = { items: T[]; total: number; page: number; page_size: number }
export type Artist = {
  origin_kind: string
  origin_url: string
  id: string
  alias: string
  profile_url: string
  tags: string[]
  track_count: number
  has_contact: boolean
  followers_count: number | null
}
export type Track = { id: string; title: string; url: string; tags: string[] }
export type Contact = {
  id: string
  artist_id: string
  followers_count: number | null
  alias: string
  url: string
  source_url: string
  discovered_at: string
  tags: string[]
}
export type Statistics = {
  job: Job
  duration_seconds: number
  analytics: {
    available: boolean
    request_errors: number
    average_request_ms: number
    max_request_ms: number
    updated_at: string
    intervals: { from_seconds: number; count: number }[]
    errors: { occurred_at: string; entity_id: string; http_status: number; message: string }[]
  }
}
export type Config = { source_mode: 'demo' | 'live' | 'browser'; workers: number }

export type User = { id: string; login: string; role: 'user' | 'admin'; blocked: boolean }
export type SearchLimits = { seed_limit: number; tracks_per_artist: number; profile_limit: number; concurrent_jobs: number }
export type Credentials = { access_token: string; expires_in: number; user: User }

let accessToken = ''
let refreshPending: Promise<Credentials> | null = null

function withSessionLock<T>(action: () => Promise<T>): Promise<T> {
  if (navigator.locks) return navigator.locks.request('soundscout-session', action)
  return action()
}

export function setSession(value: Credentials | null) {
  accessToken = value?.access_token || ''
  window.dispatchEvent(new CustomEvent('soundscout-session', { detail: value?.user || null }))
}

async function readResponse<T>(response: Response): Promise<T> {
  if (!response.ok) {
    const body = await response.json().catch(() => null)
    throw new Error(body?.error?.message || `Ошибка сервера (${response.status})`)
  }
  return response.json() as Promise<T>
}

export function refreshSession(): Promise<Credentials> {
  if (!refreshPending) {
    refreshPending = withSessionLock(() => fetch('/api/v1/auth/refresh', { method: 'POST', credentials: 'same-origin' })
      .then(async (response) => {
        if (response.status === 401 || response.status === 403) setSession(null)
        const result = await readResponse<Credentials>(response)
        setSession(result)
        return result
      }))
      .finally(() => { refreshPending = null })
  }
  return refreshPending
}

export function loginSession(login: string, password: string, register: boolean): Promise<Credentials> {
  return withSessionLock(async () => {
    const result = await request<Credentials>(register ? '/auth/register' : '/auth/login', {
      method: 'POST', body: JSON.stringify({ login, password }),
    })
    setSession(result)
    return result
  })
}

export function logoutSession(): Promise<void> {
  return withSessionLock(async () => {
    await request('/auth/logout', { method: 'POST' })
    setSession(null)
  })
}

export async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const send = () => {
    const headers = new Headers(options.headers)
    headers.set('Content-Type', 'application/json')
    if (accessToken) headers.set('Authorization', `Bearer ${accessToken}`)
    return fetch(`/api/v1${path}`, { ...options, credentials: 'same-origin', headers })
  }
  const previousToken = accessToken
  let response = await send()
  if (response.status === 401 && !['/auth/login', '/auth/register', '/auth/logout'].includes(path)) {
    if (!accessToken || previousToken === accessToken) await refreshSession()
    response = await send()
    if (response.status === 401) setSession(null)
  }
  return readResponse<T>(response)
}

export function query(params: Record<string, string | number | undefined>): string {
  const values = new URLSearchParams()
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== '') values.set(key, String(value))
  })
  return values.toString()
}

export const api = {
  createJob: (tags: string[], limit: number, graph?: { seed_artist_limit: number; tracks_per_artist: number; profile_limit: number; require_tagged_track: boolean }) =>
    request<Job>('/jobs', { method: 'POST', body: JSON.stringify(graph ? { tags, crawl_mode: 'graph', ...graph } : { tags, track_limit: limit }) }),
  startJob: (id: string) => request<Job>(`/jobs/${id}/start`, { method: 'POST' }),
  cancelJob: (id: string) => request<Job>(`/jobs/${id}/cancel`, { method: 'POST' }),
}
