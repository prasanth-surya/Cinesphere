import { useState } from 'react'
import { useCollectionActions, useCollections, useMembership } from '../collections'

// A small list of the person's collections with a tick beside each one
// this title is in, and a line to start a new one.
export function AddToCollection({ kind, id }: { kind: string; id: number }) {
  const [open, setOpen] = useState(false)
  const [name, setName] = useState('')
  const collections = useCollections()
  const membership = useMembership(kind, id)
  const { create, add, drop } = useCollectionActions()
  const inIds = new Set(membership.data ?? [])

  return (
    <div className="add-to">
      <button className="btn btn-ghost" onClick={() => setOpen(!open)} aria-expanded={open}>
        {inIds.size > 0 ? `In ${inIds.size} collection${inIds.size > 1 ? 's' : ''}` : 'Add to collection'}
      </button>
      {open && (
        <div className="add-to-menu">
          {(collections.data ?? []).map((c) => (
            <label key={c.id} className="check">
              <input
                type="checkbox"
                checked={inIds.has(c.id)}
                onChange={(e) => (e.target.checked ? add : drop).mutate({ id: c.id, kind, tmdb_id: id })}
              />
              {c.name}
            </label>
          ))}
          {collections.data?.length === 0 && <p className="muted small">No collections yet.</p>}
          <form
            className="shelf-row"
            onSubmit={(e) => {
              e.preventDefault()
              if (!name.trim()) return
              create.mutate(
                { name: name.trim(), description: '', public: false },
                {
                  onSuccess: (c) => {
                    add.mutate({ id: c.id, kind, tmdb_id: id })
                    setName('')
                  },
                },
              )
            }}
          >
            <input value={name} onChange={(e) => setName(e.target.value)} placeholder="New collection" aria-label="New collection name" maxLength={100} />
            <button className="btn small" disabled={!name.trim() || create.isPending}>
              Create
            </button>
          </form>
        </div>
      )}
    </div>
  )
}
