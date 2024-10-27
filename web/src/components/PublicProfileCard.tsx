import { useEffect, useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { ApiError } from '../api'
import { useMe, useSocialActions } from '../social'

// The social switches: a username, whether anyone can see you, and what they see.
export function PublicProfileCard() {
  const me = useMe()
  const { setUsername, setVisibility } = useSocialActions()
  const [username, setName] = useState('')
  const [bio, setBio] = useState('')
  const [isPublic, setPublic] = useState(false)
  const [share, setShare] = useState(false)
  const [error, setError] = useState('')
  const [saved, setSaved] = useState('')
  useEffect(() => {
    if (me.data) {
      setName(me.data.username)
      setBio(me.data.bio)
      setPublic(me.data.public)
      setShare(me.data.share_activity)
    }
  }, [me.data])
  if (!me.data) return null

  const saveName = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    setError('')
    setUsername.mutate(username.trim(), {
      onSuccess: () => setSaved('username'),
      onError: (err) => setError(err instanceof ApiError ? err.message : 'Could not save'),
    })
  }
  const saveVisibility = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    setError('')
    setVisibility.mutate({ public: isPublic, share_activity: share, bio: bio.trim() }, { onSuccess: () => setSaved('visibility') })
  }

  return (
    <section className="card account-card" id="public">
      <h2>Public profile</h2>
      <p className="muted small" style={{ marginTop: 0 }}>
        Off by default. Nothing here is visible until you switch it on.
      </p>
      <form className="shelf-row" onSubmit={saveName}>
        <label className="inline">
          Username
          <input value={username} onChange={(e) => setName(e.target.value)} maxLength={20} pattern="[A-Za-z0-9_]{3,20}" placeholder="3 to 20 letters, numbers, _" required />
        </label>
        <button className="btn btn-ghost small" disabled={setUsername.isPending || username.trim() === me.data.username}>
          Save username
        </button>
        {saved === 'username' && <span className="muted small">Saved.</span>}
      </form>
      <form className="log-watch" onSubmit={saveVisibility}>
        <label className="check">
          <input type="checkbox" checked={isPublic} onChange={(e) => setPublic(e.target.checked)} disabled={!me.data.username} /> Anyone can see my profile
          {!me.data.username && <span className="muted small"> (pick a username first)</span>}
        </label>
        <label className="check">
          <input type="checkbox" checked={share} onChange={(e) => setShare(e.target.checked)} disabled={!isPublic} /> Show what I watch to people who follow me
        </label>
        <label>
          Bio
          <textarea rows={2} value={bio} onChange={(e) => setBio(e.target.value)} maxLength={500} placeholder="A line about your taste" />
        </label>
        <div className="shelf-row">
          <button className="btn btn-ghost small" disabled={setVisibility.isPending}>
            Save profile
          </button>
          {saved === 'visibility' && <span className="muted small">Saved.</span>}
          {me.data.username && me.data.public && (
            <Link to={`/u/${me.data.username}`} className="link small">
              See it as others do
            </Link>
          )}
        </div>
      </form>
      {error && <p className="error">{error}</p>}
    </section>
  )
}
