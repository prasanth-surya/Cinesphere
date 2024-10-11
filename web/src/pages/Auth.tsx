import { useState, type FormEvent } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { api, ApiError, type User } from '../api'
import { usePageTitle } from '../title'

function useSubmit(path: string) {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const submit = async (body: Record<string, string>) => {
    setBusy(true)
    setError('')
    try {
      const user = await api.post<User>(path, body)
      qc.setQueryData(['me'], user)
      navigate(path.endsWith('register') ? '/onboarding' : '/')
    } catch (e) {
      setError(e instanceof ApiError ? e.message : 'Could not reach the server')
    } finally {
      setBusy(false)
    }
  }
  return { submit, error, busy }
}

function useProviders() {
  return useQuery({ queryKey: ['providers'], queryFn: () => api.get<{ password: boolean; google: boolean }>('/api/auth/providers'), staleTime: Infinity })
}

// The Google button, only when the server has a client set up.
function GoogleButton({ label }: { label: string }) {
  const providers = useProviders()
  if (!providers.data?.google) return null
  return (
    <>
      <a className="btn btn-ghost google" href="/api/auth/google/start">
        <svg width="18" height="18" viewBox="0 0 48 48" aria-hidden="true">
          <path fill="#EA4335" d="M24 9.5c3.5 0 6.6 1.2 9 3.6l6.7-6.7C35.6 2.6 30.2 0 24 0 14.6 0 6.5 5.4 2.6 13.3l7.8 6C12.3 13.6 17.7 9.5 24 9.5z" />
          <path fill="#4285F4" d="M46.5 24.5c0-1.6-.1-3.1-.4-4.5H24v9h12.7c-.6 3-2.3 5.5-4.8 7.2l7.5 5.8c4.4-4.1 7.1-10.1 7.1-17.5z" />
          <path fill="#FBBC05" d="M10.4 28.7A14.5 14.5 0 0 1 9.5 24c0-1.6.3-3.2.8-4.7l-7.8-6A24 24 0 0 0 0 24c0 3.9.9 7.5 2.6 10.7l7.8-6z" />
          <path fill="#34A853" d="M24 48c6.5 0 11.9-2.1 15.9-5.8l-7.5-5.8c-2.1 1.4-4.9 2.3-8.4 2.3-6.3 0-11.7-4.1-13.6-9.9l-7.8 6C6.5 42.6 14.6 48 24 48z" />
        </svg>
        {label}
      </a>
      <div className="or">
        <span className="muted small">or</span>
      </div>
    </>
  )
}

function fields(form: HTMLFormElement) {
  return Object.fromEntries(new FormData(form).entries()) as Record<string, string>
}

export function SignIn() {
  usePageTitle('Sign in')
  const { submit, error, busy } = useSubmit('/api/auth/login')
  const [sp] = useSearchParams()
  const fromGoogle = sp.get('error')
  const onSubmit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    submit(fields(e.currentTarget))
  }
  return (
    <div className="card form-card">
      <h1>Sign in</h1>
      {fromGoogle && <p className="error">{fromGoogle}</p>}
      <GoogleButton label="Continue with Google" />
      <form onSubmit={onSubmit} className="form">
        <label>
          Email
          <input name="email" type="email" autoComplete="email" required />
        </label>
        <label>
          Password
          <input name="password" type="password" autoComplete="current-password" required />
        </label>
        {error && <p className="error">{error}</p>}
        <button className="btn" disabled={busy}>
          {busy ? 'Signing in…' : 'Sign in'}
        </button>
      </form>
      <p className="muted">
        New here? <Link to="/sign-up">Create an account</Link>
      </p>
    </div>
  )
}

export function SignUp() {
  usePageTitle('Join')
  const { submit, error, busy } = useSubmit('/api/auth/register')
  const onSubmit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    submit(fields(e.currentTarget))
  }
  return (
    <div className="card form-card">
      <h1>Create an account</h1>
      <GoogleButton label="Sign up with Google" />
      <form onSubmit={onSubmit} className="form">
        <label>
          Name
          <input name="name" autoComplete="name" required />
        </label>
        <label>
          Email
          <input name="email" type="email" autoComplete="email" required />
        </label>
        <label>
          Password
          <input name="password" type="password" autoComplete="new-password" minLength={8} required />
        </label>
        {error && <p className="error">{error}</p>}
        <button className="btn" disabled={busy}>
          {busy ? 'Creating…' : 'Join'}
        </button>
      </form>
      <p className="muted">
        Already have an account? <Link to="/sign-in">Sign in</Link>
      </p>
    </div>
  )
}
