import { Link } from 'react-router-dom'
import { poster, year, type Title } from '../api'
import { Star } from './Star'

export function TitleCard({ title }: { title: Title }) {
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
