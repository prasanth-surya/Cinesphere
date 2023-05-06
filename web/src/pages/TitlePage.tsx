import { useParams } from 'react-router-dom'
import { poster, year } from '../api'
import { useGenres, useLanguages, useTitle } from '../catalog'

export function TitlePage() {
  const { kind = 'movie', id = '' } = useParams()
  const title = useTitle(kind, id)
  const genres = useGenres()
  const languages = useLanguages()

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
          <p className="muted">
            {[year(t.release_date), lang, t.kind === 'tv' ? 'Series' : 'Movie'].filter(Boolean).join(' · ')}
            {t.vote_average > 0 && ` · ★ ${t.vote_average.toFixed(1)} (${t.vote_count.toLocaleString()})`}
          </p>
          <div className="chips static">
            {names.map((n) => (
              <span key={n} className="chip">
                {n}
              </span>
            ))}
          </div>
          <p className="overview">{t.overview || 'No description yet.'}</p>
        </div>
      </div>
    </article>
  )
}
