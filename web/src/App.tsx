import { Link, NavLink, Outlet, useLocation } from 'react-router-dom'
import { NavMenu } from './components/NavMenu'
import { useEffect, useState } from 'react'
import { useUser } from './auth'
import { Logo } from './components/Logo'
import { SafeSwitch } from './components/SafeSwitch'
import { AccountMenu } from './components/AccountMenu'
import { OnboardingDialog } from './components/OnboardingDialog'
import { SearchPalette } from './components/SearchPalette'
import { Assistant } from './components/Assistant'

export function App() {
  const { data: user, isPending } = useUser()
  const [searching, setSearching] = useState(false)
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const typing = (e.target as HTMLElement)?.closest('input, textarea, [contenteditable]')
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        setSearching(true)
      } else if (e.key === '/' && !typing) {
        e.preventDefault()
        setSearching(true)
      }
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [])

  // Movies and TV shows are one page told apart by its query, so the
  // router's own active state cannot tell them apart.
  const { pathname, search } = useLocation()
  const browsing = pathname === '/discover'
  const tv = browsing && new URLSearchParams(search).get('kind') === 'tv'
  return (
    <div className="shell">
      <header className="topbar">
        <Link to="/" className="brand">
          <Logo size={26} />
          Cinesphere
        </Link>
        <nav className="nav">
          <NavLink to="/" end>
            Home
          </NavLink>
          <NavMenu
            label="Movies"
            to="/discover"
            active={browsing && !tv}
            items={[
              { label: 'Popular', to: '/discover?list=popular' },
              { label: 'Now playing', to: '/discover?list=now_playing' },
              { label: 'Upcoming', to: '/discover?list=upcoming' },
              { label: 'Top rated', to: '/discover?list=top_rated' },
            ]}
          />
          <NavMenu
            label="TV shows"
            to="/discover?kind=tv"
            active={tv}
            items={[
              { label: 'Popular', to: '/discover?kind=tv&list=popular' },
              { label: 'Airing today', to: '/discover?kind=tv&list=airing_today' },
              { label: 'On TV', to: '/discover?kind=tv&list=on_the_air' },
              { label: 'Top rated', to: '/discover?kind=tv&list=top_rated' },
            ]}
          />
          {user && <NavLink to="/watchlist">Watchlist</NavLink>}
          {user && <NavLink to="/suggest">Tonight</NavLink>}
        </nav>
        <button className="topbar-search" onClick={() => setSearching(true)} aria-label="Search" aria-haspopup="dialog">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
            <circle cx="11" cy="11" r="7" />
            <path d="M20 20l-3.5-3.5" />
          </svg>
          <span>Search</span>
          <kbd>Ctrl K</kbd>
        </button>
        <div className="account">
          <SafeSwitch />
          {isPending ? null : user ? (
            <AccountMenu user={user} />
          ) : (
            <>
              <Link className="btn btn-ghost" to="/sign-in">
                Sign in
              </Link>
              <Link className="btn" to="/sign-up">
                Join
              </Link>
            </>
          )}
        </div>
      </header>
      <main className="content">
        <Outlet />
      </main>
      <OnboardingDialog />
      <Assistant />
      {searching && <SearchPalette onClose={() => setSearching(false)} />}
    </div>
  )
}
