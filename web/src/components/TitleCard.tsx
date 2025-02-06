import { Link } from 'react-router-dom'
import { poster, year, type Title } from '../api'
import { Star } from './Star'

export function TitleCard({ title }: { title: Title }) {
  if (title.hidden) {
    return (
      <Link to={`/title/${title.kind}/${title.id}`} className="title-card hidden-card" aria-label={`Hidden by safe mode${title.certification ? `, rated ${title.certification}` : ''}`}>
        <div className="poster hidden-poster">
          <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinejoin="round" aria-hidden="true">
            <path d="M12 3l7 3v5c0 5-3.5 8.5-7 10-3.5-1.5-7-5-7-10V6z" />
          </svg>
          <span className="hidden-cert">{title.certification ? `Rated ${title.certification}` : 'Not rated'}</span>
        </div>
        <div className="title-card-text">
          <span className="title-name muted">Hidden</span>
          <span className="muted small">by safe mode</span>
        </div>
      </Link>
    )
  }
  return (
    <Link to={`/title/${title.kind}/${title.id}`} className="title-card">
      <div className="poster">
        {title.poster_path ? (
          <img src={poster(title.poster_path)} alt="" loading="lazy" />
        ) : (
          <div className="poster-empty">{title.title}</div>
        )}
      </div>
      <div className="title-card-text">
        <span className="title-name">{title.title}</span>
        <span className="muted small meta">
          {year(title.release_date)}
          {title.vote_average > 0 && (
            <>
              <span className="dot">·</span>
              <Star size={12} /> {title.vote_average.toFixed(1)}
            </>
          )}
        </span>
      </div>
    </Link>
  )
}
