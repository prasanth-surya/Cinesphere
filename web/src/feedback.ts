import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from './api'

export type Verdict = '' | 'like' | 'dislike' | 'hide'

export function useVerdict(kind: string, id: number, enabled = true) {
  return useQuery({
    queryKey: ['verdict', kind, id],
    queryFn: async () => (await api.get<{ verdict: Verdict }>(`/api/feedback/${kind}/${id}`)).verdict,
    enabled,
  })
}

export function useGiveVerdict() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (x: { kind: string; id: number; verdict: Verdict }) =>
      x.verdict ? api.put(`/api/feedback/${x.kind}/${x.id}`, { verdict: x.verdict }) : api.del(`/api/feedback/${x.kind}/${x.id}`),
    onSuccess: (_r, x) => {
      qc.setQueryData(['verdict', x.kind, x.id], x.verdict)
      qc.invalidateQueries({ queryKey: ['home'] })
    },
  })
}
