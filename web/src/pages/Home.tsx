import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { api, poster, year, type Title } from '../api'
import { useUser } from '../auth'
import { Row } from '../components/Row'
import { SkeletonGrid } from '../components/Skeleton'
import { TitleCard } from '../components/TitleCard'
import { usePageTitle } from '../title'
import { openOnboarding } from '../onboarding'
import { useGiveVerdict } from '../feedback'
import { useProfile } from '../profile'

interface HomePage {
  rows: { key: string; title: string; reason?: string; titles: Title[] }[]
  random: Title | null
}

export function Home() {
  const { data: user } = useUser()
  const profile = useProfile(!!user)
  const give = useGiveVerdict()
  usePageTitle()
  const home = useQuery({
    queryKey: ['home', user?.id ?? 'anon'],
    queryFn: () => api.get<HomePage>('/api/home'),
    staleTime: 5 * 60 * 1000,
  })

  if (home.isPending)
    return (
      <div className="home">
        <div className="hero skeleton" />
        <section className="row-section">
          <div className="skeleton line wide" />
          <SkeletonGrid row count={8} />
        </section>
        <section className="row-section">
          <div className="skeleton line wide" />
          <SkeletonGrid row count={8} />
        </section>
      </div>
    )
  if (home.isError || !home.data) return <p className="error">Could not load the home page.</p>
  const { rows, random } = home.data
  const needsOnboarding = user && profile.data && !profile.data.onboarded_at

  return (
    <div className="home">
      {random && (
        <Link to={`/title/${random.kind}/${random.id}`} className="hero" style={{ backgroundImage: random.backdrop_path ? `url(${poster(random.backdrop_path, 'w1280')})` : undefined }}>
          <div className="hero-text">
            <span className="muted small">{user ? 'Tonight, maybe' : 'Trending'}</span>
            <h1>{random.title}</h1>
            <p className="muted">
              {[year(random.release_date), random.kind === 'tv' ? 'Series' : 'Movie'].filter(Boolean).join(' · ')}
            </p>
            <p className="hero-overview">{random.overview}</p>
          </div>
        </Link>
      )}

      {!user && (
        <div className="card welcome">
          <h2>Find something you'll actually like</h2>
          <p className="muted">Tell Cinesphere what you watch and in which languages, and the home page becomes yours.</p>
          <div className="onboarding-actions" style={{ justifyContent: 'flex-start' }}>
            <Link className="btn" to="/sign-up">
              Join
            </Link>
            <Link className="btn btn-ghost" to="/sign-in">
              Sign in
            </Link>
          </div>
        </div>
      )}
      {needsOnboarding && (
        <div className="card welcome">
          <h2>A few questions first</h2>
          <p className="muted">Five minutes, and the picks will be about you.</p>
          <button className="btn" onClick={openOnboarding}>
            Start
          </button>
        </div>
      )}

      <div className="quick-links">
        <Link to="/mood" className="quick">
          <span className="quick-title">Explore by mood</span>
          <span className="muted small">Light, thrilling, emotional…</span>
        </Link>
        <Link to="/discover?hidden=1&rating=7" className="quick">
          <span className="quick-title">Hidden gems</span>
          <span className="muted small">Well rated, rarely seen</span>
        </Link>
        {user && (
          <Link to="/suggest" className="quick">
            <span className="quick-title">Pick for tonight</span>
            <span className="muted small">Three questions, three picks</span>
          </Link>
        )}
        <Link to="/discover?kind=tv" className="quick">
          <span className="quick-title">Series & TV</span>
          <span className="muted small">Browse by genre and language</span>
        </Link>
      </div>
      {rows.map((r) => (
        <Row key={r.key} title={r.title} reason={r.reason}>
          {r.titles.map((t) => (
            <div key={`${t.kind}-${t.id}`} className="card-slot hideable">
              <TitleCard title={t} />
              {user && !['watchlist', 'recent'].includes(r.key) && (
                <button className="hide-card" title="Not interested" aria-label={`Hide ${t.title}`} onClick={() => give.mutate({ kind: t.kind, id: t.id, verdict: 'hide' })}>
                  ×
                </button>
              )}
            </div>
          ))}
        </Row>
      ))}
    </div>
  )
}
