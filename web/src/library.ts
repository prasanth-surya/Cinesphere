import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, type Title } from './api'

export interface Entry extends Title {
  added_at: string
  watched_at: string | null
}

export interface Rating {
  kind: string
  tmdb_id: number
  stars: number
  note: string
  rated_at: string
}

export function useWatchlist(enabled = true) {
  return useQuery({ queryKey: ['watchlist'], queryFn: () => api.get<Entry[]>('/api/watchlist'), enabled })
}

export function useRatings(enabled = true) {
  return useQuery({ queryKey: ['ratings'], queryFn: () => api.get<Rating[]>('/api/ratings'), enabled })
}

function useRefresh(keys: string[][]) {
  const qc = useQueryClient()
  return () => keys.forEach((k) => qc.invalidateQueries({ queryKey: k }))
}

export function useWatchlistActions() {
  const refresh = useRefresh([['watchlist']])
  const add = useMutation({
    mutationFn: (t: { kind: string; id: number }) => api.put(`/api/watchlist/${t.kind}/${t.id}`),
    onSuccess: refresh,
  })
  const remove = useMutation({
    mutationFn: (t: { kind: string; id: number }) => api.del(`/api/watchlist/${t.kind}/${t.id}`),
    onSuccess: refresh,
  })
  const watched = useMutation({
    mutationFn: (t: { kind: string; id: number; watched: boolean }) =>
      api.put(`/api/watchlist/${t.kind}/${t.id}/watched`, { watched: t.watched }),
    onSuccess: refresh,
  })
  return { add, remove, watched }
}

export function useRate() {
  const refresh = useRefresh([['ratings']])
  const rate = useMutation({
    mutationFn: (t: { kind: string; id: number; stars: number; note?: string }) =>
      api.put<Rating>(`/api/ratings/${t.kind}/${t.id}`, { stars: t.stars, note: t.note ?? '' }),
    onSuccess: refresh,
  })
  const unrate = useMutation({
    mutationFn: (t: { kind: string; id: number }) => api.del(`/api/ratings/${t.kind}/${t.id}`),
    onSuccess: refresh,
  })
  return { rate, unrate }
}
