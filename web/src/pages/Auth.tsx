import { useState, type FormEvent } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate } from 'react-router-dom'
import { api, ApiError, type User } from '../api'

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

function fields(form: HTMLFormElement) {
  return Object.fromEntries(new FormData(form).entries()) as Record<string, string>
}

export function SignIn() {
  const { submit, error, busy } = useSubmit('/api/auth/login')
  const onSubmit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    submit(fields(e.currentTarget))
  }
  return (
    <div className="card form-card">
      <h1>Sign in</h1>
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
  const { submit, error, busy } = useSubmit('/api/auth/register')
  const onSubmit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    submit(fields(e.currentTarget))
  }
  return (
    <div className="card form-card">
      <h1>Create an account</h1>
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
