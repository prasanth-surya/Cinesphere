import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Navigate, useNavigate } from 'react-router-dom'
import { api } from '../api'
import { useUser } from '../auth'
import { featuredLanguages, orderLanguages, useGenres, useLanguages } from '../catalog'

export interface Profile {
  languages: string[]
  genres: number[]
  kinds: string[]
  moods: string[]
  time_per_day: string
  onboarded_at: string | null
}

export function useProfile(enabled = true) {
  return useQuery({ queryKey: ['profile'], queryFn: () => api.get<Profile>('/api/profile'), enabled })
}

const moodLabels: Record<string, string> = {
  light: 'Light and easy',
  thrilling: 'Thrilling',
  emotional: 'Emotional',
  thoughtful: 'Thoughtful',
  scary: 'Scary',
  romantic: 'Romantic',
  funny: 'Funny',
}

const timeLabels: Record<string, string> = {
  '30m': 'Half an hour',
  '1h': 'About an hour',
  '2h': 'A couple of hours',
  binge: 'As long as it takes',
}

function toggle<T>(xs: T[], x: T) {
  return xs.includes(x) ? xs.filter((y) => y !== x) : [...xs, x]
}

export function Onboarding() {
  const { data: user, isPending } = useUser()
  const profile = useProfile(!!user)
  const genres = useGenres()
  const languages = useLanguages()
  const options = useQuery({
    queryKey: ['onboarding'],
    queryFn: () => api.get<{ kinds: string[]; moods: string[]; time: string[] }>('/api/onboarding'),
  })
  const qc = useQueryClient()
  const navigate = useNavigate()
  const [step, setStep] = useState(0)
  const [draft, setDraft] = useState<Profile | null>(null)
  const [allLanguages, setAllLanguages] = useState(false)
  const save = useMutation({
    mutationFn: (p: Profile) => api.put<Profile>('/api/profile', p),
    onSuccess: (p) => {
      qc.setQueryData(['profile'], p)
      navigate('/suggest')
    },
  })

  if (isPending) return null
  if (!user) return <Navigate to="/sign-in" replace />
  if (profile.isPending || options.isPending || genres.isPending || languages.isPending) return <p className="muted">Loading…</p>
  if (!profile.data || !options.data || !genres.data || !languages.data) return <p className="error">Could not load the questions.</p>

  const p = draft ?? profile.data
  const set = (patch: Partial<Profile>) => setDraft({ ...p, ...patch })

  // Genres from both lists, without duplicates by name.
  const allGenres = [...genres.data.movie, ...genres.data.tv.filter((g) => !genres.data!.movie.some((m) => m.name === g.name))]

  const steps = [
    {
      title: 'Which languages do you watch in?',
      hint: 'Pick as many as you like. You can always change this later.',
      body: (
        <>
          <div className="chips">
            {(allLanguages ? orderLanguages(languages.data) : featuredLanguages(languages.data, p.languages)).map((l) => (
              <button key={l.iso_639_1} className={`chip ${p.languages.includes(l.iso_639_1) ? 'on' : ''}`} onClick={() => set({ languages: toggle(p.languages, l.iso_639_1) })}>
                {l.english_name}
              </button>
            ))}
          </div>
          {!allLanguages && (
            <button className="btn btn-ghost small" style={{ marginTop: '0.75rem' }} onClick={() => setAllLanguages(true)}>
              Show all languages
            </button>
          )}
        </>
      ),
      ok: p.languages.length > 0,
    },
    {
      title: 'What do you usually go for?',
      hint: 'Genres you enjoy most.',
      body: (
        <div className="chips">
          {allGenres.map((g) => (
            <button key={g.id} className={`chip ${p.genres.includes(g.id) ? 'on' : ''}`} onClick={() => set({ genres: toggle(p.genres, g.id) })}>
              {g.name}
            </button>
          ))}
        </div>
      ),
      ok: p.genres.length > 0,
    },
    {
      title: 'Movies, series, or both?',
      body: (
        <div className="chips">
          {options.data.kinds.map((k) => (
            <button key={k} className={`chip ${p.kinds.includes(k) ? 'on' : ''}`} onClick={() => set({ kinds: toggle(p.kinds, k) })}>
              {k === 'tv' ? 'Series & TV' : 'Movies'}
            </button>
          ))}
        </div>
      ),
      ok: p.kinds.length > 0,
    },
    {
      title: 'How much time do you usually have?',
      body: (
        <div className="chips">
          {options.data.time.map((t) => (
            <button key={t} className={`chip ${p.time_per_day === t ? 'on' : ''}`} onClick={() => set({ time_per_day: t })}>
              {timeLabels[t] ?? t}
            </button>
          ))}
        </div>
      ),
      ok: p.time_per_day !== '',
    },
    {
      title: 'What kind of mood are you in, most evenings?',
      hint: 'Optional.',
      body: (
        <div className="chips">
          {options.data.moods.map((m) => (
            <button key={m} className={`chip ${p.moods.includes(m) ? 'on' : ''}`} onClick={() => set({ moods: toggle(p.moods, m) })}>
              {moodLabels[m] ?? m}
            </button>
          ))}
        </div>
      ),
      ok: true,
    },
  ]
  const current = steps[step]
  const last = step === steps.length - 1

  return (
    <div className="card onboarding">
      <p className="muted small">
        Step {step + 1} of {steps.length}
      </p>
      <h1>{current.title}</h1>
      {current.hint && <p className="muted">{current.hint}</p>}
      {current.body}
      {save.isError && <p className="error">Could not save. Try again.</p>}
      <div className="onboarding-actions">
        {step > 0 && (
          <button className="btn btn-ghost" onClick={() => setStep(step - 1)}>
            Back
          </button>
        )}
        <button
          className="btn"
          disabled={!current.ok || save.isPending}
          onClick={() => (last ? save.mutate(p) : setStep(step + 1))}
        >
          {last ? (save.isPending ? 'Saving…' : 'Finish') : 'Next'}
        </button>
      </div>
    </div>
  )
}
