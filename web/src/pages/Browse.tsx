import { useSearchParams } from 'react-router-dom'
import { TitleCard } from '../components/TitleCard'
import { orderLanguages, useBrowse, useGenres, useLanguages, type BrowseFilters } from '../catalog'

function readFilters(sp: URLSearchParams): BrowseFilters {
  const kind = sp.get('kind') === 'tv' ? 'tv' : 'movie'
  const sort = sp.get('sort')
  return {
    kind,
    genres: (sp.get('genres') ?? '').split(',').map(Number).filter((n) => n > 0),
    language: sp.get('language') ?? '',
    year: sp.get('year') ?? '',
    sort: sort === 'rating' || sort === 'newest' ? sort : 'popular',
    page: Math.max(1, Number(sp.get('page') ?? 1)),
    q: sp.get('q') ?? '',
  }
}

const years = Array.from({ length: 40 }, (_, i) => String(new Date().getFullYear() - i))

export function Browse() {
  const [sp, setSp] = useSearchParams()
  const f = readFilters(sp)
  const genres = useGenres()
  const languages = useLanguages()
  const page = useBrowse(f)

  const update = (patch: Partial<BrowseFilters>) => {
    const next = { ...f, ...patch, page: patch.page ?? 1 }
    const out = new URLSearchParams()
    if (next.kind !== 'movie') out.set('kind', next.kind)
    if (next.q) out.set('q', next.q)
    if (next.genres.length) out.set('genres', next.genres.join(','))
    if (next.language) out.set('language', next.language)
    if (next.year) out.set('year', next.year)
    if (next.sort !== 'popular') out.set('sort', next.sort)
    if (next.page > 1) out.set('page', String(next.page))
    setSp(out)
  }

  const toggleGenre = (id: number) =>
    update({ genres: f.genres.includes(id) ? f.genres.filter((g) => g !== id) : [...f.genres, id], q: '' })

  return (
    <div className="browse">
      <div className="browse-head">
        <div className="segmented">
          <button className={f.kind === 'movie' ? 'on' : ''} onClick={() => update({ kind: 'movie', genres: [] })}>
            Movies
          </button>
          <button className={f.kind === 'tv' ? 'on' : ''} onClick={() => update({ kind: 'tv', genres: [] })}>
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
          <input name="q" placeholder={`Search ${f.kind === 'tv' ? 'series' : 'movies'}…`} defaultValue={f.q} key={f.q} />
          {f.q && (
            <button type="button" className="btn btn-ghost" onClick={() => update({ q: '' })}>
              Clear
            </button>
          )}
        </form>
      </div>

      {!f.q && (
        <div className="filters">
          <div className="chips">
            {(genres.data?.[f.kind] ?? []).map((g) => (
              <button key={g.id} className={`chip ${f.genres.includes(g.id) ? 'on' : ''}`} onClick={() => toggleGenre(g.id)}>
                {g.name}
              </button>
            ))}
          </div>
          <div className="selects">
            <select value={f.language} onChange={(e) => update({ language: e.target.value })}>
              <option value="">Any language</option>
              {orderLanguages(languages.data ?? []).map((l) => (
                <option key={l.iso_639_1} value={l.iso_639_1}>
                  {l.english_name}
                </option>
              ))}
            </select>
            <select value={f.year} onChange={(e) => update({ year: e.target.value })}>
              <option value="">Any year</option>
              {years.map((y) => (
                <option key={y}>{y}</option>
              ))}
            </select>
            <select value={f.sort} onChange={(e) => update({ sort: e.target.value as BrowseFilters['sort'] })}>
              <option value="popular">Most popular</option>
              <option value="rating">Best rated</option>
              <option value="newest">Newest</option>
            </select>
          </div>
        </div>
      )}

      {page.isError && <p className="error">Could not load titles. Try again in a moment.</p>}
      {page.data && page.data.results.length === 0 && <p className="muted">Nothing matches. Try fewer filters.</p>}
      <div className={`grid ${page.isFetching ? 'dim' : ''}`}>
        {page.data?.results.map((t) => <TitleCard key={`${t.kind}-${t.id}`} title={t} />)}
      </div>
      {page.data && page.data.total_pages > 1 && (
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
  )
}
