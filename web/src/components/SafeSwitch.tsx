import { useEffect, useState, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { useIsFetching } from '@tanstack/react-query'
import { useSafeMode, type SafeLevel } from '../safe'
import { Loading } from './Loading'
import { Modal } from './Modal'

const names: Record<SafeLevel, string> = { off: 'off', safe: 'on', kids: 'on for kids' }

// The shield in the top bar: gold when safe mode is on, a star for kids.
// Pressing it opens the explanation with the choice inside.
export function SafeSwitch() {
  const [level] = useSafeMode()
  const [open, setOpen] = useState(false)
  return (
    <>
      <button className={`safe-icon ${level !== 'off' ? 'on' : ''}`} aria-label={`Safe mode is ${names[level]}`} aria-pressed={level !== 'off'} onClick={() => setOpen(true)}>
        <Shield level={level} size={20} />
      </button>
      {open && <SafeDialog onClose={() => setOpen(false)} />}
    </>
  )
}

// The dialog on its own, so the account menu can open it too.
export function SafeDialog({ onClose }: { onClose: () => void }) {
  const [level, set] = useSafeMode()
  const [applying, setApplying] = useState<SafeLevel | null>(null)
  const fetching = useIsFetching()
  // Changing the level refetches every list; the first time the ratings
  // are looked up too, so a veil says what is going on.
  useEffect(() => {
    if (!applying) return
    const t = setTimeout(() => {
      if (fetching === 0) {
        setApplying(null)
        onClose()
      }
    }, 500)
    return () => clearTimeout(t)
  }, [applying, fetching, onClose])
  if (applying) {
    return createPortal(
      <div className="loading-veil" role="status" aria-live="polite">
        <Loading label={applying === 'off' ? 'Showing everything again…' : applying === 'kids' ? 'Switching to kids only…' : 'Turning safe mode on…'} />
      </div>,
      document.body,
    )
  }
  const choose = (next: SafeLevel) => {
    if (next === level) return
    setApplying(next)
    set(next)
  }
  const option = (value: SafeLevel, title: string, text: string) => (
    <button key={value} className={`safe-option ${level === value ? 'on' : ''}`} role="radio" aria-checked={level === value} onClick={() => choose(value)}>
      <span className="safe-option-mark" aria-hidden="true">
        <Shield level={value} size={18} />
      </span>
      <span className="safe-toggle-text">
        <span className="safe-toggle-label">{title}</span>
        <span className="muted small">{text}</span>
      </span>
      <span className="pick-check" aria-hidden="true">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round">
          <path d="M5 12l5 5L20 7" />
        </svg>
      </span>
    </button>
  )
  return (
    <Modal title="Safe mode" onClose={onClose}>
      <div className="safe-hero">
        <span className={`safe-shield ${level !== 'off' ? 'on' : ''}`}>
          <Shield level={level} size={34} />
        </span>
        <div>
          <h3>Choose what the catalogue shows</h3>
          <p className="muted">Applies everywhere, signed in or not, until you change it.</p>
        </div>
      </div>
      <div className="safe-options" role="radiogroup" aria-label="Safe mode level">
        {option('off', 'Everything', 'All titles TMDB has, as rated.')}
        {option('safe', 'Safe', 'Hides adult-rated titles: A, R, NC-17, 18, TV-MA. Unrated titles stay.')}
        {option('kids', 'Kids only', 'Only titles certified for children: U, G, PG, TV-Y, TV-G, TV-PG. Unrated titles are hidden too, so it is a lot thinner.')}
      </div>
      <div className="safe-rows">
        <SafeRow icon={<Globe />} title="Works everywhere" text="Home, Discover, search, moods, tonight's picks and title pages." />
        <SafeRow icon={<Info />} title="Pages can come up short" text="The rating is applied after TMDB sends its twenty. The page counter says how many were hidden." />
      </div>
    </Modal>
  )
}

export function Shield({ level, size = 16 }: { level: SafeLevel; size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" aria-hidden="true">
      <path d="M12 3l7 3v5c0 5-3.5 8.5-7 10-3.5-1.5-7-5-7-10V6z" />
      {level === 'safe' && <path d="M9 12l2 2 4-4" strokeLinecap="round" />}
      {level === 'kids' && <path d="M12 8l1.2 2.5 2.8.4-2 2 .5 2.7-2.5-1.3-2.5 1.3.5-2.7-2-2 2.8-.4z" fill="currentColor" stroke="none" />}
    </svg>
  )
}

function SafeRow({ icon, title, text }: { icon: ReactNode; title: string; text: string }) {
  return (
    <div className="safe-row">
      <span className="safe-row-icon" aria-hidden="true">
        {icon}
      </span>
      <span>
        <span className="safe-row-title">{title}</span>
        <span className="muted small">{text}</span>
      </span>
    </div>
  )
}

function Globe() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round">
      <circle cx="12" cy="12" r="9" />
      <path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18" />
    </svg>
  )
}

function Info() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round">
      <circle cx="12" cy="12" r="9" />
      <path d="M12 11v5M12 8h.01" />
    </svg>
  )
}
