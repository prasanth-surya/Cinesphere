import { useQuery } from '@tanstack/react-query'
import { api } from './api'

export interface Art {
  genres: Record<string, string>
  moods: Record<string, string>
  styles: Record<string, string>
  complete: boolean
}

// A backdrop for every genre, mood and style tile. A full set is kept for
// the session; one with holes (the API is still warming up, or TMDB
// refused a burst) is asked for again shortly, so tiles fill in.
export function useArt() {
  return useQuery({
    queryKey: ['art'],
    queryFn: () => api.get<Art>('/api/art'),
    staleTime: (q) => (q.state.data?.complete ? 60 * 60 * 1000 : 20 * 1000),
    refetchInterval: (q) => (q.state.data && !q.state.data.complete ? 20 * 1000 : false),
  })
}
