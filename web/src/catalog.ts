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
  from: string
  to: string
  rating: string
  runtime: string
  hidden: boolean
  sort: 'popular' | 'rating' | 'newest'
  page: number
  q: string
}

// TMDB's ready lists: what the bar's menus open.
export const listNames: Record<string, string> = {
  popular: 'Popular',
  now_playing: 'Now playing',
  upcoming: 'Upcoming',
  top_rated: 'Top rated',
  airing_today: 'Airing today',
  on_the_air: 'On TV',
}

export function useList(kind: 'movie' | 'tv', list: string, page: number) {
  return useQuery({
    queryKey: ['list', kind, list, page],
    queryFn: () => api.get<Page>(`/api/lists/${kind}/${list}${page > 1 ? `?page=${page}` : ''}`),
    enabled: list !== '',
    placeholderData: (prev) => prev,
  })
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
    if (f.from) params.set('from', f.from)
    if (f.to) params.set('to', f.to)
    if (f.rating) params.set('rating', f.rating)
    if (f.runtime && f.kind === 'movie') params.set('runtime', f.runtime)
    if (f.hidden) params.set('reach', 'hidden')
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

export interface Person {
  id: number
  name: string
  role: string
  profile_path: string
}

export interface Provider {
  provider_name: string
  logo_path: string
}

export interface Season {
  season_number: number
  name: string
  episode_count: number
  air_date: string
  poster_path: string
}

export interface Episode {
  episode_number: number
  name: string
  overview: string
  air_date: string
  runtime: number
  still_path: string
  vote_average: number
}

export interface Extras {
  runtime: number
  status: string
  tagline: string
  cast: Person[]
  crew: Person[]
  trailer: { key: string; name: string } | null
  similar: Title[]
  providers: { link: string; stream: Provider[]; rent: Provider[]; buy: Provider[] } | null
  seasons: Season[]
  episode_count: number
  last_air_date: string
  companies: string[]
  certification: string
}

export function useExtras(kind: string, id: string) {
  return useQuery({
    queryKey: ['extras', kind, id],
    queryFn: () => api.get<Extras>(`/api/catalog/${kind}/${id}/extras`),
    staleTime: 60 * 60 * 1000,
  })
}

export function useEpisodes(id: string, season: number | null) {
  return useQuery({
    queryKey: ['episodes', id, season],
    queryFn: () => api.get<Episode[]>(`/api/catalog/tv/${id}/season/${season}`),
    enabled: season !== null,
    staleTime: 60 * 60 * 1000,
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
