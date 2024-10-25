import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useUser } from '../auth'
import { useSocialActions, useTitleReviews, type PublicReview } from '../social'
import { Avatar } from './Avatar'
import { Star } from './Star'

// Public reviews of a title, from people who chose to be seen.
export function PublicReviews({ kind, id }: { kind: string; id: number }) {
  const reviews = useTitleReviews(kind, id)
  if (!reviews.data || reviews.data.length === 0) return null
  return (
    <section className="row-section public-reviews">
      <h2>Reviews</h2>
      <div className="review-list">
        {reviews.data.map((r) => (
          <ReviewCard key={r.author_id} r={r} />
        ))}
      </div>
    </section>
  )
}

export function ReviewCard({ r, showTitle = false }: { r: PublicReview; showTitle?: boolean }) {
  const { data: user } = useUser()
  const { like } = useSocialActions()
  const [shown, setShown] = useState(!r.spoilers)
  const mine = user?.id === r.author_id
  return (
    <article className="review-card">
      <div className="review-head">
        <Link to={`/u/${r.username}`} className="review-author">
          <Avatar person={{ id: r.author_id, username: r.username, name: r.author_name, picture: r.picture }} size={32} />
          <span>
            <span className="person-name">{r.author_name}</span>
            <span className="muted small"> @{r.username}</span>
          </span>
        </Link>
        <span className="stars-static" aria-label={`${r.stars} stars`}>
          {Array.from({ length: r.stars }, (_, i) => (
            <Star key={i} filled />
          ))}
        </span>
      </div>
      {showTitle && r.title && (
        <Link to={`/title/${r.title.kind}/${r.title.id}`} className="link">
          {r.title.title}
        </Link>
      )}
      {shown ? (
        <p className="review-text">{r.review}</p>
      ) : (
        <button className="btn btn-ghost small" onClick={() => setShown(true)}>
          Has spoilers. Show anyway
        </button>
      )}
      <div className="shelf-row">
        <button
          className={`chip ${r.liked_by_me ? 'on' : ''}`}
          disabled={!user || mine || like.isPending}
          onClick={() => like.mutate({ username: r.username, kind: r.title.kind, id: r.title.id, on: !r.liked_by_me })}
          aria-pressed={r.liked_by_me}
        >
          <Heart filled={r.liked_by_me} />
          {r.likes > 0 ? r.likes : 'Like'}
        </button>
        <span className="muted small">{new Date(r.rated_at).toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' })}</span>
      </div>
    </article>
  )
}

function Heart({ filled }: { filled: boolean }) {
  return (
    <svg className="heart" viewBox="0 0 24 24" aria-hidden="true">
      <path
        d="M12 20.5s-7.5-4.6-9.3-9.3C1.4 7.6 3.6 4.5 6.8 4.5c1.9 0 3.4 1 4.2 2.4.8-1.4 2.3-2.4 4.2-2.4 3.2 0 5.4 3.1 4.1 6.7-1.8 4.7-9.3 9.3-9.3 9.3z"
        fill={filled ? 'currentColor' : 'none'}
        stroke="currentColor"
        strokeWidth="1.6"
        strokeLinejoin="round"
      />
    </svg>
  )
}
