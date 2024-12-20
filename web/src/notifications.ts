import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from './api'

export interface Notification {
  id: number
  kind: 'follower' | 'like' | 'release'
  text: string
  link: string
  created_at: string
  read_at: string | null
}

export interface NotifySettings {
  social: boolean
  releases: boolean
}

export function useUnread(enabled: boolean) {
  return useQuery({
    queryKey: ['notifications', 'unread'],
    queryFn: () => api.get<{ count: number }>('/api/notifications/unread'),
    enabled,
    refetchInterval: 60_000,
  })
}

export function useNotifications(enabled: boolean) {
  return useQuery({ queryKey: ['notifications', 'list'], queryFn: () => api.get<Notification[]>('/api/notifications'), enabled })
}

export function useNotifySettings(enabled = true) {
  return useQuery({ queryKey: ['notifications', 'settings'], queryFn: () => api.get<NotifySettings>('/api/notifications/settings'), enabled })
}

export function useNotificationActions() {
  const qc = useQueryClient()
  const refresh = () => qc.invalidateQueries({ queryKey: ['notifications'] })
  const markRead = useMutation({ mutationFn: () => api.put('/api/notifications/read'), onSuccess: refresh })
  const save = useMutation({ mutationFn: (s: NotifySettings) => api.put('/api/notifications/settings', s), onSuccess: refresh })
  return { markRead, save }
}
