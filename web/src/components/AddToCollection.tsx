import { useState } from 'react'
import { useCollectionActions, useCollections, useMembership } from '../collections'
import { Modal } from './Modal'

// The person's collections with a tick beside each one this title is in,
// and a line to start a new one, in a dialog.
export function AddToCollection({ kind, id }: { kind: string; id: number }) {
  const [open, setOpen] = useState(false)
  const [name, setName] = useState('')
  const collections = useCollections()
  const membership = useMembership(kind, id)
  const { create, add, drop } = useCollectionActions()
  const inIds = new Set(membership.data ?? [])

  return (
    <>
      <button className="btn btn-ghost" onClick={() => setOpen(true)}>
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
          <rect x="3" y="4" width="18" height="16" rx="2" />
          <path d="M12 9v6M9 12h6" />
        </svg>
        {inIds.size > 0 ? `In ${inIds.size} collection${inIds.size > 1 ? 's' : ''}` : 'Add to collection'}
      </button>
      {open && (
        <Modal title="Add to a collection" onClose={() => setOpen(false)}>
          <div className="collection-picks">
            {(collections.data ?? []).map((c) => (
              <label key={c.id} className="check pick-row">
                <input
                  type="checkbox"
                  checked={inIds.has(c.id)}
                  onChange={(e) => (e.target.checked ? add : drop).mutate({ id: c.id, kind, tmdb_id: id })}
                />
                <span>{c.name}</span>
                <span className="muted small">
                  {c.count} {c.count === 1 ? 'title' : 'titles'}
                </span>
              </label>
            ))}
            {collections.data?.length === 0 && <p className="muted small">No collections yet. Start one below.</p>}
          </div>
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
            <input value={name} onChange={(e) => setName(e.target.value)} placeholder="New collection" aria-label="New collection name" maxLength={100} style={{ flex: 1 }} />
            <button className="btn small" disabled={!name.trim() || create.isPending}>
              Create
            </button>
          </form>
          <div className="modal-actions">
            <button type="button" className="btn" onClick={() => setOpen(false)}>
              Done
            </button>
          </div>
        </Modal>
      )}
    </>
  )
}
