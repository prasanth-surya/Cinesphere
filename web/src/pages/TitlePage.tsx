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
import { hiddenAt, useSafeMode } from '../safe'

export function TitlePage() {
  const { kind = 'movie', id = '' } = useParams()
  const title = useTitle(kind, id)
  const genres = useGenres()
  const languages = useLanguages()
  const extras = useExtras(kind, id)
  const { data: user } = useUser()
  const watchlist = useWatchlist(!!user)
  const { add, remove, watched } = useWatchlistActions()
  const [level, setLevel] = useSafeMode()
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
  if (level !== 'off' && extras.data && hiddenAt(level, extras.data.certification)) {
    const cert = extras.data.certification
    return (
      <div className="empty curtain">
        <h2>{cert ? `Rated ${cert}` : 'Not rated'}</h2>
        <p className="muted">
          {level === 'kids'
            ? cert
              ? `${t.title} is rated ${cert}, which is not a children's certificate, so Kids mode keeps it hidden.`
              : `${t.title} has no certificate, so Kids mode keeps it hidden.`
            : `${t.title} is rated for adults, so safe mode keeps it hidden.`}
        </p>
        <div className="shelf-row" style={{ justifyContent: 'center' }}>
          <Link to="/" className="btn btn-ghost">
            Back home
          </Link>
          <button className="btn" onClick={() => setLevel('off')}>
            Show everything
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
              outOn={t.release_date && t.release_date > today() ? t.release_date : !t.release_date && unmade.has(extras.data?.status ?? '') ? 'tba' : ''}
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

const today = () => {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

const longDate = (iso: string) => new Date(iso + 'T00:00:00').toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' })

// TMDB statuses for a title still being made; with no date, these say
// it is not out.
const unmade = new Set(['Rumored', 'Planned', 'In Production', 'Post Production'])

function Shelf({
  kind,
  id,
  outOn,
  entry,
  onAdd,
  onRemove,
  onWatched,
}: {
  kind: string
  id: number
  outOn: string
  entry?: { watched_at: string | null }
  onAdd: () => void
  onRemove: () => void
  onWatched: (watched: boolean) => void
}) {
  return (
    <div className="shelf">
      <div className="actions">
        {entry ? (
          <button className="btn btn-ghost on" onClick={onRemove} aria-pressed="true" title="Remove from watchlist">
            <Bookmark filled />
            In watchlist
          </button>
        ) : (
          <button className="btn btn-ghost" onClick={onAdd}>
            <Bookmark />
            Watchlist
          </button>
        )}
        {entry && !outOn && (
          <button className={`btn btn-ghost ${entry.watched_at ? 'on' : ''}`} onClick={() => onWatched(!entry.watched_at)} aria-pressed={!!entry.watched_at}>
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
              <path d="M1 12s4-7 11-7 11 7 11 7-4 7-11 7-11-7-11-7z" />
              <circle cx="12" cy="12" r="3" />
            </svg>
            {entry.watched_at ? 'Watched' : 'Mark watched'}
          </button>
        )}
        {outOn ? <span className="coming">{outOn === 'tba' ? 'Not out yet' : `Out on ${longDate(outOn)}`}</span> : <LogWatch kind={kind} id={id} />}
        {!outOn && <ReviewBox kind={kind} id={id} />}
        <AddToCollection kind={kind} id={id} />
      </div>
      {outOn && <p className="muted small">Ratings and reviews open once it is out.</p>}
      <VerdictButtons kind={kind} id={id} />
    </div>
  )
}

function Bookmark({ filled = false }: { filled?: boolean }) {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill={filled ? 'currentColor' : 'none'} stroke="currentColor" strokeWidth="2" strokeLinejoin="round" aria-hidden="true">
      <path d="M6 3h12v18l-6-4-6 4z" />
    </svg>
  )
}
