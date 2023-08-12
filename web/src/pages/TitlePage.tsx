import { Link, useParams } from 'react-router-dom'
import { poster, year } from '../api'
import { useUser } from '../auth'
import { useExtras, useGenres, useLanguages, useTitle } from '../catalog'
import { Star } from '../components/Star'
import { Stars } from '../components/Stars'
import { useRate, useRatings, useWatchlist, useWatchlistActions } from '../library'
import { TitleExtras, TitleFacts } from './TitleExtras'

export function TitlePage() {
  const { kind = 'movie', id = '' } = useParams()
  const title = useTitle(kind, id)
  const genres = useGenres()
  const languages = useLanguages()
  const extras = useExtras(kind, id)
  const { data: user } = useUser()
  const watchlist = useWatchlist(!!user)
  const ratings = useRatings(!!user)
  const { add, remove, watched } = useWatchlistActions()
  const { rate, unrate } = useRate()

  if (title.isPending) return <p className="muted">Loading…</p>
  if (title.isError || !title.data) return <p className="error">That title could not be found.</p>
  const t = title.data
  const names = (genres.data?.[t.kind] ?? []).filter((g) => t.genre_ids.includes(g.id)).map((g) => g.name)
  const lang = languages.data?.find((l) => l.iso_639_1 === t.original_language)?.english_name

  return (
    <article className="title-page">
      {t.backdrop_path && <div className="backdrop" style={{ backgroundImage: `url(${poster(t.backdrop_path, 'w1280')})` }} />}
      <div className="title-body">
        <div className="poster large">{t.poster_path && <img src={poster(t.poster_path, 'w500')} alt="" />}</div>
        <div className="title-info">
          <h1>{t.title}</h1>
          {t.original_title !== t.title && <p className="muted">{t.original_title}</p>}
          <p className="muted meta">
            {[year(t.release_date), lang, t.kind === 'tv' ? 'Series' : 'Movie'].filter(Boolean).join(' · ')}
            {t.vote_average > 0 && (
              <>
                <span className="dot">·</span>
                <Star /> {t.vote_average.toFixed(1)} ({t.vote_count.toLocaleString()})
              </>
            )}
          </p>
          <div className="chips static">
            {names.map((n) => (
              <span key={n} className="chip">
                {n}
              </span>
            ))}
          </div>
          <TitleFacts t={t} extras={extras.data} />
          <p className="overview">{t.overview || 'No description yet.'}</p>
          {user ? (
            <Shelf
              entry={watchlist.data?.find((e) => e.kind === t.kind && e.id === t.id)}
              rating={ratings.data?.find((r) => r.kind === t.kind && r.tmdb_id === t.id)}
              onAdd={() => add.mutate({ kind: t.kind, id: t.id })}
              onRemove={() => remove.mutate({ kind: t.kind, id: t.id })}
              onWatched={(w) => watched.mutate({ kind: t.kind, id: t.id, watched: w })}
              onRate={(stars) => rate.mutate({ kind: t.kind, id: t.id, stars })}
              onUnrate={() => unrate.mutate({ kind: t.kind, id: t.id })}
            />
          ) : (
            <p className="muted">
              <Link to="/sign-in">Sign in</Link> to add this to your watchlist or rate it.
            </p>
          )}
        </div>
      </div>
      <TitleExtras t={t} />
    </article>
  )
}

function Shelf({
  entry,
  rating,
  onAdd,
  onRemove,
  onWatched,
  onRate,
  onUnrate,
}: {
  entry?: { watched_at: string | null }
  rating?: { stars: number }
  onAdd: () => void
  onRemove: () => void
  onWatched: (watched: boolean) => void
  onRate: (stars: number) => void
  onUnrate: () => void
}) {
  return (
    <div className="shelf">
      <div className="shelf-row">
        {entry ? (
          <>
            <button className="btn btn-ghost" onClick={onRemove}>
              Remove from watchlist
            </button>
            <label className="check">
              <input type="checkbox" checked={!!entry.watched_at} onChange={(e) => onWatched(e.target.checked)} />
              Watched
            </label>
          </>
        ) : (
          <button className="btn" onClick={onAdd}>
            + Watchlist
          </button>
        )}
      </div>
      <div className="shelf-row">
        <Stars value={rating?.stars ?? 0} onChange={onRate} />
        {rating && (
          <button className="btn btn-ghost small" onClick={onUnrate}>
            Clear rating
          </button>
        )}
      </div>
    </div>
  )
}
