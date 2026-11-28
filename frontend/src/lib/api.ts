export type Status = 'created' | 'running' | 'completed' | 'cancelled' | 'failed'
export type Job = {
  id: string
  status: Status
  tags: string[]
  track_limit: number
  crawl_mode: 'tracks' | 'graph'
  seed_artist_limit: number
  tracks_per_artist: number
  profile_limit: number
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

export async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const response = await fetch(`/api/v1${path}`, {
    ...options,
    headers: { 'Content-Type': 'application/json', ...options.headers },
  })
  if (!response.ok) {
    const body = await response.json().catch(() => null)
    throw new Error(body?.error?.message || `Ошибка сервера (${response.status})`)
  }
  return response.json() as Promise<T>
}

export function query(params: Record<string, string | number | undefined>): string {
  const values = new URLSearchParams()
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== '') values.set(key, String(value))
  })
  return values.toString()
}

export const api = {
  createJob: (tags: string[], limit: number, graph?: { seed_artist_limit: number; tracks_per_artist: number; profile_limit: number }) =>
    request<Job>('/jobs', { method: 'POST', body: JSON.stringify(graph ? { tags, crawl_mode: 'graph', ...graph } : { tags, track_limit: limit }) }),
  startJob: (id: string) => request<Job>(`/jobs/${id}/start`, { method: 'POST' }),
  cancelJob: (id: string) => request<Job>(`/jobs/${id}/cancel`, { method: 'POST' }),
}
