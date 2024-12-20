import { useQueryClient } from '@tanstack/react-query'
import { useSyncExternalStore } from 'react'

// Safe mode hides titles rated for adults. It lives in a cookie so the
// API sees it on every request, signed in or not.
const read = () => document.cookie.split('; ').some((c) => c === 'cs_safe=1')
const listeners = new Set<() => void>()
const subscribe = (fn: () => void) => {
  listeners.add(fn)
  return () => listeners.delete(fn)
}

export function useSafeMode(): [boolean, (on: boolean) => void] {
  const on = useSyncExternalStore(subscribe, read)
  const qc = useQueryClient()
  const set = (next: boolean) => {
    document.cookie = `cs_safe=${next ? 1 : 0}; path=/; max-age=31536000; samesite=lax`
    listeners.forEach((fn) => fn())
    qc.invalidateQueries()
  }
  return [on, set]
}

export const adultRated = (cert: string) => ['A', 'S', 'R', 'NC-17', 'X', '18', 'R18', 'TV-MA', 'NC17'].includes(cert)
