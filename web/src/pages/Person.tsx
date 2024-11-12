import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useParams } from 'react-router-dom'
import { api, poster, type Title } from '../api'
import { Row } from '../components/Row'
import { TitleCard } from '../components/TitleCard'
import { Loading } from '../components/Loading'

interface PersonDetails {
  id: number
  name: string
  biography: string
  birthday: string
  deathday: string
  place_of_birth: string
  known_for: string
  profile_path: string
  cast: Title[]
  crew: Title[]
}

const age = (birthday: string, deathday: string) => {
  if (!birthday) return ''
  const end = deathday ? new Date(deathday) : new Date()
  const years = Math.floor((end.getTime() - new Date(birthday).getTime()) / (365.25 * 24 * 3600 * 1000))
  return deathday ? `${birthday} – ${deathday} (${years})` : `Born ${birthday} (${years})`
}

export function Person() {
  const { id = '' } = useParams()
  const person = useQuery({ queryKey: ['person', id], queryFn: () => api.get<PersonDetails>(`/api/people/${id}`), staleTime: 60 * 60 * 1000 })
  const [more, setMore] = useState(false)
  if (person.isPending) return <Loading />
  if (person.isError || !person.data) return <p className="error">That person could not be found.</p>
  const p = person.data
  const bio = p.biography || ''
  const short = bio.length > 600 && !more ? bio.slice(0, 600).trimEnd() + '…' : bio
  const madeFirst = p.known_for === 'Directing' || p.known_for === 'Writing'
  const rows = [
    { key: 'crew', title: p.known_for === 'Writing' ? 'Written' : 'Directed or created', titles: p.crew },
    { key: 'cast', title: 'Acted in', titles: p.cast },
  ]
  if (!madeFirst) rows.reverse()

  return (
    <article className="person-page">
      <div className="title-body">
        <div className="poster large">{p.profile_path && <img src={poster(p.profile_path, 'w500')} alt="" />}</div>
        <div className="title-info">
          <h1>{p.name}</h1>
          <p className="muted">{[p.known_for === 'Acting' ? 'Actor' : p.known_for, age(p.birthday, p.deathday), p.place_of_birth].filter(Boolean).join(' · ')}</p>
          {bio && (
            <p className="overview" style={{ whiteSpace: 'pre-line' }}>
              {short}{' '}
              {bio.length > 600 && (
                <button className="chip" onClick={() => setMore(!more)}>
                  {more ? 'Less' : 'More'}
                </button>
              )}
            </p>
          )}
        </div>
      </div>
      <div className="extras">
        {rows.map(
          (r) =>
            r.titles.length > 0 && (
              <Row key={r.key} title={r.title}>
                {r.titles.map((t) => (
                  <div key={`${t.kind}-${t.id}`} className="card-slot">
                    <TitleCard title={t} />
                  </div>
                ))}
              </Row>
            ),
        )}
      </div>
    </article>
  )
}
