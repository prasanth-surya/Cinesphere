import { useQuery } from '@tanstack/react-query'
import { api } from './api'

export interface Art {
  genres: Record<string, string>
  moods: Record<string, string>
  styles: Record<string, string>
}

// A backdrop for every genre, mood and style tile. Cached for the session.
export function useArt() {
  return useQuery({ queryKey: ['art'], queryFn: () => api.get<Art>('/api/art'), staleTime: 60 * 60 * 1000 })
}
