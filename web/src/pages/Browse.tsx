import { useSearchParams } from 'react-router-dom'
import { SkeletonGrid } from '../components/Skeleton'
import { TitleCard } from '../components/TitleCard'
import { usePageTitle } from '../title'
import { orderLanguages, useBrowse, useGenres, useLanguages, type BrowseFilters } from '../catalog'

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
  const genres = useGenres()
  const languages = useLanguages()
  const page = useBrowse(f)
  usePageTitle(f.q ? `“${f.q}”` : f.kind === 'tv' ? 'Series & TV' : 'Movies')

  const update = (patch: Partial<BrowseFilters>) => {
    const next = { ...f, ...patch, page: patch.page ?? 1 }
    const out = new URLSearchParams()
    if (next.kind !== 'movie') out.set('kind', next.kind)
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
            <select value={f.sort} onChange={(e) => update({ sort: e.target.value as BrowseFilters['sort'] })} aria-label="Sort">
              <option value="popular">Most popular</option>
              <option value="rating">Best rated</option>
              <option value="newest">Newest</option>
            </select>
            <button className={`chip ${f.hidden ? 'on' : ''}`} onClick={() => update({ hidden: !f.hidden })} aria-pressed={f.hidden}>
              Hidden gems
            </button>
            {(f.genres.length > 0 || f.language || f.year || f.from || f.rating || f.runtime || f.hidden) && (
              <button className="chip" onClick={() => update({ genres: [], language: '', year: '', from: '', to: '', rating: '', runtime: '', hidden: false })}>
                Clear
              </button>
            )}
          </div>
        </div>
      )}

      {page.isError && <p className="error">Could not load titles. Try again in a moment.</p>}
      {page.data && page.data.results.length === 0 && <p className="muted">Nothing matches. Try fewer filters.</p>}
      {page.isPending ? (
        <SkeletonGrid />
      ) : (
        <div className={`grid ${page.isFetching ? 'dim' : ''}`}>
          {page.data?.results.map((t) => <TitleCard key={`${t.kind}-${t.id}`} title={t} />)}
        </div>
      )}
      {page.data && page.data.total_pages > 1 && (
        <div className="pager">
          <button className="btn btn-ghost" disabled={f.page <= 1} onClick={() => update({ page: f.page - 1 })}>
            Previous
          </button>
          <span className="muted">
            Page {f.page} of {Math.min(page.data.total_pages, 500)}
            {page.data.hidden ? ` · ${page.data.hidden} hidden by safe mode` : ''}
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
