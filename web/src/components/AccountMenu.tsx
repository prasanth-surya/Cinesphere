import { useEffect, useRef, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useSignOut } from '../auth'
import type { User } from '../api'
import { useMe } from '../social'

// The person's menu: everything that is theirs, behind one round button.
export function AccountMenu({ user }: { user: User }) {
  const [open, setOpen] = useState(false)
  const root = useRef<HTMLDivElement>(null)
  const signOut = useSignOut()
  const navigate = useNavigate()
  const me = useMe(open)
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
  const item = (to: string, label: string) => (
    <Link to={to} className="menu-item" onClick={() => setOpen(false)}>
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
          {me.data?.username ? item(`/u/${me.data.username}`, 'My profile') : item('/settings#public', 'Set up a public profile')}
          {item('/collections', 'Collections')}
          {item('/taste', 'Taste profile')}
          {item('/social', 'Social')}
          {item('/notifications', 'Notifications')}
          {item('/settings', 'Settings')}
          <button
            className="menu-item"
            onClick={async () => {
              setOpen(false)
              await signOut()
              navigate('/')
            }}
          >
            Sign out
          </button>
        </div>
      )}
    </div>
  )
}
