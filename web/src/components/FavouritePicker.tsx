import { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { api, poster, year, type Page, type Title } from '../api'
import type { Favourite } from '../profile'

function useSearch(q: string) {
  return useQuery({
    queryKey: ['fav-search', q],
    queryFn: async () => {
      const [movies, tv] = await Promise.all([
        api.get<Page>(`/api/catalog/movie/search?q=${encodeURIComponent(q)}`),
        api.get<Page>(`/api/catalog/tv/search?q=${encodeURIComponent(q)}`),
      ])
      return [...movies.results.slice(0, 5), ...tv.results.slice(0, 3)].sort((a, b) => b.popularity - a.popularity)
    },
    enabled: q.trim().length > 1,
  })
}

function useTitles(favs: Favourite[]) {
  return useQuery({
    queryKey: ['fav-titles', favs.map((f) => `${f.kind}:${f.tmdb_id}`).join(',')],
    queryFn: () => Promise.all(favs.map((f) => api.get<Title>(`/api/catalog/${f.kind}/${f.tmdb_id}`))),
    enabled: favs.length > 0,
  })
}

// Search for titles and keep a handful as favourites.
export function FavouritePicker({ value, onChange, max = 5 }: { value: Favourite[]; onChange: (next: Favourite[]) => void; max?: number }) {
  const [text, setText] = useState('')
  const [q, setQ] = useState('')
  useEffect(() => {
    const id = setTimeout(() => setQ(text), 250)
    return () => clearTimeout(id)
  }, [text])
  const results = useSearch(q)
  const chosen = useTitles(value)
  const has = (t: Title) => value.some((f) => f.kind === t.kind && f.tmdb_id === t.id)

  return (
    <div className="fav-picker">
      {value.length > 0 && (
        <div className="fav-chosen">
          {(chosen.data ?? []).map((t) => (
            <div key={`${t.kind}-${t.id}`} className="fav">
              <div className="poster small">{t.poster_path && <img src={poster(t.poster_path, 'w154')} alt="" />}</div>
              <span className="small">{t.title}</span>
              <button type="button" className="chip" onClick={() => onChange(value.filter((f) => !(f.kind === t.kind && f.tmdb_id === t.id)))}>
                Remove
              </button>
            </div>
          ))}
        </div>
      )}
      {value.length < max && (
        <>
          <input value={text} onChange={(e) => setText(e.target.value)} placeholder="Search for a movie or show you love" aria-label="Search titles" />
          <div className="fav-results">
            {results.data?.map((t) => (
              <button
                key={`${t.kind}-${t.id}`}
                type="button"
                className="fav-result"
                disabled={has(t)}
                onClick={() => {
                  onChange([...value, { kind: t.kind, tmdb_id: t.id }])
                  setText('')
                }}
              >
                <div className="poster tiny">{t.poster_path && <img src={poster(t.poster_path, 'w92')} alt="" />}</div>
                <span className="title-name">{t.title}</span>
                <span className="muted small">
                  {year(t.release_date)} · {t.kind === 'tv' ? 'Series' : 'Movie'}
                </span>
              </button>
            ))}
            {q.trim().length > 1 && results.data?.length === 0 && <p className="muted small">Nothing found.</p>}
          </div>
        </>
      )}
      <p className="muted small">
        {value.length} of {max}. {value.length === 0 ? 'Optional, but it helps the picks.' : ''}
      </p>
    </div>
  )
}
