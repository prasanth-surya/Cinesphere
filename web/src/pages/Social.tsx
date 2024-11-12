import { useState } from 'react'
import { Link, Navigate } from 'react-router-dom'
import { poster, year } from '../api'
import { useUser } from '../auth'
import { Avatar } from '../components/Avatar'
import { Star } from '../components/Star'
import { useFeed, useMe, usePeopleSearch, type FeedItem } from '../social'
import { Loading } from '../components/Loading'
import { usePageTitle } from '../title'
import { PeopleRows } from './Profile'

// What the people you follow have been watching, and a way to find more of them.
export function Social() {
  usePageTitle('Social')
  const { data: user, isPending } = useUser()
  const me = useMe(!!user)
  const feed = useFeed(!!user)
  const [q, setQ] = useState('')
  const found = usePeopleSearch(q)

  if (isPending) return null
  if (!user) return <Navigate to="/sign-in" replace />

  return (
    <div className="social-page">
      <div className="browse-head">
        <h1 style={{ margin: 0 }}>Social</h1>
        {me.data?.username ? (
          <Link to={`/u/${me.data.username}`} className="btn btn-ghost">
            My profile
          </Link>
        ) : (
          <Link to="/settings#public" className="btn">
            Pick a username
          </Link>
        )}
      </div>
      <form className="search" onSubmit={(e) => e.preventDefault()} role="search">
        <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Find people by name or username" aria-label="Find people" />
      </form>
      {q.trim().length >= 2 && (
        <section className="card">
          {found.data && found.data.length === 0 ? <p className="muted">No one by that name has a public profile.</p> : found.data ? <PeopleRows people={found.data} /> : null}
        </section>
      )}
      {feed.isPending ? (
        <Loading />
      ) : feed.isError ? (
        <p className="error">Could not load the feed.</p>
      ) : feed.data.length === 0 ? (
        <div className="empty">
          <h2>Quiet here</h2>
          <p className="muted">Follow a few people and what they watch, review and collect shows up here.</p>
        </div>
      ) : (
        <div className="feed">
          {feed.data.map((it, i) => (
            <FeedRow key={i} it={it} />
          ))}
        </div>
      )}
    </div>
  )
}

const when = (iso: string) => {
  const d = new Date(iso)
  const days = Math.floor((Date.now() - d.getTime()) / 86400000)
  if (days <= 0) return 'today'
  if (days === 1) return 'yesterday'
  if (days < 7) return `${days} days ago`
  return d.toLocaleDateString(undefined, { day: 'numeric', month: 'short' })
}

function FeedRow({ it }: { it: FeedItem }) {
  const verb = it.kind === 'watched' ? 'watched' : it.kind === 'reviewed' ? 'reviewed' : 'made a collection'
  return (
    <article className="feed-row">
      <Link to={`/u/${it.person.username}`} className="feed-who">
        <Avatar person={it.person} size={36} />
      </Link>
      <div className="feed-text">
        <p className="feed-line">
          <Link to={`/u/${it.person.username}`} className="person-name">
            {it.person.name}
          </Link>{' '}
          <span className="muted">{verb}</span>{' '}
          {it.title && (
            <Link to={`/title/${it.title.kind}/${it.title.id}`} className="link">
              {it.title.title}
              {year(it.title.release_date) && <span className="muted"> ({year(it.title.release_date)})</span>}
            </Link>
          )}
          {it.collection && (
            <Link to={`/collections/${it.collection.id}`} className="link">
              {it.collection.name}
            </Link>
          )}
          <span className="muted small"> · {when(it.at)}</span>
        </p>
        {it.kind === 'reviewed' && (
          <>
            <span className="stars-static" aria-label={`${it.stars} stars`}>
              {Array.from({ length: it.stars ?? 0 }, (_, i) => (
                <Star key={i} filled />
              ))}
            </span>
            {it.spoilers ? <p className="muted small">Review hidden: it has spoilers.</p> : <p className="review-text">{it.review}</p>}
          </>
        )}
      </div>
      {it.title?.poster_path && (
        <Link to={`/title/${it.title.kind}/${it.title.id}`} className="row-poster">
          <img src={poster(it.title.poster_path, 'w154')} alt="" />
        </Link>
      )}
    </article>
  )
}
