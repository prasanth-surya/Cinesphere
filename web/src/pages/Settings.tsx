import { useState, type FormEvent } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { Navigate, useNavigate } from 'react-router-dom'
import { api, ApiError } from '../api'
import { useUser } from '../auth'
import { featuredLanguages, orderLanguages, useGenres, useLanguages } from '../catalog'
import { Chips } from '../components/Chips'
import { FavouritePicker } from '../components/FavouritePicker'
import { PublicProfileCard } from '../components/PublicProfileCard'
import { NotificationsCard } from '../components/NotificationsCard'
import { label, useOptions, useProfile, useSaveProfile, type Profile } from '../profile'
import { Loading } from '../components/Loading'
import { usePageTitle } from '../title'

// Every onboarding answer, editable in one place.
export function Settings() {
  usePageTitle('Settings')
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
  if (!profile.data || !options.data || !genres.data || !languages.data) return <Loading />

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
      <p className="muted">Change anything here and the picks follow.</p>
      <Account name={user.name} email={user.email} />
      <PublicProfileCard />
      <NotificationsCard />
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

function Account({ name, email }: { name: string; email: string }) {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const [saved, setSaved] = useState(false)
  const [error, setError] = useState('')
  const [deleting, setDeleting] = useState(false)
  const rename = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const next = (new FormData(e.currentTarget).get('name') as string).trim()
    if (!next) return
    try {
      const u = await api.put('/api/auth/me', { name: next })
      qc.setQueryData(['me'], u)
      setSaved(true)
      setError('')
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Could not save')
    }
  }
  const destroy = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const password = new FormData(e.currentTarget).get('password') as string
    try {
      await api.del('/api/auth/me', { password })
      qc.clear()
      navigate('/')
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Could not delete')
    }
  }
  return (
    <section className="card account-card">
      <h2>Account</h2>
      <form className="shelf-row" onSubmit={rename}>
        <label className="inline">
          Name
          <input name="name" defaultValue={name} maxLength={80} required />
        </label>
        <button className="btn btn-ghost small">Save name</button>
        {saved && <span className="muted small">Saved.</span>}
      </form>
      <p className="muted small">{email}</p>
      {error && <p className="error">{error}</p>}
      {deleting ? (
        <form className="log-watch" onSubmit={destroy}>
          <p className="muted small" style={{ margin: 0 }}>
            This removes your account, diary, watchlist, ratings and collections. Type your password to confirm.
          </p>
          <label>
            Password
            <input name="password" type="password" autoComplete="current-password" required />
          </label>
          <div className="shelf-row">
            <button className="btn danger">Delete my account</button>
            <button type="button" className="btn btn-ghost" onClick={() => setDeleting(false)}>
              Keep it
            </button>
          </div>
        </form>
      ) : (
        <button className="btn btn-ghost small" onClick={() => setDeleting(true)}>
          Delete account…
        </button>
      )}
    </section>
  )
}
