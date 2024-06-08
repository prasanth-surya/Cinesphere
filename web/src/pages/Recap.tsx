import { useQuery } from '@tanstack/react-query'
import { Link, Navigate, useParams } from 'react-router-dom'
import { api, type Title } from '../api'
import { useUser } from '../auth'
import { Row } from '../components/Row'
import { Star } from '../components/Star'
import { TitleCard } from '../components/TitleCard'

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
  ratings: number
  average_stars: number
  genres: Count[]
  languages: Count[]
  decades: Count[]
  by_month: { month: string; count: number }[]
  highest_rated: (Title & { stars: number })[]
  diary_entries: number
}

const monthName = (ym: string) => new Date(ym + '-01T00:00:00').toLocaleDateString(undefined, { month: 'long' })

function useYear(year: number, enabled: boolean) {
  return useQuery({ queryKey: ['stats', year], queryFn: () => api.get<Summary>(`/api/stats?year=${year}`), enabled })
}

// The year in review: the numbers, then how it compares with the year before.
export function Recap() {
  const { year: yearParam } = useParams()
  const year = Number(yearParam) || new Date().getFullYear()
  const { data: user, isPending } = useUser()
  const now = useYear(year, !!user)
  const before = useYear(year - 1, !!user)

  if (isPending) return null
  if (!user) return <Navigate to="/sign-in" replace />
  if (now.isPending) return <p className="muted">Adding things up…</p>
  if (now.isError || !now.data) return <p className="error">Could not load the recap.</p>
  const s = now.data
  const b = before.data

  if (s.diary_entries === 0)
    return (
      <div className="empty">
        <h1>{year}</h1>
        <p className="muted">
          Nothing in the <Link to="/diary">diary</Link> for {year} yet.
        </p>
      </div>
    )

  const busiest = [...s.by_month].sort((a, c) => c.count - a.count)[0]
  const topGenre = s.genres[0]
  const topLang = s.languages[0]
  const favourite = s.highest_rated[0]
  const shift = tasteShift(s, b)

  return (
    <div className="recap">
      <p className="muted small">Your year in film</p>
      <h1 className="recap-year">{year}</h1>
      <div className="tiles">
        <Tile n={s.movies} label="movies" />
        <Tile n={s.shows} label="shows" />
        <Tile n={s.episodes} label="episodes" />
        <Tile n={s.rewatches} label="rewatches" />
        <Tile n={s.ratings ? s.average_stars.toFixed(1) : '–'} label="average stars" icon />
      </div>
      <div className="recap-facts">
        {topGenre && (
          <Fact k="Most watched genre" v={`${topGenre.name}, ${topGenre.count} time${topGenre.count > 1 ? 's' : ''}`} />
        )}
        {topLang && <Fact k="Most watched language" v={topLang.name} />}
        {busiest && <Fact k="Busiest month" v={`${monthName(busiest.month)}, ${busiest.count} watch${busiest.count > 1 ? 'es' : ''}`} />}
        {s.decades.length > 0 && <Fact k="Oldest decade you visited" v={s.decades[0].name} />}
        {favourite && <Fact k="Your top pick" v={favourite.title} />}
      </div>
      {shift.length > 0 && (
        <section className="card">
          <h2>How {year} compared with {year - 1}</h2>
          <ul className="shift">
            {shift.map((line) => (
              <li key={line}>{line}</li>
            ))}
          </ul>
        </section>
      )}
      {s.highest_rated.length > 0 && (
        <Row title="Highest rated this year">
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
      <p className="muted small">
        <Link to={`/recap/${year - 1}`}>{year - 1}</Link> · <Link to="/taste">All time</Link>
      </p>
    </div>
  )
}

// A few plain sentences about what changed; nothing when there is no
// earlier year to compare with.
function tasteShift(now: Summary, before?: Summary): string[] {
  if (!before || before.diary_entries === 0) return []
  const out: string[] = []
  const total = now.movies + now.shows
  const prevTotal = before.movies + before.shows
  if (total !== prevTotal) out.push(total > prevTotal ? `You watched ${total - prevTotal} more than the year before.` : `You watched ${prevTotal - total} fewer than the year before.`)
  const share = (c: Count[], key: string, total: number) => (total ? (c.find((x) => x.key === key)?.count ?? 0) / total : 0)
  for (const g of now.genres.slice(0, 3)) {
    const a = share(now.genres, g.key, now.diary_entries)
    const p = share(before.genres, g.key, before.diary_entries)
    if (a - p > 0.15) out.push(`More ${g.name} than before.`)
  }
  for (const g of before.genres.slice(0, 3)) {
    const a = share(now.genres, g.key, now.diary_entries)
    const p = share(before.genres, g.key, before.diary_entries)
    if (p - a > 0.15) out.push(`Less ${g.name} this year.`)
  }
  for (const l of now.languages) {
    if (!before.languages.some((x) => x.key === l.key) && l.count >= 2) out.push(`${l.name} is new to your diary.`)
  }
  if (now.ratings && before.ratings && Math.abs(now.average_stars - before.average_stars) >= 0.5)
    out.push(now.average_stars > before.average_stars ? 'You rated things higher this year.' : 'You were a tougher critic this year.')
  return out.slice(0, 5)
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

function Fact({ k, v }: { k: string; v: string }) {
  return (
    <div className="fact">
      <span className="muted small">{k}</span>
      <span className="fact-v">{v}</span>
    </div>
  )
}
