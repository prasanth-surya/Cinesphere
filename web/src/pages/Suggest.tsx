import { useState } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Link, Navigate } from 'react-router-dom'
import { api, type Title } from '../api'
import { useUser } from '../auth'
import { TitleCard } from '../components/TitleCard'
import { useProfile } from './Onboarding'

interface Suggestion {
  id: number
  asked_at: string
  answers: { mood: string; time: string; company: string }
  picks: (Title & { why: string })[]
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
  binge: 'All night',
}
const companyLabels: Record<string, string> = {
  alone: 'Just me',
  partner: 'With my partner',
  family: 'With family',
  friends: 'With friends',
}

export function Suggest() {
  const { data: user, isPending } = useUser()
  const profile = useProfile(!!user)
  const questions = useQuery({
    queryKey: ['suggest-questions'],
    queryFn: () => api.get<{ moods: string[]; time: string[]; company: string[] }>('/api/suggest/questions'),
  })
  const [answers, setAnswers] = useState<{ mood?: string; time?: string; company?: string }>({})
  const ask = useMutation({ mutationFn: (a: typeof answers) => api.post<Suggestion>('/api/suggest', a) })

  if (isPending) return null
  if (!user) return <Navigate to="/sign-in" replace />
  if (profile.data && !profile.data.onboarded_at) return <Navigate to="/onboarding" replace />
  if (questions.isPending) return <p className="muted">Loading…</p>
  if (!questions.data) return <p className="error">Could not load the questions.</p>

  const q = questions.data
  const ready = answers.mood && answers.time && answers.company

  if (ask.data) {
    const s = ask.data
    return (
      <div>
        <h1>For tonight</h1>
        <p className="muted">
          {moodLabels[s.answers.mood]}, {timeLabels[s.answers.time]?.toLowerCase()}, {companyLabels[s.answers.company]?.toLowerCase()}.
        </p>
        {s.picks.length === 0 ? (
          <p className="muted">Nothing fits that well tonight. Try a different mood.</p>
        ) : (
          <div className="picks">
            {s.picks.map((t) => (
              <div key={`${t.kind}-${t.id}`} className="pick">
                <TitleCard title={t} />
                <p className="muted small">{t.why}</p>
              </div>
            ))}
          </div>
        )}
        <div className="onboarding-actions">
          <button className="btn btn-ghost" onClick={() => ask.reset()}>
            Ask again
          </button>
          <Link className="btn btn-ghost" to="/">
            Browse instead
          </Link>
        </div>
      </div>
    )
  }

  const group = (title: string, key: 'mood' | 'time' | 'company', options: string[], labels: Record<string, string>) => (
    <section className="question">
      <h2>{title}</h2>
      <div className="chips">
        {options.map((o) => (
          <button key={o} className={`chip ${answers[key] === o ? 'on' : ''}`} onClick={() => setAnswers({ ...answers, [key]: o })}>
            {labels[o] ?? o}
          </button>
        ))}
      </div>
    </section>
  )

  return (
    <div className="card onboarding">
      <h1>What should I watch tonight?</h1>
      <p className="muted">Three quick questions and you'll get a few picks.</p>
      {group('How are you feeling?', 'mood', q.moods, moodLabels)}
      {group('How much time do you have?', 'time', q.time, timeLabels)}
      {group('Who is watching?', 'company', q.company, companyLabels)}
      {ask.isError && <p className="error">Could not find anything right now. Try again.</p>}
      <div className="onboarding-actions">
        <button className="btn" disabled={!ready || ask.isPending} onClick={() => ask.mutate(answers)}>
          {ask.isPending ? 'Looking…' : 'Suggest'}
        </button>
      </div>
    </div>
  )
}
