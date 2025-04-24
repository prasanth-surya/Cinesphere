import { Link, NavLink } from 'react-router-dom'

export interface NavItem {
  label: string
  to: string
}

// A top-bar link with a short menu under it: hover or focus opens it,
// the link itself still goes somewhere.
export function NavMenu({ label, to, active, items }: { label: string; to: string; active: boolean; items: NavItem[] }) {
  return (
    <div className="nav-menu">
      <NavLink to={to} className={() => (active ? 'active' : '')} aria-haspopup="menu">
        {label}
        <svg className="nav-caret" width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
          <path d="M6 9l6 6 6-6" />
        </svg>
      </NavLink>
      <div className="nav-drop" role="menu">
        {items.map((it) => (
          <Link key={it.to} to={it.to} role="menuitem" onClick={(e) => e.currentTarget.blur()}>
            {it.label}
          </Link>
        ))}
      </div>
    </div>
  )
}
