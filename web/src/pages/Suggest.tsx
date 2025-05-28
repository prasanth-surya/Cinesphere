import { useEffect, useState } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Link, Navigate } from 'react-router-dom'
import { api, type Title } from '../api'
import { useUser } from '../auth'
import { TitleCard } from '../components/TitleCard'
import { Star } from '../components/Star'
import { Tiles } from '../components/Tiles'
import { useArt } from '../art'
import { openOnboarding } from '../onboarding'
import { label, useProfile } from '../profile'
import { Loading } from '../components/Loading'
import { usePageTitle } from '../title'

interface Suggestion {
  id: number
  asked_at: string
  answers: { mood: string; time: string; company: string; min_rating?: number }
  picks: (Title & { why: string })[]
}

const moodLabels = (v: string) => label('moods', v)
const timeLabels = (v: string) => (v === 'binge' ? 'All night' : label('time', v))
const companyLabels: Record<string, string> = {
  alone: 'Just me',
  partner: 'With my partner',
  family: 'With family',
  friends: 'With friends',
}

export function Suggest() {
  usePageTitle('Tonight')
  const { data: user, isPending } = useUser()
  const profile = useProfile(!!user)
  const questions = useQuery({
    queryKey: ['suggest-questions'],
    queryFn: () => api.get<{ moods: string[]; time: string[]; company: string[] }>('/api/suggest/questions'),
  })
  const [answers, setAnswers] = useState<{ mood?: string; company?: string }>({})
  const [minRating, setMinRating] = useState(0)
  const art = useArt()
  // How much time there is comes from the profile (set at onboarding),
  // so the page only asks what changes night to night.
  const ask = useMutation({
    mutationFn: (a: typeof answers) =>
      api.post<Suggestion>('/api/suggest', { ...a, time: profile.data?.time_per_day || '2h', min_rating: minRating || undefined }),
  })
  const needsSetup = !!profile.data && !profile.data.onboarded_at
  useEffect(() => {
    if (needsSetup) openOnboarding()
  }, [needsSetup])

  if (isPending) return null
  if (!user) return <Navigate to="/sign-in" replace />
  if (questions.isPending) return <Loading />
  if (!questions.data) return <p className="error">Could not load the questions.</p>

  const q = questions.data
  const ready = answers.mood && answers.company

  if (ask.data) {
    const s = ask.data
    return (
      <div>
        <h1>For tonight</h1>
        {/* What was asked, as chips, with a way to get other picks for the same ask. */}
        <div className="tonight-summary">
          <span className="chip">{moodLabels(s.answers.mood)}</span>
          <span className="chip">{companyLabels[s.answers.company] ?? s.answers.company}</span>
          <span className="chip">{timeLabels(s.answers.time)}</span>
          {s.answers.min_rating ? (
            <span className="chip">
              <Star size={12} /> {s.answers.min_rating.toFixed(1)} and up
            </span>
          ) : null}
          <button className="btn btn-ghost small refresh" onClick={() => ask.mutate(answers)} disabled={ask.isPending} aria-label="Other picks for the same answers">
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" className={ask.isPending ? 'spin' : ''}>
              <path d="M21 12a9 9 0 1 1-2.6-6.4" />
              <path d="M21 3v6h-6" />
            </svg>
            {ask.isPending ? 'Looking…' : 'Other picks'}
          </button>
        </div>
        {(s.picks ?? []).length === 0 ? (
          <p className="muted">Nothing fits that well tonight. Try a different mood.</p>
        ) : (
          <div className="picks">
            {(s.picks ?? []).map((t) => (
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
          <Link className="btn btn-ghost" to="/discover">
            Browse instead
          </Link>
        </div>
      </div>
    )
  }

  const pick = (key: 'mood' | 'company') => (v: string[]) => setAnswers({ ...answers, [key]: v[0] })
  const companyTiles = q.company.map((c) => ({ key: c, label: companyLabels[c] ?? c }))
  const ratingTiles = [
    { key: '0', label: 'Any rating', sub: 'Surprise me' },
    { key: '6', label: '6.0 and up', sub: 'Decent' },
    { key: '7', label: '7.0 and up', sub: 'Good' },
    { key: '7.5', label: '7.5 and up', sub: 'Great' },
    { key: '8', label: '8.0 and up', sub: 'The best' },
  ]
  const moodTiles = q.moods.map((m) => ({ key: m, label: moodLabels(m), image: art.data?.moods[m] }))

  // The three questions sit on the page itself; the answer takes its place.
  return (
    <div className="tonight">
      <h1 style={{ marginBottom: '0.25rem' }}>What should I watch tonight?</h1>
      <p className="muted">Two quick questions and you'll get a few picks.</p>
      <section className="question">
        <h2>How are you feeling?</h2>
        <Tiles one tiles={moodTiles} value={answers.mood ? [answers.mood] : []} onChange={pick('mood')} />
      </section>
      <section className="question">
        <h2>Who is watching?</h2>
        <Tiles one compact tiles={companyTiles} value={answers.company ? [answers.company] : []} onChange={pick('company')} />
      </section>
      <section className="question">
        <h2>How good should it be?</h2>
        <Tiles one compact tiles={ratingTiles} value={[String(minRating)]} onChange={(v) => setMinRating(Number(v[0] ?? 0))} />
      </section>
      {ask.isError && <p className="error">Could not find anything right now. Try again.</p>}
      <div className="tonight-actions">
        <span className="muted small">{ready ? 'Ready when you are.' : 'Pick a mood and who is watching.'}</span>
        <button className="btn" disabled={!ready || ask.isPending} onClick={() => ask.mutate(answers)}>
          {ask.isPending ? 'Looking…' : 'Suggest'}
        </button>
      </div>
    </div>
  )
}
