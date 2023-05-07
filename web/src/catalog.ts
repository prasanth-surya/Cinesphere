import { useQuery } from '@tanstack/react-query'
import { api, type Page, type Title } from './api'

export interface Genre {
  id: number
  name: string
}

export interface Language {
  iso_639_1: string
  english_name: string
  name: string
}

export function useGenres() {
  return useQuery({
    queryKey: ['genres'],
    queryFn: () => api.get<Record<'movie' | 'tv', Genre[]>>('/api/catalog/genres'),
    staleTime: Infinity,
  })
}

export function useLanguages() {
  return useQuery({
    queryKey: ['languages'],
    queryFn: () => api.get<Language[]>('/api/catalog/languages'),
    staleTime: Infinity,
  })
}

export interface BrowseFilters {
  kind: 'movie' | 'tv'
  genres: number[]
  language: string
  year: string
  sort: 'popular' | 'rating' | 'newest'
  page: number
  q: string
}

export function useBrowse(f: BrowseFilters) {
  const params = new URLSearchParams()
  if (f.q) {
    params.set('q', f.q)
    if (f.page > 1) params.set('page', String(f.page))
  } else {
    if (f.genres.length) params.set('genres', f.genres.join(','))
    if (f.language) params.set('language', f.language)
    if (f.year) params.set('year', f.year)
    if (f.sort !== 'popular') params.set('sort', f.sort)
    if (f.page > 1) params.set('page', String(f.page))
  }
  const path = f.q ? `/api/catalog/${f.kind}/search?${params}` : `/api/catalog/${f.kind}?${params}`
  return useQuery({
    queryKey: ['browse', path],
    queryFn: () => api.get<Page>(path),
    placeholderData: (prev) => prev,
  })
}

export function useTitle(kind: string, id: string) {
  return useQuery({
    queryKey: ['title', kind, id],
    queryFn: () => api.get<Title>(`/api/catalog/${kind}/${id}`),
  })
}

// Common languages first; the rest alphabetically after them.
const featured = ['en', 'hi', 'te', 'ta', 'ml', 'kn', 'ko', 'ja', 'es', 'fr']

export function orderLanguages(langs: Language[]) {
  const first = featured.map((c) => langs.find((l) => l.iso_639_1 === c)).filter(Boolean) as Language[]
  const rest = langs.filter((l) => !featured.includes(l.iso_639_1))
  return [...first, ...rest]
}

// The common ones for the onboarding step, plus any the person already chose.
export function featuredLanguages(langs: Language[], chosen: string[]) {
  return langs.filter((l) => featured.includes(l.iso_639_1) || chosen.includes(l.iso_639_1))
}
