import { Link, Navigate } from 'react-router-dom'
import { poster, year } from '../api'
import { useUser } from '../auth'
import { useWatchlist, useWatchlistActions } from '../library'
import { Loading } from '../components/Loading'
import { usePageTitle } from '../title'

const today = new Date().toISOString().slice(0, 10)

export function Watchlist() {
  usePageTitle('Watchlist')
  const { data: user, isPending } = useUser()
  const list = useWatchlist(!!user)
  const { remove, watched } = useWatchlistActions()

  if (isPending) return null
  if (!user) return <Navigate to="/sign-in" replace />
  if (list.isPending) return <Loading />
  if (list.isError) return <p className="error">Could not load your watchlist.</p>

  const toWatch = list.data.filter((e) => !e.watched_at)
  const done = list.data.filter((e) => e.watched_at)

  if (list.data.length === 0)
    return (
      <div className="empty">
        <h1>Your watchlist is empty</h1>
        <p className="muted">
          Find something on the <Link to="/discover">discover page</Link> and add it here.
        </p>
      </div>
    )

  const rows = (entries: typeof list.data) =>
    entries.map((e) => (
      <div key={`${e.kind}-${e.id}`} className="row">
        <Link to={`/title/${e.kind}/${e.id}`} className="row-poster">
          {e.poster_path && <img src={poster(e.poster_path, 'w154')} alt="" />}
        </Link>
        <div className="row-text">
          <Link to={`/title/${e.kind}/${e.id}`} className="title-name">
            {e.title}
          </Link>
          <span className="muted small">
            {year(e.release_date)} · {e.kind === 'tv' ? 'Series' : 'Movie'}
          </span>
        </div>
        {e.release_date && e.release_date > today ? (
          <span className="coming small">Out {new Date(e.release_date + 'T00:00:00').toLocaleDateString(undefined, { day: 'numeric', month: 'short' })}</span>
        ) : (
          <label className="check">
            <input
              type="checkbox"
              checked={!!e.watched_at}
              onChange={(ev) => watched.mutate({ kind: e.kind, id: e.id, watched: ev.target.checked })}
            />
            Watched
          </label>
        )}
        <button className="btn btn-ghost small" onClick={() => remove.mutate({ kind: e.kind, id: e.id })}>
          Remove
        </button>
      </div>
    ))

  return (
    <div>
      <h1>Watchlist</h1>
      {toWatch.length > 0 && (
        <section>
          <h2>To watch</h2>
          <div className="rows">{rows(toWatch)}</div>
        </section>
      )}
      {done.length > 0 && (
        <section>
          <h2>Watched</h2>
          <div className="rows">{rows(done)}</div>
        </section>
      )}
    </div>
  )
}
