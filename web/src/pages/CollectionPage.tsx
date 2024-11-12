import { useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { useUser } from '../auth'
import { useCollection, useCollectionActions, useCollections } from '../collections'
import { TitleCard } from '../components/TitleCard'
import { Loading } from '../components/Loading'

export function CollectionPage() {
  const { id = '' } = useParams()
  const { data: user } = useUser()
  const mine = useCollections(!!user)
  const page = useCollection(id)
  const { update, remove, drop, reorder } = useCollectionActions()
  const navigate = useNavigate()
  const [editing, setEditing] = useState(false)
  const [copied, setCopied] = useState(false)

  if (page.isPending) return <Loading />
  if (page.isError || !page.data) return <p className="error">That collection is private or does not exist.</p>
  const { collection: c, items } = page.data
  const owned = !!mine.data?.some((m) => m.id === c.id)

  const move = (index: number, delta: number) => {
    const order = items.map((t) => `${t.kind}:${t.id}`)
    const to = index + delta
    if (to < 0 || to >= order.length) return
    ;[order[index], order[to]] = [order[to], order[index]]
    reorder.mutate({ id: c.id, order })
  }

  const onSave = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    const f = Object.fromEntries(new FormData(e.currentTarget).entries()) as Record<string, string>
    update.mutate({ id: c.id, name: f.name.trim(), description: f.description.trim(), public: f.public === 'on' }, { onSuccess: () => setEditing(false) })
  }

  return (
    <div className="collection-page">
      {editing ? (
        <form className="card form" onSubmit={onSave}>
          <label>
            Name
            <input name="name" defaultValue={c.name} required maxLength={100} />
          </label>
          <label>
            Description
            <textarea name="description" defaultValue={c.description} rows={2} maxLength={2000} />
          </label>
          <label className="check">
            <input type="checkbox" name="public" defaultChecked={c.public} /> Anyone with the link can see it
          </label>
          <div className="shelf-row">
            <button className="btn" disabled={update.isPending}>
              Save
            </button>
            <button type="button" className="btn btn-ghost" onClick={() => setEditing(false)}>
              Cancel
            </button>
            <button
              type="button"
              className="btn btn-ghost"
              onClick={() => {
                if (window.confirm('Delete this collection? The titles stay in your diary and watchlist.')) remove.mutate(c.id, { onSuccess: () => navigate('/collections') })
              }}
            >
              Delete
            </button>
          </div>
        </form>
      ) : (
        <div className="browse-head">
          <div>
            <h1 style={{ margin: 0 }}>{c.name}</h1>
            {c.description && <p className="muted" style={{ margin: '0.25rem 0 0' }}>{c.description}</p>}
            <p className="muted small" style={{ margin: '0.25rem 0 0' }}>
              {items.length} {items.length === 1 ? 'title' : 'titles'}
              {c.public ? ' · Public' : ' · Private'}
            </p>
          </div>
          <div className="shelf-row" style={{ marginLeft: 'auto' }}>
            {c.public && (
              <button
                className="btn btn-ghost"
                onClick={() => {
                  navigator.clipboard?.writeText(window.location.href)
                  setCopied(true)
                  setTimeout(() => setCopied(false), 2000)
                }}
              >
                {copied ? 'Link copied' : 'Copy link'}
              </button>
            )}
            {owned && (
              <button className="btn btn-ghost" onClick={() => setEditing(true)}>
                Edit
              </button>
            )}
          </div>
        </div>
      )}
      {items.length === 0 && (
        <p className="muted">
          Nothing here yet. Add titles from their pages, or find some on the <Link to="/discover">discover page</Link>.
        </p>
      )}
      <div className="grid">
        {items.map((t, i) => (
          <div key={`${t.kind}-${t.id}`} className="collection-item">
            <TitleCard title={t} />
            {owned && (
              <div className="item-tools">
                <button className="chip" onClick={() => move(i, -1)} disabled={i === 0} aria-label="Move up">
                  ↑
                </button>
                <button className="chip" onClick={() => move(i, 1)} disabled={i === items.length - 1} aria-label="Move down">
                  ↓
                </button>
                <button className="chip" onClick={() => drop.mutate({ id: c.id, kind: t.kind, tmdb_id: t.id })}>
                  Remove
                </button>
              </div>
            )}
          </div>
        ))}
      </div>
    </div>
  )
}
