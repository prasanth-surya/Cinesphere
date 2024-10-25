import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, type Title } from './api'

export interface Me {
  username: string
  bio: string
  public: boolean
  share_activity: boolean
}

export interface Person {
  id: number
  username: string
  name: string
  picture: string
}

export interface PublicReview {
  author_id: number
  username: string
  author_name: string
  picture: string
  title: Title
  stars: number
  review: string
  spoilers: boolean
  rated_at: string
  likes: number
  liked_by_me: boolean
}

export interface ProfileCollection {
  id: number
  name: string
  count: number
  cover: string
}

export interface Profile extends Person {
  bio: string
  public: boolean
  share_activity: boolean
  followers: number
  following: number
  favourites: Title[]
  collections: ProfileCollection[]
  reviews: PublicReview[]
  me: boolean
  followed_by_me: boolean
  blocked_by_me: boolean
}

export interface FeedItem {
  kind: 'watched' | 'reviewed' | 'collection'
  at: string
  person: Person
  title?: Title
  stars?: number
  review?: string
  spoilers?: boolean
  collection?: ProfileCollection
}

export function useMe(enabled = true) {
  return useQuery({ queryKey: ['social', 'me'], queryFn: () => api.get<Me>('/api/me/social'), enabled })
}

export function useProfile(username: string) {
  return useQuery({ queryKey: ['social', 'profile', username.toLowerCase()], queryFn: () => api.get<Profile>(`/api/u/${username}`) })
}

export function usePeopleOf(username: string, which: 'followers' | 'following', enabled: boolean) {
  return useQuery({
    queryKey: ['social', which, username.toLowerCase()],
    queryFn: () => api.get<Person[]>(`/api/u/${username}/${which}`),
    enabled,
  })
}

export function useFeed(enabled = true) {
  return useQuery({ queryKey: ['social', 'feed'], queryFn: () => api.get<FeedItem[]>('/api/feed'), enabled })
}

export function usePeopleSearch(q: string) {
  return useQuery({
    queryKey: ['social', 'people', q],
    queryFn: () => api.get<Person[]>(`/api/people?q=${encodeURIComponent(q)}`),
    enabled: q.trim().length >= 2,
  })
}

export function useTitleReviews(kind: string, id: number) {
  return useQuery({ queryKey: ['social', 'reviews', kind, id], queryFn: () => api.get<PublicReview[]>(`/api/titles/${kind}/${id}/reviews`) })
}

export function useSocialActions() {
  const qc = useQueryClient()
  const refresh = () => qc.invalidateQueries({ queryKey: ['social'] })
  const setUsername = useMutation({ mutationFn: (username: string) => api.put('/api/me/username', { username }), onSuccess: refresh })
  const setVisibility = useMutation({
    mutationFn: (v: { public: boolean; share_activity: boolean; bio: string }) => api.put('/api/me/visibility', v),
    onSuccess: refresh,
  })
  const follow = useMutation({
    mutationFn: (x: { username: string; on: boolean }) => (x.on ? api.put(`/api/u/${x.username}/follow`) : api.del(`/api/u/${x.username}/follow`)),
    onSuccess: refresh,
  })
  const block = useMutation({
    mutationFn: (x: { username: string; on: boolean }) => (x.on ? api.put(`/api/u/${x.username}/block`) : api.del(`/api/u/${x.username}/block`)),
    onSuccess: refresh,
  })
  const like = useMutation({
    mutationFn: (x: { username: string; kind: string; id: number; on: boolean }) =>
      x.on ? api.put(`/api/reviews/${x.username}/${x.kind}/${x.id}/like`) : api.del(`/api/reviews/${x.username}/${x.kind}/${x.id}/like`),
    onSuccess: refresh,
  })
  const report = useMutation({
    mutationFn: (x: { username: string; kind: string; tmdb_id: number; reason: string }) => api.post('/api/reports', x),
  })
  return { setUsername, setVisibility, follow, block, like, report }
}
