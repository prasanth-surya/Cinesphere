import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from './api'

export interface Favourite {
  kind: 'movie' | 'tv'
  tmdb_id: number
}

export interface Profile {
  languages: string[]
  genres: number[]
  kinds: string[]
  moods: string[]
  time_per_day: string
  styles: string[]
  runtime: string
  era: string
  reach: string
  audio: string
  show_status: string
  avoid_genres: number[]
  favourites: Favourite[]
  onboarded_at: string | null
}

export interface Options {
  kinds: string[]
  moods: string[]
  time: string[]
  styles: string[]
  runtime: string[]
  era: string[]
  reach: string[]
  audio: string[]
  show_status: string[]
}

export function useProfile(enabled = true) {
  return useQuery({ queryKey: ['profile'], queryFn: () => api.get<Profile>('/api/profile'), enabled })
}

export function useOptions() {
  return useQuery({ queryKey: ['onboarding'], queryFn: () => api.get<Options>('/api/onboarding'), staleTime: Infinity })
}

export function useSaveProfile(onSaved?: (p: Profile) => void) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (p: Profile) => api.put<Profile>('/api/profile', p),
    onSuccess: (p) => {
      qc.setQueryData(['profile'], p)
      qc.invalidateQueries({ queryKey: ['home'] })
      onSaved?.(p)
    },
  })
}

export const labels: Record<string, Record<string, string>> = {
  moods: {
    light: 'Light and easy',
    funny: 'Funny',
    thrilling: 'Thrilling',
    action: 'Action-packed',
    scary: 'Scary',
    dark: 'Dark and gritty',
    mysterious: 'Mysterious',
    emotional: 'Emotional',
    romantic: 'Romantic',
    thoughtful: 'Thoughtful',
    inspiring: 'Inspiring',
    adventurous: 'Adventurous',
    weird: 'Weird and wonderful',
    nostalgic: 'Nostalgic',
  },
  time: {
    '30m': 'Half an hour',
    '1h': 'About an hour',
    '2h': 'A couple of hours',
    binge: 'As long as it takes',
  },
  kinds: { movie: 'Movies', tv: 'Series & TV' },
  styles: {
    'mind-bending': 'Mind-bending',
    twists: 'Unexpected twists',
    'slow-burn': 'Slow burn',
    emotional: 'Emotional',
    'complex-characters': 'Complex characters',
    realistic: 'Realistic',
    dark: 'Dark themes',
    nonlinear: 'Nonlinear',
    'world-building': 'Strong world-building',
    visual: 'Visually striking',
    'character-driven': 'Character-driven',
    'fast-paced': 'Fast-paced',
  },
  runtime: { short: 'Short (under 100 min)', medium: 'Medium', long: 'Long (2h+)' },
  era: { classic: 'Classics', modern: 'Modern', any: 'Anything' },
  reach: { popular: 'Popular titles', hidden: 'Hidden gems', mix: 'A mix' },
  audio: { original: 'Original audio', dubbed: 'Dubbed is fine', either: 'Either' },
  show_status: { completed: 'Finished shows', running: 'Still running', either: 'Either' },
}

export const label = (group: string, value: string) => labels[group]?.[value] ?? value

export function toggle<T>(xs: T[], x: T) {
  return xs.includes(x) ? xs.filter((y) => y !== x) : [...xs, x]
}
