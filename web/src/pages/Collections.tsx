import { useState, type FormEvent } from 'react'
import { Link, Navigate } from 'react-router-dom'
import { poster } from '../api'
import { useUser } from '../auth'
import { useCollectionActions, useCollections } from '../collections'
import { Loading } from '../components/Loading'
import { usePageTitle } from '../title'

export function Collections() {
  usePageTitle('Collections')
  const { data: user, isPending } = useUser()
  const list = useCollections(!!user)
  const { create } = useCollectionActions()
  const [creating, setCreating] = useState(false)

  if (isPending) return null
  if (!user) return <Navigate to="/sign-in" replace />
  if (list.isPending) return <Loading />
  if (list.isError) return <p className="error">Could not load your collections.</p>

  const onCreate = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const f = Object.fromEntries(new FormData(e.currentTarget).entries()) as Record<string, string>
    create.mutate({ name: f.name.trim(), description: f.description.trim(), public: f.public === 'on' }, { onSuccess: () => setCreating(false) })
  }

  return (
    <div className="collections">
      <div className="browse-head">
        <h1 style={{ margin: 0 }}>Collections</h1>
        <button className="btn" onClick={() => setCreating(!creating)}>
          New collection
        </button>
      </div>
      {creating && (
        <form className="card form" onSubmit={onCreate}>
          <label>
            Name
            <input name="name" required maxLength={100} placeholder="Best Telugu thrillers" autoFocus />
          </label>
          <label>
            Description
            <textarea name="description" rows={2} maxLength={2000} placeholder="Optional" />
          </label>
          <label className="check">
            <input type="checkbox" name="public" /> Anyone with the link can see it
          </label>
          {create.isError && <p className="error">Could not create it.</p>}
          <div className="shelf-row">
            <button className="btn" disabled={create.isPending}>
              Create
            </button>
            <button type="button" className="btn btn-ghost" onClick={() => setCreating(false)}>
              Cancel
            </button>
          </div>
        </form>
      )}
      {list.data.length === 0 && !creating && (
        <div className="empty">
          <h2>No collections yet</h2>
          <p className="muted">Make one here, or add a title to a new collection from its page.</p>
        </div>
      )}
      <div className="grid">
        {list.data.map((c) => (
          <Link key={c.id} to={`/collections/${c.id}`} className="title-card">
            <div className="poster">{c.cover ? <img src={poster(c.cover)} alt="" /> : <div className="poster-empty">{c.name}</div>}</div>
            <div className="title-card-text">
              <span className="title-name">{c.name}</span>
              <span className="muted small">
                {c.count} {c.count === 1 ? 'title' : 'titles'}
                {c.public && ' · Public'}
              </span>
            </div>
          </Link>
        ))}
      </div>
    </div>
  )
}
