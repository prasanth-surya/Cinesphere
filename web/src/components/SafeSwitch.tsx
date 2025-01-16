import { useEffect, useState, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { useIsFetching } from '@tanstack/react-query'
import { useSafeMode } from '../safe'
import { Loading } from './Loading'
import { Modal } from './Modal'

// The switch in the top bar opens a short explanation of safe mode, with
// the switch itself inside it, so nobody flips it without knowing what it does.
export function SafeSwitch() {
  const [on, set] = useSafeMode()
  const [open, setOpen] = useState(false)
  const [applying, setApplying] = useState<'on' | 'off' | null>(null)
  const fetching = useIsFetching()
  // Flipping the switch refetches every list; the first time in safe mode
  // the ratings are looked up too, so a veil says what is going on.
  useEffect(() => {
    if (!applying) return
    const t = setTimeout(() => {
      if (fetching === 0) setApplying(null)
    }, 500)
    return () => clearTimeout(t)
  }, [applying, fetching])
  return (
    <>
      {applying &&
        createPortal(
          <div className="loading-veil" role="status" aria-live="polite">
            <Loading label={`Turning safe mode ${applying}…`} />
          </div>,
          document.body,
        )}
      <button className={`safe-switch ${on ? 'on' : ''}`} role="switch" aria-checked={on} aria-label={on ? 'Safe mode is on' : 'Safe mode is off'} onClick={() => setOpen(true)}>
        <Shield checked={on} />
        <span>Safe</span>
        <span className="safe-knob" aria-hidden="true" />
      </button>
      {open && (
        <Modal title="Safe mode" onClose={() => setOpen(false)}>
          <div className="safe-hero">
            <span className={`safe-shield ${on ? 'on' : ''}`}>
              <Shield checked={on} size={34} />
            </span>
            <div>
              <h3>Keep adult-rated titles out of sight</h3>
              <p className="muted">For when children are around, or you just do not want them.</p>
            </div>
          </div>
          <button
            className={`safe-toggle ${on ? 'on' : ''}`}
            role="switch"
            aria-checked={on}
            onClick={() => {
              setApplying(on ? 'off' : 'on')
              set(!on)
              setOpen(false)
            }}
          >
            <span className="safe-toggle-text">
              <span className="safe-toggle-label">Safe mode</span>
              <span className="muted small">{on ? 'On. Tap to turn off.' : 'Off. Tap to turn on.'}</span>
            </span>
            <span className="safe-knob big" aria-hidden="true" />
          </button>
          <div className="safe-rows">
            <SafeRow icon={<EyeOff />} title="Hides what is rated for adults" text="A in India, R and NC-17 in the US, 18 in the UK, TV-MA series." />
            <SafeRow icon={<Globe />} title="Works everywhere" text="Home, Discover, search, moods, tonight's picks and title pages." />
            <SafeRow icon={<Info />} title="Unrated titles stay" text="Many Indian and Korean films carry no certificate. Pages say how many were hidden." />
          </div>
        </Modal>
      )}
    </>
  )
}

function Shield({ checked, size = 16 }: { checked: boolean; size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" aria-hidden="true">
      <path d="M12 3l7 3v5c0 5-3.5 8.5-7 10-3.5-1.5-7-5-7-10V6z" />
      {checked && <path d="M9 12l2 2 4-4" strokeLinecap="round" />}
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

function EyeOff() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
      <path d="M3 3l18 18M10.6 10.6a2 2 0 0 0 2.8 2.8M9.9 5.1A10 10 0 0 1 12 5c7 0 11 7 11 7a17 17 0 0 1-3.2 3.9M6.6 6.6A17 17 0 0 0 1 12s4 7 11 7a10 10 0 0 0 5.4-1.6" />
    </svg>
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
