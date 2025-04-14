import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { poster, year, type Title } from '../api'
import { useUser } from '../auth'
import { useAsk, type Answer, type Intent } from '../assistant'
import { Logo } from './Logo'
import { Star } from './Star'

interface Turn {
  who: 'you' | 'bot'
  text: string
  picks?: Title[]
  chips?: string[]
}

const openers = ['Thrilling Telugu movies', 'Something funny tonight', 'Like Inception', "What's trending", 'Where can I watch Dune', 'Hidden gems in Korean']

// A small helper that answers "what should I watch" from the app's own
// data. No model behind it: it reads moods, genres, languages and names
// and turns them into catalogue queries, so every answer is real titles.
export function Assistant() {
  const { data: user } = useUser()
  const [open, setOpen] = useState(false)
  const [text, setText] = useState('')
  const [turns, setTurns] = useState<Turn[]>([])
  const [previous, setPrevious] = useState<Intent | undefined>()
  const ask = useAsk()
  const log = useRef<HTMLDivElement>(null)
  const input = useRef<HTMLInputElement>(null)
  // Every opening is a fresh chat: nothing from the last one is shown.
  useEffect(() => {
    if (!open) return
    setTurns([])
    setPrevious(undefined)
    setText('')
    input.current?.focus()
  }, [open])
  useEffect(() => {
    log.current?.scrollTo({ top: log.current.scrollHeight, behavior: 'smooth' })
  }, [turns, ask.isPending])

  const send = (message: string) => {
    const m = message.trim()
    if (!m || ask.isPending) return
    setTurns((t) => [...t, { who: 'you', text: m }])
    setText('')
    ask.mutate({ message: m, previous }, {
      onSuccess: (a: Answer) => {
        setPrevious(a.intent)
        setTurns((t) => [...t, { who: 'bot', text: a.reply, picks: a.picks, chips: a.chips }])
      },
      onError: () => setTurns((t) => [...t, { who: 'bot', text: 'I could not look that up just now. Try again in a moment.' }]),
    })
  }

  return (
    <>
      <button className={`ask-bubble ${open ? 'open' : ''}`} onClick={() => setOpen(!open)} aria-label={open ? 'Close the helper' : 'Ask Cinesphere what to watch'} aria-expanded={open}>
        {open ? (
          <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
            <path d="M6 6l12 12M18 6L6 18" />
          </svg>
        ) : (
          <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" strokeLinecap="round" aria-hidden="true">
            <path d="M4 5h16v10H9l-5 4z" />
            <path d="M8 9h8M8 12h5" />
          </svg>
        )}
      </button>
      {open && (
        <section className="ask-panel" aria-label="Ask Cinesphere">
          <header className="ask-head">
            <Logo size={22} />
            <div>
              <strong>Ask Cinesphere</strong>
              <span className="muted small">Moods, genres, languages, people or titles</span>
            </div>
          </header>
          <div className="ask-log" ref={log}>
            {turns.length === 0 && (
              <div className="ask-turn bot">
                <p>{user ? `Hi ${user.name.split(' ')[0]}. What are you in the mood for?` : 'What are you in the mood for? Sign in and I can use your taste too.'}</p>
                <div className="ask-chips">
                  {openers.map((c) => (
                    <button key={c} className="chip" onClick={() => send(c)}>
                      {c}
                    </button>
                  ))}
                </div>
              </div>
            )}
            {turns.map((t, i) => (
              <div key={i} className={`ask-turn ${t.who}`}>
                <p>{t.text}</p>
                {t.picks && t.picks.length > 0 && (
                  <div className="ask-picks">
                    {t.picks.map((p) => (
                      <Link key={`${p.kind}-${p.id}`} to={`/title/${p.kind}/${p.id}`} className="ask-pick" onClick={() => setOpen(false)}>
                        <span className="ask-poster">{p.poster_path && <img src={poster(p.poster_path, 'w154')} alt="" loading="lazy" />}</span>
                        <span className="ask-pick-text">
                          <span className="title-name">{p.title}</span>
                          <span className="muted small meta">
                            {[year(p.release_date), p.kind === 'tv' ? 'Series' : 'Movie'].filter(Boolean).join(' · ')}
                            {p.vote_average > 0 && (
                              <>
                                <span className="dot"> · </span>
                                <Star size={11} /> {p.vote_average.toFixed(1)}
                              </>
                            )}
                          </span>
                        </span>
                      </Link>
                    ))}
                  </div>
                )}
                {t.chips && t.chips.length > 0 && i === turns.length - 1 && (
                  <div className="ask-chips">
                    {t.chips.map((c) => (
                      <button key={c} className="chip" onClick={() => send(c)}>
                        {c}
                      </button>
                    ))}
                  </div>
                )}
              </div>
            ))}
            {ask.isPending && (
              <div className="ask-turn bot thinking" aria-label="Looking">
                <span />
                <span />
                <span />
              </div>
            )}
          </div>
          <form
            className="ask-input"
            onSubmit={(e) => {
              e.preventDefault()
              send(text)
            }}
          >
            <input ref={input} value={text} onChange={(e) => setText(e.target.value)} placeholder="Something thrilling in Telugu…" aria-label="Ask" maxLength={300} />
            <button className="btn" disabled={!text.trim() || ask.isPending} aria-label="Send">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                <path d="M4 12h14M12 6l6 6-6 6" />
              </svg>
            </button>
          </form>
        </section>
      )}
    </>
  )
}
