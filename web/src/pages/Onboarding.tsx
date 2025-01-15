import { useState } from 'react'
import { Navigate, useNavigate } from 'react-router-dom'
import { useUser } from '../auth'
import { featuredLanguages, orderLanguages, useGenres, useLanguages } from '../catalog'
import { Chips } from '../components/Chips'
import { Tiles } from '../components/Tiles'
import { useArt } from '../art'
import { languageTiles, optionTiles, styleBlurb } from '../tiles'
import { FavouritePicker } from '../components/FavouritePicker'
import { label, useOptions, useProfile, useSaveProfile, type Profile } from '../profile'
import { Loading } from '../components/Loading'

export function Onboarding() {
  const { data: user, isPending } = useUser()
  const profile = useProfile(!!user)
  const genres = useGenres()
  const languages = useLanguages()
  const options = useOptions()
  const art = useArt()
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
          <Tiles tiles={languageTiles(allLanguages ? orderLanguages(languages.data) : featuredLanguages(languages.data, p.languages))} value={p.languages} onChange={(languages) => set({ languages })} />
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
      body: <Tiles tiles={allGenres.map((g) => ({ key: String(g.id), label: g.name, image: art.data?.genres[String(g.id)] }))} value={p.genres.map(String)} onChange={(v) => set({ genres: v.map(Number) })} />,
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
      body: <Tiles tiles={o.styles.map((st) => ({ key: st, label: label('styles', st), sub: styleBlurb[st], image: art.data?.styles[st] }))} value={p.styles} onChange={(styles) => set({ styles })} />,
      ok: true,
      skippable: true,
    },
    {
      title: 'Your usual watching',
      body: (
        <div className="question-list">
          <Q title="Movies, series, or both?">
            <Tiles compact tiles={optionTiles('kinds', o.kinds)} value={p.kinds} onChange={(kinds) => set({ kinds })} />
          </Q>
          <Q title="How much time do you usually have?">
            <Tiles compact one tiles={optionTiles('time', o.time)} value={p.time_per_day ? [p.time_per_day] : []} onChange={([v]) => set({ time_per_day: v })} />
          </Q>
          <Q title="Runtime you prefer">
            <Tiles compact one tiles={optionTiles('runtime', o.runtime)} value={p.runtime ? [p.runtime] : []} onChange={([v]) => set({ runtime: v })} />
          </Q>
          <Q title="Classics or modern?">
            <Tiles compact one tiles={optionTiles('era', o.era)} value={p.era ? [p.era] : []} onChange={([v]) => set({ era: v })} />
          </Q>
          <Q title="Popular or hidden gems?">
            <Tiles compact one tiles={optionTiles('reach', o.reach)} value={p.reach ? [p.reach] : []} onChange={([v]) => set({ reach: v })} />
          </Q>
          <Q title="Original audio or dubbed?">
            <Tiles compact one tiles={optionTiles('audio', o.audio)} value={p.audio ? [p.audio] : []} onChange={([v]) => set({ audio: v })} />
          </Q>
          {p.kinds.includes('tv') && (
            <Q title="Shows that have finished, or still running?">
              <Tiles compact one tiles={optionTiles('show_status', o.show_status)} value={p.show_status ? [p.show_status] : []} onChange={([v]) => set({ show_status: v })} />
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
      <div className="progress" aria-label={`Step ${step + 1} of ${steps.length}`}>
        {steps.map((_, i) => (
          <span key={i} className={i <= step ? 'done' : ''} />
        ))}
      </div>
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
