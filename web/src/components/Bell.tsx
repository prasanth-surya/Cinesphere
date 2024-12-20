import { NavLink } from 'react-router-dom'
import { useUnread } from '../notifications'

// The bell in the top bar, with how many notices are waiting.
export function Bell() {
  const unread = useUnread(true)
  const count = unread.data?.count ?? 0
  return (
    <NavLink to="/notifications" className="bell" aria-label={count ? `${count} new notifications` : 'Notifications'}>
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="M6 16V11a6 6 0 0 1 12 0v5l1.5 2h-15z" />
        <path d="M10 20a2 2 0 0 0 4 0" />
      </svg>
      {count > 0 && <span className="bell-count">{count > 9 ? '9+' : count}</span>}
    </NavLink>
  )
}
