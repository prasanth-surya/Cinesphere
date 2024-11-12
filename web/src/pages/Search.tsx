import { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link, useSearchParams } from 'react-router-dom'
import { api, poster, type Page } from '../api'
import { TitleCard } from '../components/TitleCard'
import { Scroller } from '../components/Scroller'
import { usePageTitle } from '../title'

interface PersonHit {
  id: number
  name: string
  known_for: string
  profile_path: string
  popularity: number
}

function useSearchAll(q: string) {
  return useQuery({
    queryKey: ['search-all', q],
    queryFn: async () => {
      const enc = encodeURIComponent(q)
      const [movies, tv, people] = await Promise.all([
        api.get<Page>(`/api/catalog/movie/search?q=${enc}`),
        api.get<Page>(`/api/catalog/tv/search?q=${enc}`),
        api.get<PersonHit[]>(`/api/people/search?q=${enc}`),
      ])
      return { movies: movies.results, tv: tv.results, people: people.slice(0, 8) }
    },
    enabled: q.trim().length > 1,
    placeholderData: (prev) => prev,
  })
}

export function Search() {
  const [sp, setSp] = useSearchParams()
  const q = sp.get('q') ?? ''
  usePageTitle(q ? `“${q}”` : 'Search')
  const [text, setText] = useState(q)
  useEffect(() => setText(q), [q])
  const results = useSearchAll(q)

  return (
    <div className="search-page">
      <form
        className="search"
        onSubmit={(e) => {
          e.preventDefault()
          setSp(text.trim() ? { q: text.trim() } : {})
        }}
      >
        <input value={text} onChange={(e) => setText(e.target.value)} placeholder="Search movies, series and people…" aria-label="Search" autoFocus />
        <button className="btn">Search</button>
      </form>
      {!q && <p className="muted">Try a title, an actor or a director.</p>}
      {results.isError && <p className="error">Search did not answer. Try again.</p>}
      {results.data && (
        <>
          {results.data.people.length > 0 && (
            <section className="row-section">
              <h2>People</h2>
              <Scroller>
                {results.data.people.map((p) => (
                  <Link key={p.id} to={`/person/${p.id}`} className="person">
                    <div className="avatar">{p.profile_path ? <img src={poster(p.profile_path, 'w185')} alt="" /> : <span>{p.name[0]}</span>}</div>
                    <span className="person-name">{p.name}</span>
                    <span className="muted small">{p.known_for === 'Acting' ? 'Actor' : p.known_for}</span>
                  </Link>
                ))}
              </Scroller>
            </section>
          )}
          <Group title="Movies" titles={results.data.movies} />
          <Group title="Series & TV" titles={results.data.tv} />
          {results.data.movies.length + results.data.tv.length + results.data.people.length === 0 && <p className="muted">Nothing found for “{q}”.</p>}
        </>
      )}
    </div>
  )
}

function Group({ title, titles }: { title: string; titles: Page['results'] }) {
  if (titles.length === 0) return null
  return (
    <section className="row-section">
      <h2>{title}</h2>
      <div className="grid">
        {titles.map((t) => (
          <TitleCard key={`${t.kind}-${t.id}`} title={t} />
        ))}
      </div>
    </section>
  )
}
