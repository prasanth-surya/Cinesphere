import { useState } from 'react'
import { Navigate } from 'react-router-dom'
import { useUser } from '../auth'
import { featuredLanguages, orderLanguages, useGenres, useLanguages } from '../catalog'
import { Chips } from '../components/Chips'
import { FavouritePicker } from '../components/FavouritePicker'
import { label, useOptions, useProfile, useSaveProfile, type Profile } from '../profile'

// Every onboarding answer, editable in one place.
export function Settings() {
  const { data: user, isPending } = useUser()
  const profile = useProfile(!!user)
  const genres = useGenres()
  const languages = useLanguages()
  const options = useOptions()
  const [draft, setDraft] = useState<Profile | null>(null)
  const [saved, setSaved] = useState(false)
  const [allLanguages, setAllLanguages] = useState(false)
  const save = useSaveProfile(() => {
    setDraft(null)
    setSaved(true)
  })

  if (isPending) return null
  if (!user) return <Navigate to="/sign-in" replace />
  if (!profile.data || !options.data || !genres.data || !languages.data) return <p className="muted">Loading…</p>

  const p = draft ?? profile.data
  const o = options.data
  const set = (patch: Partial<Profile>) => {
    setSaved(false)
    setDraft({ ...p, ...patch })
  }
  const allGenres = [...genres.data.movie, ...genres.data.tv.filter((g) => !genres.data!.movie.some((m) => m.name === g.name))]
  const genreName = (id: string) => allGenres.find((g) => g.id === Number(id))?.name ?? id
  const langName = (code: string) => languages.data!.find((l) => l.iso_639_1 === code)?.english_name ?? code
  const single = (key: keyof Profile, group: string) => (
    <Chips one options={o[group as keyof typeof o] as string[]} value={p[key] ? [p[key] as string] : []} onChange={([v]) => set({ [key]: v })} labelOf={(v) => label(group, v)} />
  )

  return (
    <div className="settings">
      <h1>Your taste</h1>
      <p className="muted">
        Signed in as {user.name} ({user.email}). Change anything here and the picks follow.
      </p>
      <section className="card">
        <h2>Languages</h2>
        <Chips options={(allLanguages ? orderLanguages(languages.data) : featuredLanguages(languages.data, p.languages)).map((l) => l.iso_639_1)} value={p.languages} onChange={(languages) => set({ languages })} labelOf={langName} />
        {!allLanguages && (
          <button className="btn btn-ghost small" style={{ marginTop: '0.75rem' }} onClick={() => setAllLanguages(true)}>
            Show all languages
          </button>
        )}
      </section>
      <section className="card">
        <h2>Genres</h2>
        <Chips options={allGenres.map((g) => String(g.id))} value={p.genres.map(String)} onChange={(v) => set({ genres: v.map(Number) })} labelOf={genreName} />
      </section>
      <section className="card">
        <h2>Favourites</h2>
        <FavouritePicker value={p.favourites} onChange={(favourites) => set({ favourites })} />
      </section>
      <section className="card">
        <h2>Storytelling</h2>
        <Chips options={o.styles} value={p.styles} onChange={(styles) => set({ styles })} labelOf={(v) => label('styles', v)} />
      </section>
      <section className="card question-list">
        <h2>Watching</h2>
        <div className="question">
          <h3>Movies, series, or both</h3>
          <Chips options={o.kinds} value={p.kinds} onChange={(kinds) => set({ kinds })} labelOf={(v) => label('kinds', v)} />
        </div>
        <div className="question">
          <h3>Time you usually have</h3>
          {single('time_per_day', 'time')}
        </div>
        <div className="question">
          <h3>Runtime</h3>
          {single('runtime', 'runtime')}
        </div>
        <div className="question">
          <h3>Era</h3>
          {single('era', 'era')}
        </div>
        <div className="question">
          <h3>Popular or hidden</h3>
          {single('reach', 'reach')}
        </div>
        <div className="question">
          <h3>Audio</h3>
          {single('audio', 'audio')}
        </div>
        <div className="question">
          <h3>Shows</h3>
          {single('show_status', 'show_status')}
        </div>
      </section>
      <section className="card">
        <h2>Keep away</h2>
        <Chips options={allGenres.filter((g) => !p.genres.includes(g.id)).map((g) => String(g.id))} value={p.avoid_genres.map(String)} onChange={(v) => set({ avoid_genres: v.map(Number) })} labelOf={genreName} />
      </section>
      <div className="onboarding-actions">
        {saved && <span className="muted">Saved.</span>}
        {save.isError && <span className="error">Could not save.</span>}
        <button className="btn" disabled={!draft || save.isPending} onClick={() => save.mutate(p)}>
          {save.isPending ? 'Saving…' : 'Save changes'}
        </button>
      </div>
    </div>
  )
}
