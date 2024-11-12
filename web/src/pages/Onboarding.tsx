import { useState } from 'react'
import { Navigate, useNavigate } from 'react-router-dom'
import { useUser } from '../auth'
import { featuredLanguages, orderLanguages, useGenres, useLanguages } from '../catalog'
import { Chips } from '../components/Chips'
import { FavouritePicker } from '../components/FavouritePicker'
import { label, useOptions, useProfile, useSaveProfile, type Profile } from '../profile'
import { Loading } from '../components/Loading'

export function Onboarding() {
  const { data: user, isPending } = useUser()
  const profile = useProfile(!!user)
  const genres = useGenres()
  const languages = useLanguages()
  const options = useOptions()
  const navigate = useNavigate()
  const [step, setStep] = useState(0)
  const [draft, setDraft] = useState<Profile | null>(null)
  const [allLanguages, setAllLanguages] = useState(false)
  const save = useSaveProfile(() => navigate('/'))

  if (isPending) return null
  if (!user) return <Navigate to="/sign-in" replace />
  if (profile.isPending || options.isPending || genres.isPending || languages.isPending) return <Loading />
  if (!profile.data || !options.data || !genres.data || !languages.data) return <p className="error">Could not load the questions.</p>

  const p = draft ?? profile.data
  const o = options.data
  const set = (patch: Partial<Profile>) => setDraft({ ...p, ...patch })
  const allGenres = [...genres.data.movie, ...genres.data.tv.filter((g) => !genres.data!.movie.some((m) => m.name === g.name))]
  const genreName = (id: string) => allGenres.find((g) => g.id === Number(id))?.name ?? id
  const langName = (code: string) => languages.data!.find((l) => l.iso_639_1 === code)?.english_name ?? code

  const steps: { title: string; hint?: string; body: React.ReactNode; ok: boolean; skippable?: boolean }[] = [
    {
      title: 'Which languages do you watch in?',
      hint: 'Pick as many as you like.',
      body: (
        <>
          <Chips
            options={(allLanguages ? orderLanguages(languages.data) : featuredLanguages(languages.data, p.languages)).map((l) => l.iso_639_1)}
            value={p.languages}
            onChange={(languages) => set({ languages })}
            labelOf={langName}
          />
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
      body: <Chips options={allGenres.map((g) => String(g.id))} value={p.genres.map(String)} onChange={(v) => set({ genres: v.map(Number) })} labelOf={genreName} />,
      ok: p.genres.length > 0,
    },
    {
      title: 'A few favourites',
      hint: 'Three to five titles you love. They tell us a lot about your taste.',
      body: <FavouritePicker value={p.favourites} onChange={(favourites) => set({ favourites })} />,
      ok: true,
      skippable: true,
    },
    {
      title: 'How do you like a story told?',
      hint: 'Optional. Pick what sounds like you.',
      body: <Chips options={o.styles} value={p.styles} onChange={(styles) => set({ styles })} labelOf={(v) => label('styles', v)} />,
      ok: true,
      skippable: true,
    },
    {
      title: 'Your usual watching',
      body: (
        <div className="question-list">
          <Q title="Movies, series, or both?">
            <Chips options={o.kinds} value={p.kinds} onChange={(kinds) => set({ kinds })} labelOf={(v) => label('kinds', v)} />
          </Q>
          <Q title="How much time do you usually have?">
            <Chips one options={o.time} value={p.time_per_day ? [p.time_per_day] : []} onChange={([v]) => set({ time_per_day: v })} labelOf={(v) => label('time', v)} />
          </Q>
          <Q title="Runtime you prefer">
            <Chips one options={o.runtime} value={p.runtime ? [p.runtime] : []} onChange={([v]) => set({ runtime: v })} labelOf={(v) => label('runtime', v)} />
          </Q>
          <Q title="Classics or modern?">
            <Chips one options={o.era} value={p.era ? [p.era] : []} onChange={([v]) => set({ era: v })} labelOf={(v) => label('era', v)} />
          </Q>
          <Q title="Popular or hidden gems?">
            <Chips one options={o.reach} value={p.reach ? [p.reach] : []} onChange={([v]) => set({ reach: v })} labelOf={(v) => label('reach', v)} />
          </Q>
          <Q title="Original audio or dubbed?">
            <Chips one options={o.audio} value={p.audio ? [p.audio] : []} onChange={([v]) => set({ audio: v })} labelOf={(v) => label('audio', v)} />
          </Q>
          {p.kinds.includes('tv') && (
            <Q title="Shows that have finished, or still running?">
              <Chips one options={o.show_status} value={p.show_status ? [p.show_status] : []} onChange={([v]) => set({ show_status: v })} labelOf={(v) => label('show_status', v)} />
            </Q>
          )}
        </div>
      ),
      ok: p.kinds.length > 0 && p.time_per_day !== '',
    },
    {
      title: 'Anything to keep away?',
      hint: 'Optional. These genres will not be suggested.',
      body: <Chips options={allGenres.filter((g) => !p.genres.includes(g.id)).map((g) => String(g.id))} value={p.avoid_genres.map(String)} onChange={(v) => set({ avoid_genres: v.map(Number) })} labelOf={genreName} />,
      ok: true,
      skippable: true,
    },
    {
      title: 'Does this look right?',
      body: (
        <dl className="summary">
          <Line k="Languages" v={p.languages.map(langName).join(', ')} />
          <Line k="Genres" v={p.genres.map((g) => genreName(String(g))).join(', ')} />
          <Line k="Favourites" v={p.favourites.length ? `${p.favourites.length} picked` : 'None yet'} />
          <Line k="Storytelling" v={p.styles.map((s) => label('styles', s)).join(', ') || 'No preference'} />
          <Line k="Watching" v={[p.kinds.map((k) => label('kinds', k)).join(' and '), label('time', p.time_per_day), p.runtime && label('runtime', p.runtime), p.era && label('era', p.era), p.reach && label('reach', p.reach), p.audio && label('audio', p.audio)].filter(Boolean).join(' · ')} />
          <Line k="Keep away" v={p.avoid_genres.map((g) => genreName(String(g))).join(', ') || 'Nothing'} />
        </dl>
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
        {current.skippable && (
          <button className="btn btn-ghost" onClick={() => setStep(step + 1)}>
            Skip
          </button>
        )}
        <button className="btn" disabled={!current.ok || save.isPending} onClick={() => (last ? save.mutate(p) : setStep(step + 1))}>
          {last ? (save.isPending ? 'Saving…' : 'Finish') : 'Next'}
        </button>
      </div>
    </div>
  )
}

function Q({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div className="question">
      <h2>{title}</h2>
      {children}
    </div>
  )
}

function Line({ k, v }: { k: string; v: string }) {
  return (
    <div className="summary-line">
      <dt className="muted">{k}</dt>
      <dd>{v}</dd>
    </div>
  )
}
