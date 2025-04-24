import { useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { SkeletonGrid } from '../components/Skeleton'
import { TitleCard } from '../components/TitleCard'
import { usePageTitle } from '../title'
import { FilmIcon, TvIcon } from '../components/Icons'
import { listNames, orderLanguages, useBrowse, useGenres, useLanguages, useList, type BrowseFilters } from '../catalog'

function readFilters(sp: URLSearchParams): BrowseFilters {
  const kind = sp.get('kind') === 'tv' ? 'tv' : 'movie'
  const sort = sp.get('sort')
  return {
    kind,
    genres: (sp.get('genres') ?? '').split(',').map(Number).filter((n) => n > 0),
    language: sp.get('language') ?? '',
    year: sp.get('year') ?? '',
    from: sp.get('from') ?? '',
    to: sp.get('to') ?? '',
    rating: sp.get('rating') ?? '',
    runtime: sp.get('runtime') ?? '',
    hidden: sp.get('hidden') === '1',
    sort: sort === 'rating' || sort === 'newest' ? sort : 'popular',
    page: Math.max(1, Number(sp.get('page') ?? 1)),
    q: sp.get('q') ?? '',
  }
}

const years = Array.from({ length: 40 }, (_, i) => String(new Date().getFullYear() - i))
const decades = Array.from({ length: 7 }, (_, i) => {
  const start = 2020 - i * 10
  return { key: `${start}-${start + 9}`, label: `${start}s` }
})

export function Browse() {
  const [sp, setSp] = useSearchParams()
  const f = readFilters(sp)
  // One of TMDB's ready lists (now playing, upcoming…) from the bar's
  // menus; it stands in for the filters until one is changed.
  const list = listNames[sp.get('list') ?? ''] ? sp.get('list')! : ''
  const genres = useGenres()
  const languages = useLanguages()
  const browsed = useBrowse({ ...f, q: list ? '' : f.q })
  const listed = useList(f.kind, list, f.page)
  const page = list ? listed : browsed
  usePageTitle(f.q ? `“${f.q}”` : list ? listNames[list] : f.kind === 'tv' ? 'Series & TV' : 'Movies')

  const update = (patch: Partial<BrowseFilters>) => {
    const next = { ...f, ...patch, page: patch.page ?? 1 }
    const out = new URLSearchParams()
    if (next.kind !== 'movie') out.set('kind', next.kind)
    if (list && Object.keys(patch).every((k) => k === 'page')) out.set('list', list)
    if (next.q) out.set('q', next.q)
    if (next.genres.length) out.set('genres', next.genres.join(','))
    if (next.language) out.set('language', next.language)
    if (next.year) out.set('year', next.year)
    if (next.from) out.set('from', next.from)
    if (next.to) out.set('to', next.to)
    if (next.rating) out.set('rating', next.rating)
    if (next.runtime) out.set('runtime', next.runtime)
    if (next.hidden) out.set('hidden', '1')
    if (next.sort !== 'popular') out.set('sort', next.sort)
    if (next.page > 1) out.set('page', String(next.page))
    setSp(out)
  }

  const pickYears = (v: string) => {
    if (!v) return update({ year: '', from: '', to: '' })
    if (v.includes('-')) {
      const [from, to] = v.split('-')
      return update({ year: '', from, to })
    }
    update({ year: v, from: '', to: '' })
  }

  const toggleGenre = (id: number) =>
    update({ genres: f.genres.includes(id) ? f.genres.filter((g) => g !== id) : [...f.genres, id], q: '' })
  const [filtersOpen, setFiltersOpen] = useState(false)
  const active = f.genres.length + [f.language, f.year || f.from, f.rating, f.runtime, f.hidden].filter(Boolean).length

  return (
    <div className="browse">
      <div className="browse-head">
        <div className="segmented">
          <button className={f.kind === 'movie' ? 'on' : ''} onClick={() => update({ kind: 'movie', genres: [] })}>
            <FilmIcon />
            Movies
          </button>
          <button className={f.kind === 'tv' ? 'on' : ''} onClick={() => update({ kind: 'tv', genres: [] })}>
            <TvIcon />
            Series & TV
          </button>
        </div>
        <form
          className="search"
          onSubmit={(e) => {
            e.preventDefault()
            update({ q: new FormData(e.currentTarget).get('q') as string })
          }}
        >
          <div className="search-field">
            <svg className="search-icon" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
              <circle cx="11" cy="11" r="7" />
              <path d="M20 20l-3.5-3.5" />
            </svg>
            <input name="q" placeholder={`Search ${f.kind === 'tv' ? 'series' : 'movies'}…`} defaultValue={f.q} key={f.q} aria-label="Search" />
            {f.q && (
              <button type="button" className="search-clear" aria-label="Clear search" onClick={() => update({ q: '' })}>
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
                  <path d="M6 6l12 12M18 6L6 18" />
                </svg>
              </button>
            )}
          </div>
          <button className="btn">Search</button>
        </form>
      </div>

      <div className="browse-body">
        {!f.q && !list && (
          <aside className={`filter-rail ${filtersOpen ? 'open' : ''}`} aria-label="Filters">
            <button className="btn btn-ghost small filters-toggle" onClick={() => setFiltersOpen(!filtersOpen)} aria-expanded={filtersOpen}>
              Filters{active > 0 ? ` (${active})` : ''}
            </button>
            <div className="filter-panel">
              <div className="filter-group">
                <select value={f.sort} onChange={(e) => update({ sort: e.target.value as BrowseFilters['sort'] })} aria-label="Sort">
                  <option value="popular">Most popular</option>
                  <option value="rating">Best rated</option>
                  <option value="newest">Newest</option>
                </select>
                <select value={f.language} onChange={(e) => update({ language: e.target.value })} aria-label="Language">
                  <option value="">Any language</option>
                  {orderLanguages(languages.data ?? []).map((l) => (
                    <option key={l.iso_639_1} value={l.iso_639_1}>
                      {l.english_name}
                    </option>
                  ))}
                </select>
                <select value={f.year || (f.from ? `${f.from}-${f.to}` : '')} onChange={(e) => pickYears(e.target.value)} aria-label="Years">
                  <option value="">Any year</option>
                  {decades.map((d) => (
                    <option key={d.key} value={d.key}>
                      {d.label}
                    </option>
                  ))}
                  <optgroup label="One year">
                    {years.map((y) => (
                      <option key={y}>{y}</option>
                    ))}
                  </optgroup>
                </select>
                <select value={f.rating} onChange={(e) => update({ rating: e.target.value })} aria-label="Minimum rating">
                  <option value="">Any rating</option>
                  <option value="6">6 and up</option>
                  <option value="7">7 and up</option>
                  <option value="8">8 and up</option>
                </select>
                {f.kind === 'movie' && (
                  <select value={f.runtime} onChange={(e) => update({ runtime: e.target.value })} aria-label="Runtime">
                    <option value="">Any length</option>
                    <option value="short">Under 100 min</option>
                    <option value="medium">100 to 150 min</option>
                    <option value="long">Over 150 min</option>
                  </select>
                )}
                <label className="check rail-check">
                  <input type="checkbox" checked={f.hidden} onChange={(e) => update({ hidden: e.target.checked })} /> Hidden gems only
                </label>
              </div>
              <div className="filter-group">
                <h3 className="rail-title">Genres</h3>
                <ul className="genre-list">
                  {(genres.data?.[f.kind] ?? []).map((g) => {
                    const on = f.genres.includes(g.id)
                    return (
                      <li key={g.id}>
                        <button className={`genre-link ${on ? 'on' : ''}`} onClick={() => toggleGenre(g.id)} aria-pressed={on}>
                          <span>{g.name}</span>
                          {on && (
                            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                              <path d="M5 12l5 5L20 7" />
                            </svg>
                          )}
                        </button>
                      </li>
                    )
                  })}
                </ul>
              </div>
              {active > 0 && (
                <button className="btn btn-ghost small" onClick={() => update({ genres: [], language: '', year: '', from: '', to: '', rating: '', runtime: '', hidden: false })}>
                  Clear all filters
                </button>
              )}
            </div>
          </aside>
        )}
        <div className="browse-results">
      {list && (
        <div className="list-head">
          <h1>{listNames[list]}</h1>
          <span className="muted">{f.kind === 'tv' ? 'Series' : 'Movies'}{list === 'now_playing' || list === 'upcoming' ? ' · India' : ''}</span>
        </div>
      )}
      {page.isError && <p className="error">Could not load titles. Try again in a moment.</p>}
      {page.data && page.data.results.length === 0 && (
        <div className="empty">
          <h2>{f.page > 1 ? "That's all" : 'Nothing matches'}</h2>
          <p className="muted">{f.page > 1 ? 'There is nothing past this page.' : f.q ? `No ${f.kind === 'tv' ? 'series' : 'movies'} called “${f.q}”.` : 'Try fewer filters.'}</p>
          <div className="shelf-row" style={{ justifyContent: 'center' }}>
            {f.page > 1 && (
              <button className="btn btn-ghost" onClick={() => update({ page: 1 })}>
                Back to the start
              </button>
            )}
            {(active > 0 || f.q) && (
              <button className="btn" onClick={() => update({ q: '', genres: [], language: '', year: '', from: '', to: '', rating: '', runtime: '', hidden: false })}>
                Clear everything
              </button>
            )}
          </div>
        </div>
      )}
      {page.isPending ? (
        <SkeletonGrid />
      ) : (
        <div className={`grid ${page.isFetching ? 'dim' : ''}`}>
          {page.data?.results.map((t) => <TitleCard key={`${t.kind}-${t.id}`} title={t} />)}
        </div>
      )}
      {page.data && page.data.total_pages > 1 && page.data.results.length > 0 && (
        <div className="pager">
          <button className="btn btn-ghost" disabled={f.page <= 1} onClick={() => update({ page: f.page - 1 })}>
            Previous
          </button>
          <span className="muted">
            Page {f.page} of {Math.min(page.data.total_pages, 500)}
          </span>
          <button
            className="btn btn-ghost"
            disabled={f.page >= Math.min(page.data.total_pages, 500)}
            onClick={() => update({ page: f.page + 1 })}
          >
            Next
          </button>
        </div>
      )}
        </div>
      </div>
    </div>
  )
}

