import { useQueryClient } from '@tanstack/react-query'
import { useSyncExternalStore } from 'react'

// Off shows everything, Safe hides adult-rated titles, Kids shows only
// titles certified for children. It lives in a cookie so the API sees it
// on every request, signed in or not.
export type SafeLevel = 'off' | 'safe' | 'kids'

const read = (): SafeLevel => {
  const c = document.cookie.split('; ').find((x) => x.startsWith('cs_safe='))
  const v = c?.slice('cs_safe='.length)
  return v === '1' ? 'safe' : v === 'kids' ? 'kids' : 'off'
}
const listeners = new Set<() => void>()
const subscribe = (fn: () => void) => {
  listeners.add(fn)
  return () => listeners.delete(fn)
}

export function useSafeMode(): [SafeLevel, (level: SafeLevel) => void] {
  const level = useSyncExternalStore(subscribe, read)
  const qc = useQueryClient()
  const set = (next: SafeLevel) => {
    const v = next === 'safe' ? '1' : next === 'kids' ? 'kids' : '0'
    document.cookie = `cs_safe=${v}; path=/; max-age=31536000; samesite=lax`
    listeners.forEach((fn) => fn())
    qc.invalidateQueries()
  }
  return [level, set]
}

export const adultRated = (cert: string) => ['A', 'S', 'R', 'NC-17', 'X', '18', 'R18', 'TV-MA', 'NC17', 'adult (keywords)'].includes(cert)
export const kidRated = (cert: string) => ['U', 'U/A 7+', 'UA 7+', 'G', 'PG', 'TV-Y', 'TV-Y7', 'TV-G', 'TV-PG', 'Uc', '0+', '6+', '7+'].includes(cert)

// Whether a title with this certificate is hidden at the given level.
export const hiddenAt = (level: SafeLevel, cert: string) => (level === 'kids' ? !kidRated(cert) : level === 'safe' ? adultRated(cert) : false)

// Moods kids mode does not offer; the API refuses them too.
export const grownUpMoods = new Set(['scary', 'dark', 'weird'])
