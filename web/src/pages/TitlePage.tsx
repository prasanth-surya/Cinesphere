import { Link, useParams } from 'react-router-dom'
import { poster, year } from '../api'
import { useUser } from '../auth'
import { useExtras, useGenres, useLanguages, useTitle } from '../catalog'
import { Star } from '../components/Star'
import { AddToCollection } from '../components/AddToCollection'
import { LogWatch } from '../components/LogWatch'
import { ReviewBox } from '../components/ReviewBox'
import { PublicReviews } from '../components/PublicReviews'
import { VerdictButtons } from '../components/VerdictButtons'
import { useWatchlist, useWatchlistActions } from '../library'
import { TitleExtras, TitleFacts } from './TitleExtras'
import { usePageTitle } from '../title'
import { adultRated, useSafeMode } from '../safe'

export function TitlePage() {
  const { kind = 'movie', id = '' } = useParams()
  const title = useTitle(kind, id)
  const genres = useGenres()
  const languages = useLanguages()
  const extras = useExtras(kind, id)
  const { data: user } = useUser()
  const watchlist = useWatchlist(!!user)
  const { add, remove, watched } = useWatchlistActions()
  const [safe, setSafe] = useSafeMode()
  usePageTitle(title.data?.title)

  if (title.isPending)
    return (
      <div className="title-body">
        <div className="poster large skeleton" />
        <div className="title-info">
          <div className="skeleton line wide" />
          <div className="skeleton line" />
          <div className="skeleton block" />
        </div>
      </div>
    )
  if (title.isError || !title.data) return <p className="error">That title could not be found.</p>
  const t = title.data
  if (safe && extras.data && adultRated(extras.data.certification)) {
    return (
      <div className="empty curtain">
        <h2>Rated {extras.data.certification}</h2>
        <p className="muted">{t.title} is rated for adults, so safe mode keeps it hidden.</p>
        <div className="shelf-row" style={{ justifyContent: 'center' }}>
          <Link to="/" className="btn btn-ghost">
            Back home
          </Link>
          <button className="btn" onClick={() => setSafe(false)}>
            Switch safe mode off
          </button>
        </div>
      </div>
    )
  }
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
              kind={t.kind}
              id={t.id}
              entry={watchlist.data?.find((e) => e.kind === t.kind && e.id === t.id)}
              onAdd={() => add.mutate({ kind: t.kind, id: t.id })}
              onRemove={() => remove.mutate({ kind: t.kind, id: t.id })}
              onWatched={(w) => watched.mutate({ kind: t.kind, id: t.id, watched: w })}
            />
          ) : (
            <p className="muted">
              <Link to="/sign-in">Sign in</Link> to add this to your watchlist or rate it.
            </p>
          )}
        </div>
      </div>
      <TitleExtras t={t} />
      <PublicReviews kind={t.kind} id={t.id} />
    </article>
  )
}

function Shelf({
  kind,
  id,
  entry,
  onAdd,
  onRemove,
  onWatched,
}: {
  kind: string
  id: number
  entry?: { watched_at: string | null }
  onAdd: () => void
  onRemove: () => void
  onWatched: (watched: boolean) => void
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
          <button className="btn btn-ghost" onClick={onAdd}>
            + Watchlist
          </button>
        )}
        <LogWatch kind={kind} id={id} />
      </div>
      <ReviewBox kind={kind} id={id} />
      <AddToCollection kind={kind} id={id} />
      <VerdictButtons kind={kind} id={id} />
    </div>
  )
}
