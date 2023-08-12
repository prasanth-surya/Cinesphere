import { useState } from 'react'
import { poster, year, type Title } from '../api'
import { useEpisodes, useExtras, type Extras, type Person } from '../catalog'
import { Row } from '../components/Row'
import { TitleCard } from '../components/TitleCard'

const minutes = (m: number) => (m >= 60 ? `${Math.floor(m / 60)}h ${m % 60 ? `${m % 60}m` : ''}`.trim() : `${m}m`)

export function TitleFacts({ t, extras }: { t: Title; extras: Extras | undefined }) {
  if (!extras) return null
  const bits = [
    extras.runtime ? (t.kind === 'tv' ? `${minutes(extras.runtime)} episodes` : minutes(extras.runtime)) : '',
    t.kind === 'tv' && extras.seasons.length ? `${extras.seasons.length} season${extras.seasons.length > 1 ? 's' : ''}` : '',
    t.kind === 'tv' && extras.episode_count ? `${extras.episode_count} episodes` : '',
    t.kind === 'tv' && extras.status ? extras.status : '',
    extras.certification,
  ].filter(Boolean)
  const director = extras.crew.filter((c) => c.role === 'Director' || c.role === 'Creator')
  const writers = extras.crew.filter((c) => ['Writer', 'Screenplay', 'Story'].includes(c.role))
  return (
    <div className="facts">
      {extras.tagline && <p className="tagline">{extras.tagline}</p>}
      {bits.length > 0 && <p className="muted">{bits.join(' · ')}</p>}
      {director.length > 0 && (
        <p className="muted">
          {t.kind === 'tv' ? 'Created by' : 'Directed by'} <span className="text">{names(director)}</span>
        </p>
      )}
      {writers.length > 0 && (
        <p className="muted">
          Written by <span className="text">{names(writers)}</span>
        </p>
      )}
    </div>
  )
}

const names = (people: Person[]) => Array.from(new Set(people.map((p) => p.name))).join(', ')

export function TitleExtras({ t }: { t: Title }) {
  const extras = useExtras(t.kind, String(t.id))
  const [trailerOpen, setTrailerOpen] = useState(false)
  if (extras.isPending) return <p className="muted">Loading more…</p>
  if (!extras.data) return null
  const e = extras.data
  return (
    <div className="extras">
      {e.trailer && (
        <section className="row-section">
          <h2>Trailer</h2>
          {trailerOpen ? (
            <div className="trailer">
              <iframe
                src={`https://www.youtube-nocookie.com/embed/${e.trailer.key}?autoplay=1`}
                title={e.trailer.name}
                allow="autoplay; encrypted-media; fullscreen"
                allowFullScreen
              />
            </div>
          ) : (
            <button className="trailer-button" onClick={() => setTrailerOpen(true)} style={{ backgroundImage: t.backdrop_path ? `url(${poster(t.backdrop_path, 'w780')})` : undefined }}>
              <span className="play">▶</span>
              <span>Play trailer</span>
            </button>
          )}
        </section>
      )}

      {e.providers && (e.providers.stream.length > 0 || e.providers.rent.length > 0 || e.providers.buy.length > 0) && (
        <section className="row-section">
          <h2>Where to watch</h2>
          <div className="providers">
            {(['stream', 'rent', 'buy'] as const).map((kind) =>
              e.providers![kind].length ? (
                <div key={kind} className="provider-group">
                  <span className="muted small">{kind === 'stream' ? 'Streaming' : kind === 'rent' ? 'Rent' : 'Buy'}</span>
                  <div className="logos">
                    {e.providers![kind].map((p) => (
                      <img key={p.provider_name} src={poster(p.logo_path, 'w92')} alt={p.provider_name} title={p.provider_name} />
                    ))}
                  </div>
                </div>
              ) : null,
            )}
          </div>
          <p className="muted small">
            Availability in India from TMDB and JustWatch; it changes often.{' '}
            {e.providers.link && (
              <a href={e.providers.link} target="_blank" rel="noreferrer" className="link">
                See all options
              </a>
            )}
          </p>
        </section>
      )}

      {t.kind === 'tv' && e.seasons.length > 0 && <Seasons id={String(t.id)} seasons={e.seasons} />}

      {e.cast.length > 0 && (
        <Row title="Cast">
          {e.cast.map((p) => (
            <div key={p.id} className="person">
              <div className="avatar">{p.profile_path ? <img src={poster(p.profile_path, 'w185')} alt="" /> : <span>{p.name[0]}</span>}</div>
              <span className="person-name">{p.name}</span>
              <span className="muted small">{p.role}</span>
            </div>
          ))}
        </Row>
      )}

      {e.similar.length > 0 && (
        <Row title="More like this">
          {e.similar.map((s) => (
            <div key={`${s.kind}-${s.id}`} className="card-slot">
              <TitleCard title={s} />
            </div>
          ))}
        </Row>
      )}

      {e.companies.length > 0 && <p className="muted small">Produced by {e.companies.slice(0, 3).join(', ')}</p>}
    </div>
  )
}

function Seasons({ id, seasons }: { id: string; seasons: Extras['seasons'] }) {
  const [open, setOpen] = useState<number | null>(null)
  const episodes = useEpisodes(id, open)
  return (
    <section className="row-section">
      <h2>Seasons</h2>
      <div className="seasons">
        {seasons.map((s) => (
          <div key={s.season_number} className={`season ${open === s.season_number ? 'open' : ''}`}>
            <button className="season-head" onClick={() => setOpen(open === s.season_number ? null : s.season_number)}>
              <span className="title-name">{s.name}</span>
              <span className="muted small">
                {[year(s.air_date), s.episode_count ? `${s.episode_count} episodes` : ''].filter(Boolean).join(' · ')}
              </span>
            </button>
            {open === s.season_number && (
              <div className="episodes">
                {episodes.isPending && <p className="muted small">Loading…</p>}
                {episodes.data?.map((ep) => (
                  <div key={ep.episode_number} className="episode">
                    <div className="still">{ep.still_path && <img src={poster(ep.still_path, 'w300')} alt="" loading="lazy" />}</div>
                    <div className="episode-text">
                      <span className="title-name">
                        {ep.episode_number}. {ep.name}
                      </span>
                      <span className="muted small">
                        {[ep.air_date, ep.runtime ? minutes(ep.runtime) : ''].filter(Boolean).join(' · ')}
                      </span>
                      {ep.overview && <p className="muted small overview">{ep.overview}</p>}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        ))}
      </div>
    </section>
  )
}
