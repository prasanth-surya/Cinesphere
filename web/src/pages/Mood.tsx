import { useQuery } from '@tanstack/react-query'
import { useSearchParams } from 'react-router-dom'
import { api, poster, type Page } from '../api'
import { useArt } from '../art'
import { TitleCard } from '../components/TitleCard'
import { label } from '../profile'
import { usePageTitle } from '../title'
import { FilmIcon, TvIcon } from '../components/Icons'

const moods = ['light', 'thrilling', 'emotional', 'thoughtful', 'scary', 'romantic', 'funny']
const blurb: Record<string, string> = {
  light: 'Easy to watch, nothing heavy.',
  thrilling: 'Edge of the seat.',
  emotional: 'Bring tissues.',
  thoughtful: 'Something to chew on.',
  scary: 'Lights off.',
  romantic: 'Hearts first.',
  funny: 'Laughs, mostly.',
}

export function Mood() {
  usePageTitle('By mood')
  const [sp, setSp] = useSearchParams()
  const mood = moods.includes(sp.get('mood') ?? '') ? sp.get('mood')! : ''
  const kind = sp.get('kind') === 'tv' ? 'tv' : 'movie'
  const page = Number(sp.get('page') ?? 1)
  const art = useArt()
  const results = useQuery({
    queryKey: ['mood', mood, kind, page],
    queryFn: () => api.get<Page>(`/api/mood/${mood}?kind=${kind}&page=${page}`),
    enabled: mood !== '',
    placeholderData: (prev) => prev,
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
          <div className={`grid ${results.isFetching ? 'dim' : ''}`}>
            {results.data?.results.map((t) => <TitleCard key={`${t.kind}-${t.id}`} title={t} />)}
          </div>
          {results.data && results.data.results.length === 0 && <p className="muted">Nothing new for that mood; try another.</p>}
          <div className="pager">
            <button className="btn btn-ghost" disabled={page <= 1} onClick={() => set({ page: String(page - 1) })}>
              Previous
            </button>
            <span className="muted">
              Page {page}
              {results.data?.hidden ? ` · ${results.data.hidden} hidden by safe mode` : ''}
            </span>
            <button className="btn btn-ghost" onClick={() => set({ page: String(page + 1) })}>
              Next
            </button>
          </div>
        </>
      )}
    </div>
  )
}
