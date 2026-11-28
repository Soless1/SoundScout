import { useCallback, useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { request, type Job, type Page } from './api'

export function useResource<T>(path: string | null, interval = 0) {
  const [data, setData] = useState<T | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const [revision, setRevision] = useState(0)
  const refresh = useCallback(() => setRevision((value) => value + 1), [])
  useEffect(() => {
    setData(null)
    setError('')
    if (!path) {
      setLoading(false)
      return
    }
    let disposed = false
    const controller = new AbortController()
    let timer: ReturnType<typeof setTimeout> | undefined
    const load = async () => {
      setLoading(true)
      try {
        const result = await request<T>(path, { signal: controller.signal })
        if (!disposed) {
          setData(result)
          setError('')
        }
      } catch (error) {
        if (!disposed)
          setError(error instanceof Error ? error.message : 'Не удалось загрузить данные')
      } finally {
        if (!disposed) {
          setLoading(false)
          if (interval) timer = setTimeout(load, interval)
        }
      }
    }
    void load()
    return () => {
      disposed = true
      controller.abort()
      clearTimeout(timer)
    }
  }, [path, interval, revision])
  return { data, error, loading, refresh }
}

export function useSelectedJob() {
  const [params, setParams] = useSearchParams()
  const jobId = params.get('job') || ''
  const jobs = useResource<Page<Job>>('/jobs?page_size=50', 3000)
  const select = (id: string) => {
    setParams(id ? { job: id } : {}, { replace: true })
  }
  useEffect(() => {
    if (!jobId && jobs.data?.items.length)
      setParams({ job: jobs.data.items[0].id }, { replace: true })
  }, [jobId, jobs.data, setParams])
  const job = useResource<Job>(jobId ? `/jobs/${jobId}` : null, 2000)
  return { jobId, job: job.data, jobs, select, error: job.error || jobs.error }
}
