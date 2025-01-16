import { useEffect, useState } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Link, Navigate } from 'react-router-dom'
import { api, type Title } from '../api'
import { useUser } from '../auth'
import { TitleCard } from '../components/TitleCard'
import { Modal } from '../components/Modal'
import { Tiles } from '../components/Tiles'
import { useArt } from '../art'
import { optionTiles } from '../tiles'
import { openOnboarding } from '../onboarding'
import { label, useProfile } from '../profile'
import { Loading } from '../components/Loading'
import { usePageTitle } from '../title'

interface Suggestion {
  id: number
  asked_at: string
  answers: { mood: string; time: string; company: string }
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
  const [answers, setAnswers] = useState<{ mood?: string; time?: string; company?: string }>({})
  const [asking, setAsking] = useState(true)
  const art = useArt()
  const ask = useMutation({ mutationFn: (a: typeof answers) => api.post<Suggestion>('/api/suggest', a), onSuccess: () => setAsking(false) })
  const needsSetup = !!profile.data && !profile.data.onboarded_at
  useEffect(() => {
    if (needsSetup) openOnboarding()
  }, [needsSetup])

  if (isPending) return null
  if (!user) return <Navigate to="/sign-in" replace />
  if (questions.isPending) return <Loading />
  if (!questions.data) return <p className="error">Could not load the questions.</p>

  const q = questions.data
  const ready = answers.mood && answers.time && answers.company

  if (ask.data) {
    const s = ask.data
    return (
      <div>
        <h1>For tonight</h1>
        <p className="muted">
          {moodLabels(s.answers.mood)}, {timeLabels(s.answers.time).toLowerCase()}, {companyLabels[s.answers.company]?.toLowerCase()}.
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
          <button
            className="btn btn-ghost"
            onClick={() => {
              ask.reset()
              setAsking(true)
            }}
          >
            Ask again
          </button>
          <Link className="btn btn-ghost" to="/discover">
            Browse instead
          </Link>
        </div>
      </div>
    )
  }

  const pick = (key: 'mood' | 'time' | 'company') => (v: string[]) => setAnswers({ ...answers, [key]: v[0] })
  const companyTiles = q.company.map((c) => ({ key: c, label: companyLabels[c] ?? c }))
  const moodTiles = q.moods.map((m) => ({ key: m, label: moodLabels(m), image: art.data?.moods[m] }))
  const timeTiles = optionTiles('time', q.time).map((t) => (t.key === 'binge' ? { ...t, label: 'All night' } : t))

  return (
    <div className="tonight">
      <div className="card welcome">
        <h1 style={{ marginBottom: '0.25rem' }}>What should I watch tonight?</h1>
        <p className="muted">Three quick questions and you'll get a few picks.</p>
        <button className="btn" onClick={() => setAsking(true)}>
          Ask me
        </button>
      </div>
      {asking && !needsSetup && (
        <Modal title="Tonight" onClose={() => setAsking(false)} wide>
          <section className="question">
            <h2>How are you feeling?</h2>
            <Tiles one tiles={moodTiles} value={answers.mood ? [answers.mood] : []} onChange={pick('mood')} />
          </section>
          <section className="question">
            <h2>How much time do you have?</h2>
            <Tiles one compact tiles={timeTiles} value={answers.time ? [answers.time] : []} onChange={pick('time')} />
          </section>
          <section className="question">
            <h2>Who is watching?</h2>
            <Tiles one compact tiles={companyTiles} value={answers.company ? [answers.company] : []} onChange={pick('company')} />
          </section>
          {ask.isError && <p className="error">Could not find anything right now. Try again.</p>}
          <div className="modal-actions">
            <button className="btn btn-ghost" onClick={() => setAsking(false)}>
              Not now
            </button>
            <button className="btn" disabled={!ready || ask.isPending} onClick={() => ask.mutate(answers)}>
              {ask.isPending ? 'Looking…' : 'Suggest'}
            </button>
          </div>
        </Modal>
      )}
    </div>
  )
}
