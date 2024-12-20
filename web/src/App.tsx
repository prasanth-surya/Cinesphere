import { Link, NavLink, Outlet, useNavigate } from 'react-router-dom'
import { useState, type FormEvent } from 'react'
import { useSignOut, useUser } from './auth'
import { Logo } from './components/Logo'
import { Bell } from './components/Bell'
import { SafeSwitch } from './components/SafeSwitch'

export function App() {
  const { data: user, isPending } = useUser()
  const signOut = useSignOut()
  const navigate = useNavigate()
  const [q, setQ] = useState('')
  const search = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    if (!q.trim()) return
    navigate(`/search?q=${encodeURIComponent(q.trim())}`)
    setQ('')
  }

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
          <NavLink to="/discover">Discover</NavLink>
          {user && <NavLink to="/watchlist">Watchlist</NavLink>}
          {user && <NavLink to="/diary">Diary</NavLink>}
          {user && <NavLink to="/collections">Collections</NavLink>}
          {user && <NavLink to="/taste">Taste</NavLink>}
          {user && <NavLink to="/suggest">Tonight</NavLink>}
          {user && <NavLink to="/social">Social</NavLink>}
        </nav>
        <form className="topbar-search" onSubmit={search} role="search">
          <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Search" aria-label="Search" />
        </form>
        <div className="account">
          <SafeSwitch />
          {isPending ? null : user ? (
            <>
              <Bell />
              <NavLink to="/settings" className="muted">
                {user.name}
              </NavLink>
              <button
                className="btn btn-ghost"
                onClick={async () => {
                  await signOut()
                  navigate('/')
                }}
              >
                Sign out
              </button>
            </>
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
    </div>
  )
}
