import { useQuery, useQueryClient } from '@tanstack/react-query'
import { api, ApiError, type User } from './api'

export function useUser() {
  return useQuery({
    queryKey: ['me'],
    queryFn: async () => {
      try {
        return await api.get<User>('/api/auth/me')
      } catch (e) {
        if (e instanceof ApiError && e.status === 401) return null
        throw e
      }
    },
    staleTime: 5 * 60 * 1000,
  })
}

export function useSignOut() {
  const qc = useQueryClient()
  return async () => {
    await api.post('/api/auth/logout')
    qc.setQueryData(['me'], null)
    qc.removeQueries({ queryKey: ['profile'] })
    qc.removeQueries({ queryKey: ['watchlist'] })
  }
}
