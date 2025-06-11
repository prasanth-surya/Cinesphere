import { useEffect, useMemo, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { useNavigate } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { api, poster, year, type Page, type Title } from '../api'
import { forgetSearch, recentSearches, rememberSearch, useSearchAll, type PersonHit } from '../search'

type Row = { kind: 'recent'; q: string } | { kind: 'title'; t: Title } | { kind: 'person'; p: PersonHit } | { kind: 'all'; q: string }

// Search as a palette over the page: type and the results come as you go,
// arrows move, Enter opens. Empty, it offers recent searches and what is
// trending. Ctrl K or / opens it from anywhere.
export function SearchPalette({ onClose }: { onClose: () => void }) {
  const navigate = useNavigate()
  const [text, setText] = useState('')
  const [q, setQ] = useState('')
  const [cursor, setCursor] = useState(0)
  const [recent, setRecent] = useState(recentSearches)
  const input = useRef<HTMLInputElement>(null)
  const list = useRef<HTMLDivElement>(null)
  useEffect(() => {
    const t = setTimeout(() => setQ(text.trim()), 220)
    return () => clearTimeout(t)
  }, [text])
  useEffect(() => {
    input.current?.focus()
    const previous = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.body.style.overflow = previous
    }
  }, [])
  const hits = useSearchAll(q, 5)
  // Suggestions come from the light popular list, not the whole home page.
  const popular = useQuery({ queryKey: ['list', 'movie', 'popular', 1], queryFn: () => api.get<Page>('/api/lists/movie/popular'), staleTime: 10 * 60 * 1000, enabled: !q })
  const trending = popular.data?.results.slice(0, 6) ?? []

  // Placeholder rows while suggestions or results are on their way.
  const loadingRows = (n: number) =>
    Array.from({ length: n }, (_, i) => (
      <div key={`loading-${i}`} className="palette-row palette-loading" aria-hidden="true">
        <span className="palette-poster skeleton" />
        <span className="palette-text">
          <span className="skeleton line" style={{ width: `${55 - i * 8}%`, marginTop: 0 }} />
          <span className="skeleton line" style={{ width: '28%' }} />
        </span>
      </div>
    ))

  const rows = useMemo<Row[]>(() => {
    if (!q) return [...recent.map((r) => ({ kind: 'recent' as const, q: r })), ...trending.map((t) => ({ kind: 'title' as const, t }))]
    if (!hits.data) return []
    return [
      ...hits.data.movies.map((t) => ({ kind: 'title' as const, t })),
      ...hits.data.tv.map((t) => ({ kind: 'title' as const, t })),
      ...hits.data.people.map((p) => ({ kind: 'person' as const, p })),
      { kind: 'all' as const, q },
    ]
  }, [q, hits.data, recent, trending])
  useEffect(() => setCursor(0), [q, rows.length])

  const go = (row: Row) => {
    if (row.kind === 'recent') {
      setText(row.q)
      return
    }
    if (row.kind === 'all') {
      rememberSearch(row.q)
      navigate(`/search?q=${encodeURIComponent(row.q)}`)
    } else if (row.kind === 'title') {
      if (q) rememberSearch(q)
      navigate(`/title/${row.t.kind}/${row.t.id}`)
    } else {
      if (q) rememberSearch(q)
      navigate(`/person/${row.p.id}`)
    }
    onClose()
  }
  const onKey = (e: React.KeyboardEvent) => {
    if (e.key === 'Escape') onClose()
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      setCursor((c) => Math.min(c + 1, rows.length - 1))
    }
    if (e.key === 'ArrowUp') {
      e.preventDefault()
      setCursor((c) => Math.max(c - 1, 0))
    }
    if (e.key === 'Enter') {
      e.preventDefault()
      if (rows[cursor]) go(rows[cursor])
      else if (text.trim()) go({ kind: 'all', q: text.trim() })
    }
  }
  useEffect(() => {
    list.current?.querySelector<HTMLElement>(`[data-row="${cursor}"]`)?.scrollIntoView({ block: 'nearest' })
  }, [cursor])

  let i = -1
  const item = (row: Row, content: React.ReactNode) => {
    i += 1
    const index = i
    return (
      <button key={`${row.kind}-${index}`} data-row={index} className={`palette-row ${index === cursor ? 'on' : ''}`} onMouseEnter={() => setCursor(index)} onClick={() => go(row)} role="option" aria-selected={index === cursor}>
        {content}
      </button>
    )
  }
  const titleRow = (t: Title) =>
    item(
      { kind: 'title', t },
      <>
        <span className="palette-poster">{t.poster_path ? <img src={poster(t.poster_path, 'w92')} alt="" /> : null}</span>
        <span className="palette-text">
          <span className="palette-title">{t.title}</span>
          <span className="muted small">
            {[year(t.release_date), t.kind === 'tv' ? 'Series' : 'Movie'].filter(Boolean).join(' · ')}
          </span>
        </span>
        <Arrow />
      </>,
    )
  const section = (title: string, children: React.ReactNode[]) =>
    children.length > 0 && (
      <div className="palette-section" key={title}>
        <h3>{title}</h3>
        {children}
      </div>
    )

  return createPortal(
    <div className="palette-backdrop" onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
      <div className="palette" role="dialog" aria-modal="true" aria-label="Search" onKeyDown={onKey}>
        <div className="palette-input">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
            <circle cx="11" cy="11" r="7" />
            <path d="M20 20l-3.5-3.5" />
          </svg>
          <input ref={input} value={text} onChange={(e) => setText(e.target.value)} placeholder="Search movies, series and people" aria-label="Search" role="combobox" aria-expanded="true" aria-controls="palette-list" />
          {text ? (
            <button className="search-clear" aria-label="Clear" onClick={() => setText('')}>
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
                <path d="M6 6l12 12M18 6L6 18" />
              </svg>
            </button>
          ) : (
            <kbd>Esc</kbd>
          )}
        </div>
        <div className="palette-list" id="palette-list" role="listbox" ref={list}>
          {!q && (
            <>
              {section(
                'Recent',
                recent.map((r) =>
                  item(
                    { kind: 'recent', q: r },
                    <>
                      <span className="palette-icon" aria-hidden="true">
                        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round">
                          <circle cx="12" cy="12" r="9" />
                          <path d="M12 7v5l3 2" />
                        </svg>
                      </span>
                      <span className="palette-text">
                        <span className="palette-title">{r}</span>
                      </span>
                      <span
                        className="palette-forget"
                        role="button"
                        aria-label={`Forget ${r}`}
                        onClick={(e) => {
                          e.stopPropagation()
                          forgetSearch(r)
                          setRecent(recentSearches())
                        }}
                      >
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
                          <path d="M6 6l12 12M18 6L6 18" />
                        </svg>
                      </span>
                    </>,
                  ),
                ),
              )}
              {popular.isPending ? section('Trending now', loadingRows(4)) : section('Trending now', trending.map(titleRow))}
              {recent.length === 0 && trending.length === 0 && !popular.isPending && <p className="muted palette-hint">Try a title, an actor or a director.</p>}
            </>
          )}
          {q && hits.isPending && section('Searching…', loadingRows(4))}
          {q && hits.data && (
            <>
              {section('Movies', hits.data.movies.map(titleRow))}
              {section('Series & TV', hits.data.tv.map(titleRow))}
              {section(
                'People',
                hits.data.people.map((p) =>
                  item(
                    { kind: 'person', p },
                    <>
                      <span className="palette-poster round">{p.profile_path ? <img src={poster(p.profile_path, 'w92')} alt="" /> : <span>{p.name[0]}</span>}</span>
                      <span className="palette-text">
                        <span className="palette-title">{p.name}</span>
                        <span className="muted small">{p.known_for === 'Acting' ? 'Actor' : p.known_for}</span>
                      </span>
                      <Arrow />
                    </>,
                  ),
                ),
              )}
              {hits.data.movies.length + hits.data.tv.length + hits.data.people.length === 0 && <p className="muted palette-hint">Nothing by that name.</p>}
              {item(
                { kind: 'all', q },
                <>
                  <span className="palette-icon" aria-hidden="true">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
                      <circle cx="11" cy="11" r="7" />
                      <path d="M20 20l-3.5-3.5" />
                    </svg>
                  </span>
                  <span className="palette-text">
                    <span className="palette-title">All results for “{q}”</span>
                  </span>
                  <Arrow />
                </>,
              )}
            </>
          )}
        </div>
        <div className="palette-foot muted small">
          <span>
            <kbd>↑</kbd> <kbd>↓</kbd> to move
          </span>
          <span>
            <kbd>Enter</kbd> to open
          </span>
          <span>
            <kbd>Ctrl</kbd> <kbd>K</kbd> from anywhere
          </span>
        </div>
      </div>
    </div>,
    document.body,
  )
}

function Arrow() {
  return (
    <svg className="palette-arrow" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M9 5l7 7-7 7" />
    </svg>
  )
}
