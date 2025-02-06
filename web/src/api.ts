export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method,
    credentials: 'include',
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (res.status === 204) return undefined as T
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new ApiError(res.status, data.error ?? 'Something went wrong')
  return data as T
}

export const api = {
  get: <T>(path: string) => request<T>('GET', path),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, body),
  put: <T>(path: string, body?: unknown) => request<T>('PUT', path, body),
  del: <T>(path: string, body?: unknown) => request<T>('DELETE', path, body),
}

export interface User {
  id: number
  email: string
  name: string
}

export interface Title {
  id: number
  kind: 'movie' | 'tv'
  title: string
  original_title: string
  original_language: string
  overview: string
  poster_path: string
  backdrop_path: string
  release_date: string
  genre_ids: number[]
  popularity: number
  vote_average: number
  vote_count: number
  hidden?: boolean
  certification?: string
}

export interface Page {
  page: number
  hidden?: number
  total_pages: number
  total_results: number
  results: Title[]
}

export const poster = (path: string, size = 'w342') =>
  path ? `https://image.tmdb.org/t/p/${size}${path}` : ''

export const year = (date: string) => (date ? date.slice(0, 4) : '')
