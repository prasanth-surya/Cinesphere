import { useState } from 'react'
import { poster } from '../api'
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
            {(collections.data ?? []).map((c) => {
              const on = inIds.has(c.id)
              return (
                <button key={c.id} type="button" className={`pick-row ${on ? 'on' : ''}`} role="checkbox" aria-checked={on} onClick={() => (on ? drop : add).mutate({ id: c.id, kind, tmdb_id: id })}>
                  <span className="pick-cover">{c.cover ? <img src={poster(c.cover, 'w92')} alt="" /> : <FolderIcon />}</span>
                  <span className="pick-text">
                    <span className="pick-name">{c.name}</span>
                    <span className="muted small">
                      {c.count} {c.count === 1 ? 'title' : 'titles'}
                      {c.public && ' · Public'}
                    </span>
                  </span>
                  <span className="pick-check" aria-hidden="true">
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round">
                      <path d="M5 12l5 5L20 7" />
                    </svg>
                  </span>
                </button>
              )
            })}
            {collections.data?.length === 0 && <p className="muted small">No collections yet. Start one below.</p>}
          </div>
          <form
            className="new-collection"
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
            <input value={name} onChange={(e) => setName(e.target.value)} placeholder="Start a new collection" aria-label="New collection name" maxLength={100} />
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

function FolderIcon() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" aria-hidden="true">
      <path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" />
    </svg>
  )
}
