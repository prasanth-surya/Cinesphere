import { useState } from 'react'
import { Link, Navigate } from 'react-router-dom'
import { poster, year } from '../api'
import { useUser } from '../auth'
import { useDiary, useDiaryActions, type DiaryEntry } from '../diary'
import { Loading } from '../components/Loading'
import { usePageTitle } from '../title'

const monthName = (ym: string) => new Date(ym + '-01T00:00:00').toLocaleDateString(undefined, { month: 'long', year: 'numeric' })
const dayName = (d: string) => new Date(d + 'T00:00:00').toLocaleDateString(undefined, { day: 'numeric', month: 'short' })

export function Diary() {
  usePageTitle('Diary')
  const { data: user, isPending } = useUser()
  const [yearFilter, setYear] = useState(0)
  const diary = useDiary(!!user, yearFilter)
  const { note, remove } = useDiaryActions()
  const [editing, setEditing] = useState<number | null>(null)
  const [draft, setDraft] = useState('')

  if (isPending) return null
  if (!user) return <Navigate to="/sign-in" replace />
  if (diary.isPending) return <Loading />
  if (diary.isError) return <p className="error">Could not load your diary.</p>

  const entries = diary.data
  const thisYear = new Date().getFullYear()
  const years = [0, thisYear, thisYear - 1, thisYear - 2]
  const byMonth = new Map<string, DiaryEntry[]>()
  for (const e of entries) {
    const key = e.watched_on.slice(0, 7)
    byMonth.set(key, [...(byMonth.get(key) ?? []), e])
  }

  return (
    <div className="diary">
      <div className="browse-head">
        <h1 style={{ margin: 0 }}>Diary</h1>
        <div className="chips">
          {years.map((y) => (
            <button key={y} className={`chip ${yearFilter === y ? 'on' : ''}`} onClick={() => setYear(y)}>
              {y === 0 ? 'All' : y}
            </button>
          ))}
        </div>
        <span className="muted small">
          {entries.length} {entries.length === 1 ? 'entry' : 'entries'}
        </span>
      </div>
      {entries.length === 0 && (
        <div className="empty">
          <h2>Nothing logged yet</h2>
          <p className="muted">Open a title and press "I watched this" to start your diary.</p>
        </div>
      )}
      {[...byMonth.entries()].map(([month, list]) => (
        <section key={month} className="diary-month">
          <h2>{monthName(month)}</h2>
          <div className="rows">
            {list.map((e) => (
              <div key={e.id} className="row">
                <span className="muted small diary-day">{dayName(e.watched_on)}</span>
                <Link to={`/title/${e.kind}/${e.tmdb_id}`} className="row-poster">
                  {e.title.poster_path && <img src={poster(e.title.poster_path, 'w154')} alt="" />}
                </Link>
                <div className="row-text">
                  <Link to={`/title/${e.kind}/${e.tmdb_id}`} className="title-name">
                    {e.title.title}
                  </Link>
                  <span className="muted small">
                    {year(e.title.release_date)} · {e.kind === 'tv' ? 'Series' : 'Movie'}
                  </span>
                  {editing === e.id ? (
                    <form
                      className="shelf-row"
                      onSubmit={(ev) => {
                        ev.preventDefault()
                        note.mutate({ id: e.id, note: draft }, { onSuccess: () => setEditing(null) })
                      }}
                    >
                      <input value={draft} onChange={(ev) => setDraft(ev.target.value)} placeholder="A note for yourself" aria-label="Note" />
                      <button className="btn small">Save</button>
                      <button type="button" className="btn btn-ghost small" onClick={() => setEditing(null)}>
                        Cancel
                      </button>
                    </form>
                  ) : (
                    e.note && <p className="muted small note">{e.note}</p>
                  )}
                </div>
                {editing !== e.id && (
                  <button
                    className="btn btn-ghost small"
                    onClick={() => {
                      setEditing(e.id)
                      setDraft(e.note)
                    }}
                  >
                    {e.note ? 'Edit note' : 'Add note'}
                  </button>
                )}
                <button className="btn btn-ghost small" onClick={() => remove.mutate(e.id)}>
                  Remove
                </button>
              </div>
            ))}
          </div>
        </section>
      ))}
    </div>
  )
}
