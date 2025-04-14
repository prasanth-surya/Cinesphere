import { useMutation } from '@tanstack/react-query'
import { api, type Title } from './api'

export interface Intent {
  kind?: string
  genres?: number[]
  moods?: string[]
  languages?: string[]
  runtime?: string
  year_from?: number
  year_to?: number
  hidden?: boolean
  top?: boolean
  themes?: string[]
  chat?: string
  about?: string
  ask?: string
  list?: string
  like?: string
  person?: string
  library?: string
  suggest?: boolean
  query?: string
}

export interface Answer {
  reply: string
  picks: Title[]
  chips: string[]
  intent: Intent
}

// Each ask carries what the last answer was about, so "movies instead" means something.
export function useAsk() {
  return useMutation({ mutationFn: (x: { message: string; previous?: Intent }) => api.post<Answer>('/api/ask', x) })
}
