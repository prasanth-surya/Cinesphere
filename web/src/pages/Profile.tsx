import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { poster } from '../api'
import { useUser } from '../auth'
import { Avatar } from '../components/Avatar'
import { ReviewCard } from '../components/PublicReviews'
import { TitleCard } from '../components/TitleCard'
import { usePeopleOf, useProfile, useSocialActions, type Person } from '../social'
import { Scroller } from '../components/Scroller'
import { Loading } from '../components/Loading'
import { usePageTitle } from '../title'

// Someone's public page: who they are, what they love, what they said.
export function Profile() {
  const { username = '' } = useParams()
  const { data: user } = useUser()
  const profile = useProfile(username)
  const { follow, block, report } = useSocialActions()
  const [people, setPeople] = useState<'followers' | 'following' | null>(null)
  const [reporting, setReporting] = useState(false)
  usePageTitle(profile.data ? profile.data.name : 'Profile')

  if (profile.isPending) return <Loading />
  if (profile.isError || !profile.data) {
    return (
      <div className="empty">
        <h2>No one here</h2>
        <p className="muted">That profile is private, or does not exist.</p>
      </div>
    )
  }
  const p = profile.data

  return (
    <div className="profile-page">
      <header className="profile-head">
        <Avatar person={p} size={96} />
        <div className="profile-who">
          <h1 style={{ margin: 0 }}>{p.name}</h1>
          <p className="muted" style={{ margin: 0 }}>
            @{p.username}
            {!p.public && ' · Private'}
          </p>
          {p.bio && <p className="bio">{p.bio}</p>}
          <div className="shelf-row">
            <button className="btn btn-ghost small" onClick={() => setPeople(people === 'followers' ? null : 'followers')}>
              {p.followers} {p.followers === 1 ? 'follower' : 'followers'}
            </button>
            <button className="btn btn-ghost small" onClick={() => setPeople(people === 'following' ? null : 'following')}>
              {p.following} following
            </button>
          </div>
        </div>
        <div className="profile-actions">
          {p.me ? (
            <Link to="/settings#public" className="btn btn-ghost">
              Edit profile
            </Link>
          ) : user ? (
            <>
              <button className={p.followed_by_me ? 'btn btn-ghost' : 'btn'} disabled={follow.isPending || p.blocked_by_me} onClick={() => follow.mutate({ username: p.username, on: !p.followed_by_me })}>
                {p.followed_by_me ? 'Following' : 'Follow'}
              </button>
              <button className="btn btn-ghost small" onClick={() => block.mutate({ username: p.username, on: !p.blocked_by_me })} disabled={block.isPending}>
                {p.blocked_by_me ? 'Unblock' : 'Block'}
              </button>
              <button className="btn btn-ghost small" onClick={() => setReporting(!reporting)}>
                Report
              </button>
            </>
          ) : (
            <Link to="/sign-in" className="btn">
              Sign in to follow
            </Link>
          )}
        </div>
      </header>
      {reporting && (
        <form
          className="card form"
          onSubmit={(e) => {
            e.preventDefault()
            const reason = (new FormData(e.currentTarget).get('reason') as string).trim()
            report.mutate({ username: p.username, kind: '', tmdb_id: 0, reason }, { onSuccess: () => setReporting(false) })
          }}
        >
          <label>
            What is wrong with this profile?
            <textarea name="reason" rows={3} required maxLength={1000} autoFocus />
          </label>
          <div className="shelf-row">
            <button className="btn" disabled={report.isPending}>
              Send report
            </button>
            <button type="button" className="btn btn-ghost" onClick={() => setReporting(false)}>
              Cancel
            </button>
          </div>
        </form>
      )}
      {people && <PeopleList username={p.username} which={people} />}
      {p.favourites.length > 0 && (
        <section className="row-section">
          <h2>Favourites</h2>
          <Scroller>
            {p.favourites.map((t) => (
              <div key={t.id} className="card-slot">
                <TitleCard title={t} />
              </div>
            ))}
          </Scroller>
        </section>
      )}
      {p.collections.length > 0 && (
        <section className="row-section">
          <h2>Collections</h2>
          <div className="grid">
            {p.collections.map((c) => (
              <Link key={c.id} to={`/collections/${c.id}`} className="title-card">
                <div className="poster">{c.cover ? <img src={poster(c.cover)} alt="" /> : <div className="poster-empty">{c.name}</div>}</div>
                <div className="title-card-text">
                  <span className="title-name">{c.name}</span>
                  <span className="muted small">
                    {c.count} {c.count === 1 ? 'title' : 'titles'}
                  </span>
                </div>
              </Link>
            ))}
          </div>
        </section>
      )}
      {p.reviews.length > 0 && (
        <section className="row-section">
          <h2>Reviews</h2>
          <div className="review-list">
            {p.reviews.map((r) => (
              <ReviewCard key={`${r.title.kind}-${r.title.id}`} r={r} showTitle />
            ))}
          </div>
        </section>
      )}
      {p.favourites.length + p.collections.length + p.reviews.length === 0 && (
        <p className="muted">{p.me ? 'Favourites, public collections and public reviews show up here.' : 'Nothing public yet.'}</p>
      )}
    </div>
  )
}

function PeopleList({ username, which }: { username: string; which: 'followers' | 'following' }) {
  const list = usePeopleOf(username, which, true)
  if (!list.data) return null
  return (
    <section className="card">
      <h2>{which === 'followers' ? 'Followers' : 'Following'}</h2>
      {list.data.length === 0 ? <p className="muted">No one yet.</p> : <PeopleRows people={list.data} />}
    </section>
  )
}

export function PeopleRows({ people }: { people: Person[] }) {
  return (
    <div className="people">
      {people.map((p) => (
        <Link key={p.id} to={`/u/${p.username}`} className="person-row">
          <Avatar person={p} size={36} />
          <span className="person-name">{p.name}</span>
          <span className="muted small">@{p.username}</span>
        </Link>
      ))}
    </div>
  )
}
