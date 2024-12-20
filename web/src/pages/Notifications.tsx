import { useEffect } from 'react'
import { Link, Navigate } from 'react-router-dom'
import { useUser } from '../auth'
import { Loading } from '../components/Loading'
import { useNotificationActions, useNotifications, type Notification } from '../notifications'
import { usePageTitle } from '../title'

const when = (iso: string) => {
  const d = new Date(iso)
  const mins = Math.floor((Date.now() - d.getTime()) / 60000)
  if (mins < 1) return 'just now'
  if (mins < 60) return `${mins} min ago`
  const hours = Math.floor(mins / 60)
  if (hours < 24) return `${hours} h ago`
  const days = Math.floor(hours / 24)
  if (days === 1) return 'yesterday'
  if (days < 7) return `${days} days ago`
  return d.toLocaleDateString(undefined, { day: 'numeric', month: 'short' })
}

// Everything that happened for you, newest first. Opening it marks it read.
export function Notifications() {
  usePageTitle('Notifications')
  const { data: user, isPending } = useUser()
  const list = useNotifications(!!user)
  const { markRead } = useNotificationActions()
  const unread = list.data?.some((n) => !n.read_at)
  useEffect(() => {
    if (unread) {
      const t = setTimeout(() => markRead.mutate(), 1500)
      return () => clearTimeout(t)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [unread])

  if (isPending) return null
  if (!user) return <Navigate to="/sign-in" replace />
  if (list.isPending) return <Loading />
  if (list.isError) return <p className="error">Could not load notifications.</p>

  return (
    <div className="notifications">
      <div className="browse-head">
        <h1 style={{ margin: 0 }}>Notifications</h1>
        <Link to="/settings#notifications" className="btn btn-ghost small">
          Settings
        </Link>
      </div>
      {list.data.length === 0 ? (
        <div className="empty">
          <h2>Nothing yet</h2>
          <p className="muted">New followers, likes on your reviews and watchlist releases land here.</p>
        </div>
      ) : (
        <div className="notice-list">
          {list.data.map((n) => (
            <Notice key={n.id} n={n} />
          ))}
        </div>
      )}
    </div>
  )
}

function Notice({ n }: { n: Notification }) {
  return (
    <Link to={n.link} className={`notice ${n.read_at ? '' : 'unread'}`}>
      <span className="notice-icon" aria-hidden="true">
        {n.kind === 'follower' ? <PersonIcon /> : n.kind === 'like' ? <HeartIcon /> : <ClapperIcon />}
      </span>
      <span className="notice-text">{n.text}</span>
      <span className="muted small">{when(n.created_at)}</span>
    </Link>
  )
}

function PersonIcon() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round">
      <circle cx="12" cy="8" r="4" />
      <path d="M4 20c0-4 3.6-6 8-6s8 2 8 6" />
    </svg>
  )
}

function HeartIcon() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round">
      <path d="M12 20.5s-7.5-4.6-9.3-9.3C1.4 7.6 3.6 4.5 6.8 4.5c1.9 0 3.4 1 4.2 2.4.8-1.4 2.3-2.4 4.2-2.4 3.2 0 5.4 3.1 4.1 6.7-1.8 4.7-9.3 9.3-9.3 9.3z" />
    </svg>
  )
}

function ClapperIcon() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round">
      <rect x="3" y="8" width="18" height="12" rx="2" />
      <path d="M3 8l2-4h14l2 4M8 4l-2 4M13 4l-2 4M18 4l-2 4" />
    </svg>
  )
}
