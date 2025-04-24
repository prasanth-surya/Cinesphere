import { useEffect, useRef, useState, type ReactNode } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useSignOut } from '../auth'
import type { User } from '../api'
import { useMe } from '../social'
import { useSafeMode } from '../safe'
import { SafeDialog } from './SafeSwitch'

// The person's menu: everything that is theirs, behind one round button.
export function AccountMenu({ user }: { user: User }) {
  const [open, setOpen] = useState(false)
  const root = useRef<HTMLDivElement>(null)
  const signOut = useSignOut()
  const navigate = useNavigate()
  const me = useMe(open)
  const [safe] = useSafeMode()
  const safeName = { off: 'Off', safe: 'On', kids: 'Kids' }[safe]
  const [safeOpen, setSafeOpen] = useState(false)
  useEffect(() => {
    if (!open) return
    const away = (e: MouseEvent) => !root.current?.contains(e.target as Node) && setOpen(false)
    const esc = (e: KeyboardEvent) => e.key === 'Escape' && setOpen(false)
    document.addEventListener('mousedown', away)
    document.addEventListener('keydown', esc)
    return () => {
      document.removeEventListener('mousedown', away)
      document.removeEventListener('keydown', esc)
    }
  }, [open])
  const item = (to: string, label: string, icon: ReactNode) => (
    <Link to={to} className="menu-item" onClick={() => setOpen(false)}>
      <span className="menu-icon" aria-hidden="true">
        {icon}
      </span>
      {label}
    </Link>
  )
  return (
    <div className="account-menu" ref={root}>
      <button className={`avatar-button ${open ? 'open' : ''}`} onClick={() => setOpen(!open)} aria-haspopup="menu" aria-expanded={open} aria-label="Your account">
        {user.name.slice(0, 1).toUpperCase()}
      </button>
      {open && (
        <div className="menu" role="menu">
          <div className="menu-who">
            <span className="person-name">{user.name}</span>
            <span className="muted small">{user.email}</span>
          </div>
          {me.data?.username ? item(`/u/${me.data.username}`, 'My profile', icons.person) : item('/settings#public', 'Set up a public profile', icons.person)}
          {item('/diary', 'Diary', icons.diary)}
          {/* Collections, taste profile, social and notifications are kept off the menu for now; the pages still work by URL. */}
          {item('/settings', 'Settings', icons.settings)}
          <button
            className="menu-item"
            onClick={() => {
              setOpen(false)
              setSafeOpen(true)
            }}
          >
            <span className="menu-icon" aria-hidden="true">
              {icons.shield}
            </span>
            Safe mode
            <span className={`menu-state ${safe !== 'off' ? 'on' : ''}`}>{safeName}</span>
          </button>
          <button
            className="menu-item"
            onClick={async () => {
              setOpen(false)
              await signOut()
              navigate('/')
            }}
          >
            <span className="menu-icon" aria-hidden="true">
              {icons.signOut}
            </span>
            Sign out
          </button>
        </div>
      )}
      {safeOpen && <SafeDialog onClose={() => setSafeOpen(false)} />}
    </div>
  )
}

const svg = (d: string, extra?: ReactNode) => (
  <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
    <path d={d} />
    {extra}
  </svg>
)

const icons = {
  diary: svg('M6 3h11a1 1 0 0 1 1 1v16a1 1 0 0 1-1 1H6a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2zM8 3v18M11 8h4', undefined),
  person: svg('M4 20c0-4 3.6-6 8-6s8 2 8 6', <circle cx="12" cy="8" r="4" />),
  collections: svg('M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z'),
  taste: svg('M12 3l2.2 5.3L20 9l-4.4 3.9L17 19l-5-3-5 3 1.4-6.1L4 9l5.8-.7z'),
  social: svg('M16 20c0-3-2-5-5-5s-5 2-5 5M21 20c0-2.5-1.5-4.3-4-4.8', <><circle cx="11" cy="9" r="3.5" /><circle cx="17.5" cy="9.5" r="2.5" /></>),
  bell: svg('M6 16V11a6 6 0 0 1 12 0v5l1.5 2h-15zM10 20a2 2 0 0 0 4 0'),
  settings: svg('M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z', <circle cx="12" cy="12" r="3" />),
  shield: svg('M12 3l7 3v5c0 5-3.5 8.5-7 10-3.5-1.5-7-5-7-10V6z'),
  signOut: svg('M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4M16 17l5-5-5-5M21 12H9'),
}
