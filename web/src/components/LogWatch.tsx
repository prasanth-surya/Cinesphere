import { useState } from 'react'
import { useDiaryActions } from '../diary'
import { DatePicker, isoDate } from './DatePicker'
import { Modal } from './Modal'

const today = () => isoDate(new Date())

// "I watched this": a date, an optional note, one button, in a dialog.
export function LogWatch({ kind, id, onDone }: { kind: string; id: number; onDone?: () => void }) {
  const { log } = useDiaryActions()
  const [open, setOpen] = useState(false)
  const [date, setDate] = useState(today())
  const [note, setNote] = useState('')
  return (
    <>
      {/* A quiet button like its neighbours: a filled one with a tick read as "already watched". */}
      <button className="btn btn-ghost" onClick={() => setOpen(true)}>
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
          <path d="M2 12s3.5-6 10-6 10 6 10 6-3.5 6-10 6-10-6-10-6z" />
          <circle cx="12" cy="12" r="3" />
        </svg>
        I watched this
      </button>
      {open && (
        <Modal title="Add to your diary" onClose={() => setOpen(false)}>
          <form
            className="form"
            onSubmit={(e) => {
              e.preventDefault()
              log.mutate(
                { kind, tmdb_id: id, watched_on: date, note },
                {
                  onSuccess: () => {
                    setOpen(false)
                    setNote('')
                    onDone?.()
                  },
                },
              )
            }}
          >
            <label>
              When
              <DatePicker value={date} max={today()} onChange={setDate} label="When" />
            </label>
            <label>
              A note for yourself
              <textarea rows={3} value={note} onChange={(e) => setNote(e.target.value)} placeholder="Who you watched it with, a scene you liked…" />
            </label>
            {log.isError && <p className="error">Could not save.</p>}
            <div className="modal-actions">
              <button type="button" className="btn btn-ghost" onClick={() => setOpen(false)}>
                Cancel
              </button>
              <button className="btn" disabled={log.isPending}>
                {log.isPending ? 'Saving…' : 'Add to diary'}
              </button>
            </div>
          </form>
        </Modal>
      )}
    </>
  )
}
