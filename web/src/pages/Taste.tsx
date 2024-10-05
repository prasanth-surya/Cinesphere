import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link, Navigate } from 'react-router-dom'
import { api, type Title } from '../api'
import { useUser } from '../auth'
import { Row } from '../components/Row'
import { Star } from '../components/Star'
import { TitleCard } from '../components/TitleCard'
import { usePageTitle } from '../title'

interface Count {
  key: string
  name: string
  count: number
}

interface Summary {
  movies: number
  shows: number
  episodes: number
  rewatches: number
  this_year: number
  this_month: number
  ratings: number
  average_stars: number
  genres: Count[]
  languages: Count[]
  decades: Count[]
  by_month: { month: string; count: number }[]
  highest_rated: (Title & { stars: number })[]
  first_watched: string
  diary_entries: number
}

const monthLabel = (ym: string) => new Date(ym + '-01T00:00:00').toLocaleDateString(undefined, { month: 'short' })

export function Taste() {
  usePageTitle('Your taste')
  const { data: user, isPending } = useUser()
  const [year, setYear] = useState(0)
  const stats = useQuery({
    queryKey: ['stats', year],
    queryFn: () => api.get<Summary>(`/api/stats${year ? `?year=${year}` : ''}`),
    enabled: !!user,
  })

  if (isPending) return null
  if (!user) return <Navigate to="/sign-in" replace />
  if (stats.isPending) return <p className="muted">Adding things up…</p>
  if (stats.isError || !stats.data) return <p className="error">Could not load your statistics.</p>
  const s = stats.data
  const thisYear = new Date().getFullYear()

  if (s.diary_entries === 0 && s.ratings === 0)
    return (
      <div className="empty">
        <h1>Your taste, in numbers</h1>
        <p className="muted">
          Once you log a few watches in your <Link to="/diary">diary</Link>, this page shows what you watch most, in which languages and from which decades.
        </p>
      </div>
    )

  return (
    <div className="taste">
      <div className="browse-head">
        <h1 style={{ margin: 0 }}>Your taste</h1>
        <Link to={`/recap/${thisYear}`} className="btn btn-ghost small">
          {thisYear} recap
        </Link>
        <div className="chips">
          {[0, thisYear, thisYear - 1].map((y) => (
            <button key={y} className={`chip ${year === y ? 'on' : ''}`} onClick={() => setYear(y)}>
              {y === 0 ? 'All time' : y}
            </button>
          ))}
        </div>
      </div>

      <div className="tiles">
        <Tile n={s.movies} label="movies" />
        <Tile n={s.shows} label="shows" />
        <Tile n={s.episodes} label="episodes" />
        <Tile n={s.rewatches} label="rewatches" />
        {year === 0 && <Tile n={s.this_year} label="this year" />}
        {year === 0 && <Tile n={s.this_month} label="this month" />}
        <Tile n={s.ratings ? s.average_stars.toFixed(1) : '–'} label="average stars" icon />
      </div>

      <div className="charts">
        <Bars title="Genres" items={s.genres} />
        <Bars title="Languages" items={s.languages} />
        <Bars title="Decades" items={s.decades} />
      </div>

      {s.by_month.length > 1 && (
        <section className="card">
          <h2>Watching by month</h2>
          <div className="months">
            {s.by_month.map((m) => {
              const max = Math.max(...s.by_month.map((x) => x.count))
              return (
                <div key={m.month} className="month">
                  <div className="month-bar" style={{ height: `${Math.max(6, (m.count / max) * 100)}%` }} title={`${m.count} in ${m.month}`} />
                  <span className="muted small">{monthLabel(m.month)}</span>
                </div>
              )
            })}
          </div>
        </section>
      )}

      {s.highest_rated.length > 0 && (
        <Row title="Your highest rated">
          {s.highest_rated.map((t) => (
            <div key={`${t.kind}-${t.id}`} className="card-slot">
              <TitleCard title={t} />
              <span className="muted small meta">
                {Array.from({ length: t.stars }, (_, i) => (
                  <Star key={i} size={12} />
                ))}
              </span>
            </div>
          ))}
        </Row>
      )}
      {s.first_watched && (
        <p className="muted small">
          Diary since {new Date(s.first_watched + 'T00:00:00').toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' })}.
        </p>
      )}
    </div>
  )
}

function Tile({ n, label, icon }: { n: number | string; label: string; icon?: boolean }) {
  return (
    <div className="tile">
      <span className="tile-n">
        {n}
        {icon && n !== '–' && <Star size={16} />}
      </span>
      <span className="muted small">{label}</span>
    </div>
  )
}

function Bars({ title, items }: { title: string; items: Count[] }) {
  if (items.length === 0) return null
  const max = Math.max(...items.map((i) => i.count))
  return (
    <section className="card">
      <h2>{title}</h2>
      <div className="bars">
        {items.map((i) => (
          <div key={i.key} className="bar-row">
            <span className="bar-label">{i.name}</span>
            <div className="bar-track">
              <div className="bar" style={{ width: `${(i.count / max) * 100}%` }} />
            </div>
            <span className="muted small">{i.count}</span>
          </div>
        ))}
      </div>
    </section>
  )
}
