import { useQuery } from '@tanstack/react-query'
import { Link, useSearchParams } from 'react-router-dom'
import { api, poster, type Page } from '../api'
import { useArt } from '../art'
import { grownUpMoods, useSafeMode } from '../safe'
import { TitleCard } from '../components/TitleCard'
import { SkeletonGrid } from '../components/Skeleton'
import { Loading } from '../components/Loading'
import { label } from '../profile'
import { usePageTitle } from '../title'
import { FilmIcon, TvIcon } from '../components/Icons'

const allMoods = ['light', 'funny', 'thrilling', 'action', 'scary', 'dark', 'mysterious', 'emotional', 'romantic', 'thoughtful', 'inspiring', 'adventurous', 'weird', 'nostalgic']
const blurb: Record<string, string> = {
  light: 'Easy to watch, nothing heavy.',
  funny: 'Laughs, mostly.',
  thrilling: 'Edge of the seat.',
  action: 'Things blow up.',
  scary: 'Lights off.',
  dark: 'No happy endings promised.',
  mysterious: 'Who did it?',
  emotional: 'Bring tissues.',
  romantic: 'Hearts first.',
  thoughtful: 'Something to chew on.',
  inspiring: 'Real grit, real people.',
  adventurous: 'Go somewhere far.',
  weird: 'Not like the others.',
  nostalgic: 'The ones from before 2000.',
}

export function Mood() {
  usePageTitle('By mood')
  const [sp, setSp] = useSearchParams()
  const [level] = useSafeMode()
  // Kids mode has no scary, dark or weird.
  const moods = level === 'kids' ? allMoods.filter((m) => !grownUpMoods.has(m)) : allMoods
  const mood = moods.includes(sp.get('mood') ?? '') ? sp.get('mood')! : ''
  const kind = sp.get('kind') === 'tv' ? 'tv' : 'movie'
  const page = Number(sp.get('page') ?? 1)
  const art = useArt()
  // With no mood picked, the space below the tiles shows what is popular
  // this week rather than sitting empty.
  const popular = useQuery({
    queryKey: ['list', kind, 'popular', 1],
    queryFn: () => api.get<Page>(`/api/lists/${kind}/popular`),
    enabled: mood === '',
  })
  const results = useQuery({
    queryKey: ['mood', mood, kind, page],
    queryFn: () => api.get<Page>(`/api/mood/${mood}?kind=${kind}&page=${page}`),
    enabled: mood !== '',
    // Turning a page keeps the old one in view while the next loads; a
    // new mood or kind starts afresh, with a loader in the list's place.
    placeholderData: (prev, prevQuery) => (prevQuery?.queryKey[1] === mood && prevQuery?.queryKey[2] === kind ? prev : undefined),
  })
  const set = (patch: Record<string, string>) => {
    const next: Record<string, string> = { mood, kind, ...patch }
    if (!('page' in patch)) next.page = '1'
    setSp(Object.fromEntries(Object.entries(next).filter(([, v]) => v && v !== '1' || false)))
  }

  return (
    <div className="mood-page">
      <h1>What are you in the mood for?</h1>
      <div className="mood-grid">
        {moods.map((m) => (
          <button key={m} className={`mood ${mood === m ? 'on' : ''} ${art.data?.moods[m] ? 'has-image' : ''}`} style={art.data?.moods[m] ? { backgroundImage: `url(${poster(art.data.moods[m], 'w500')})` } : undefined} onClick={() => set({ mood: m })}>
            <span className="mood-name">{label('moods', m)}</span>
            <span className="mood-blurb">{blurb[m]}</span>
          </button>
        ))}
      </div>
      {!mood && (
        <section className="mood-idle" aria-label="No mood picked yet">
          <div className="mood-idle-card">
            <div className="mood-idle-text">
              <h2>Not sure what you feel like?</h2>
              <p className="muted">Pick a mood above and the best-rated titles for it line up here. Or let us pick.</p>
              <div className="shelf-row">
                <button className="btn" onClick={() => set({ mood: moods[Math.floor(Math.random() * moods.length)] })}>
                  Surprise me
                </button>
                <Link className="btn btn-ghost" to="/suggest">
                  Let Tonight pick
                </Link>
              </div>
            </div>
            <div className="poster-fan" aria-hidden="true">
              {(popular.data?.results ?? [])
                .filter((t) => t.poster_path)
                .slice(0, 3)
                .map((t) => (
                  <img key={t.id} src={poster(t.poster_path, 'w185')} alt="" />
                ))}
            </div>
          </div>
          <h2 className="mood-idle-title">Meanwhile, what everyone's watching</h2>
          {popular.isPending && <SkeletonGrid />}
          {popular.data && (
            <div className="grid">
              {popular.data.results.slice(0, 14).map((t) => (
                <TitleCard key={`${t.kind}-${t.id}`} title={t} />
              ))}
            </div>
          )}
        </section>
      )}
      {mood && (
        <>
          <div className="browse-head">
            <h2 style={{ margin: 0 }}>{label('moods', mood)}</h2>
            <div className="segmented">
              <button className={kind === 'movie' ? 'on' : ''} onClick={() => set({ kind: 'movie' })}>
                <FilmIcon />
                Movies
              </button>
              <button className={kind === 'tv' ? 'on' : ''} onClick={() => set({ kind: 'tv' })}>
                <TvIcon />
                Series & TV
              </button>
            </div>
          </div>
          {results.isError && <p className="error">Could not load titles.</p>}
          {results.isPending && <Loading compact label={`Finding something ${label('moods', mood).toLowerCase()}`} />}
          {results.data && results.data.results.length > 0 && (
            <div className={`grid ${results.isFetching ? 'dim' : ''}`}>
              {results.data.results.map((t) => <TitleCard key={`${t.kind}-${t.id}`} title={t} />)}
            </div>
          )}
          {results.data && results.data.results.length === 0 && (
            <div className="empty">
              <h2>{page > 1 ? "That's all for this mood" : 'Nothing here yet'}</h2>
              <p className="muted">
                {page > 1
                  ? `You've seen everything ${label('moods', mood).toLowerCase()} we could find${kind === 'tv' ? ' in series' : ''}.`
                  : 'Nothing fits this mood in your languages right now. Try another mood, or switch to series.'}
              </p>
              <div className="shelf-row" style={{ justifyContent: 'center' }}>
                {page > 1 && (
                  <button className="btn btn-ghost" onClick={() => set({ page: '1' })}>
                    Back to the start
                  </button>
                )}
                <button className="btn btn-ghost" onClick={() => set({ kind: kind === 'tv' ? 'movie' : 'tv' })}>
                  {kind === 'tv' ? 'Try movies' : 'Try series'}
                </button>
                <button className="btn" onClick={() => set({ mood: '' })}>
                  Pick another mood
                </button>
              </div>
            </div>
          )}
          {results.data && results.data.total_pages > 1 && results.data.results.length > 0 && (
            <div className="pager">
              <button className="btn btn-ghost" disabled={page <= 1} onClick={() => set({ page: String(page - 1) })}>
                Previous
              </button>
              <span className="muted">
                Page {page} of {Math.min(results.data.total_pages, 500)}
              </span>
              <button className="btn btn-ghost" disabled={page >= Math.min(results.data.total_pages, 500)} onClick={() => set({ page: String(page + 1) })}>
                Next
              </button>
            </div>
          )}
        </>
      )}
    </div>
  )
}
