import { useQuery } from '@tanstack/react-query'
import { api, type Page, type Title } from './api'

export interface PersonHit {
  id: number
  name: string
  known_for: string
  profile_path: string
  popularity: number
}

export interface SearchHits {
  movies: Title[]
  tv: Title[]
  people: PersonHit[]
}

// Movies, series and people for one query, asked together.
export function useSearchAll(q: string, limit = 20) {
  return useQuery({
    queryKey: ['search-all', q, limit],
    queryFn: async (): Promise<SearchHits> => {
      const enc = encodeURIComponent(q)
      const [movies, tv, people] = await Promise.all([
        api.get<Page>(`/api/catalog/movie/search?q=${enc}`),
        api.get<Page>(`/api/catalog/tv/search?q=${enc}`),
        api.get<PersonHit[]>(`/api/people/search?q=${enc}`),
      ])
      // TMDB ranks by name match; the well-known one should come first.
      const byPop = (a: Title, b: Title) => b.popularity - a.popularity
      return {
        movies: [...movies.results].sort(byPop).slice(0, limit),
        tv: [...tv.results].sort(byPop).slice(0, limit),
        people: [...people].sort((a, b) => b.popularity - a.popularity).slice(0, Math.min(8, limit)),
      }
    },
    enabled: q.trim().length > 1,
    placeholderData: (prev) => prev,
  })
}

// The last few things typed into search, kept in the browser.
const key = 'cs_recent_searches'

export const recentSearches = (): string[] => {
  try {
    return JSON.parse(localStorage.getItem(key) ?? '[]')
  } catch {
    return []
  }
}

export const rememberSearch = (q: string) => {
  const term = q.trim()
  if (!term) return
  const next = [term, ...recentSearches().filter((r) => r.toLowerCase() !== term.toLowerCase())].slice(0, 6)
  localStorage.setItem(key, JSON.stringify(next))
}

export const forgetSearch = (q: string) => {
  localStorage.setItem(key, JSON.stringify(recentSearches().filter((r) => r !== q)))
}
