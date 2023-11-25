import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, type Title } from './api'

export interface DiaryEntry {
  id: number
  kind: string
  tmdb_id: number
  watched_on: string
  note: string
  title: Title
}

export interface Review {
  kind: string
  tmdb_id: number
  stars: number
  review: string
  spoilers: boolean
  public: boolean
  rated_at: string
}

export interface Progress {
  tmdb_id: number
  status: string
  watched: [number, number][]
  started_at: string
  finished_at: string | null
}

export function useDiary(enabled = true, year = 0) {
  return useQuery({
    queryKey: ['diary', year],
    queryFn: () => api.get<DiaryEntry[]>(`/api/diary${year ? `?year=${year}` : ''}`),
    enabled,
  })
}

export function useDiaryActions() {
  const qc = useQueryClient()
  const refresh = () => {
    qc.invalidateQueries({ queryKey: ['diary'] })
    qc.invalidateQueries({ queryKey: ['watchlist'] })
    qc.invalidateQueries({ queryKey: ['home'] })
  }
  const log = useMutation({
    mutationFn: (e: { kind: string; tmdb_id: number; watched_on?: string; note?: string }) => api.post<DiaryEntry>('/api/diary', e),
    onSuccess: refresh,
  })
  const note = useMutation({
    mutationFn: (e: { id: number; note: string }) => api.put(`/api/diary/${e.id}`, { note: e.note }),
    onSuccess: refresh,
  })
  const remove = useMutation({ mutationFn: (id: number) => api.del(`/api/diary/${id}`), onSuccess: refresh })
  return { log, note, remove }
}

export function useReview(kind: string, id: number, enabled = true) {
  return useQuery({ queryKey: ['review', kind, id], queryFn: () => api.get<Review | null>(`/api/reviews/${kind}/${id}`), enabled })
}

export function useSaveReview(kind: string, id: number) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (r: { stars: number; review: string; spoilers: boolean; public: boolean }) => api.put<Review>(`/api/reviews/${kind}/${id}`, r),
    onSuccess: (r) => {
      qc.setQueryData(['review', kind, id], r)
      qc.invalidateQueries({ queryKey: ['ratings'] })
    },
  })
}

export function useProgress(showId: number, enabled = true) {
  return useQuery({ queryKey: ['progress', showId], queryFn: () => api.get<Progress>(`/api/shows/${showId}/progress`), enabled })
}

export function useProgressActions(showId: number) {
  const qc = useQueryClient()
  const refresh = () => {
    qc.invalidateQueries({ queryKey: ['progress', showId] })
    qc.invalidateQueries({ queryKey: ['home'] })
  }
  const episodes = useMutation({
    mutationFn: (e: { episodes: [number, number][]; watched: boolean }) => api.put(`/api/shows/${showId}/episodes`, e),
    onSuccess: refresh,
  })
  const status = useMutation({
    mutationFn: (status: string) => api.put(`/api/shows/${showId}/status`, { status }),
    onSuccess: refresh,
  })
  return { episodes, status }
}
