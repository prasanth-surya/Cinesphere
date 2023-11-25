import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, type Title } from './api'

export interface Collection {
  id: number
  name: string
  description: string
  public: boolean
  count: number
  cover: string
  updated_at: string
}

export interface CollectionItem extends Title {
  position: number
}

export function useCollections(enabled = true) {
  return useQuery({ queryKey: ['collections'], queryFn: () => api.get<Collection[]>('/api/collections'), enabled })
}

export function useCollection(id: string) {
  return useQuery({
    queryKey: ['collection', id],
    queryFn: () => api.get<{ collection: Collection; items: CollectionItem[] }>(`/api/collections/${id}`),
  })
}

export function useMembership(kind: string, id: number, enabled = true) {
  return useQuery({ queryKey: ['membership', kind, id], queryFn: () => api.get<number[]>(`/api/collections/of/${kind}/${id}`), enabled })
}

export function useCollectionActions() {
  const qc = useQueryClient()
  const refresh = () => {
    qc.invalidateQueries({ queryKey: ['collections'] })
    qc.invalidateQueries({ queryKey: ['collection'] })
    qc.invalidateQueries({ queryKey: ['membership'] })
  }
  const create = useMutation({
    mutationFn: (c: { name: string; description: string; public: boolean }) => api.post<Collection>('/api/collections', c),
    onSuccess: refresh,
  })
  const update = useMutation({
    mutationFn: (c: { id: number; name: string; description: string; public: boolean }) =>
      api.put(`/api/collections/${c.id}`, { name: c.name, description: c.description, public: c.public }),
    onSuccess: refresh,
  })
  const remove = useMutation({ mutationFn: (id: number) => api.del(`/api/collections/${id}`), onSuccess: refresh })
  const add = useMutation({
    mutationFn: (x: { id: number; kind: string; tmdb_id: number }) => api.put(`/api/collections/${x.id}/items/${x.kind}/${x.tmdb_id}`),
    onSuccess: refresh,
  })
  const drop = useMutation({
    mutationFn: (x: { id: number; kind: string; tmdb_id: number }) => api.del(`/api/collections/${x.id}/items/${x.kind}/${x.tmdb_id}`),
    onSuccess: refresh,
  })
  const reorder = useMutation({
    mutationFn: (x: { id: number; order: string[] }) => api.put(`/api/collections/${x.id}/order`, { order: x.order }),
    onSuccess: refresh,
  })
  return { create, update, remove, add, drop, reorder }
}
