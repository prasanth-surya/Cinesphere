import { useState } from 'react'
import { useDiaryActions } from '../diary'
import { DatePicker, isoDate } from './DatePicker'

const today = () => isoDate(new Date())

// "I watched this": a date, an optional note, one button.
export function LogWatch({ kind, id, onDone }: { kind: string; id: number; onDone?: () => void }) {
  const { log } = useDiaryActions()
  const [open, setOpen] = useState(false)
  const [date, setDate] = useState(today())
  const [note, setNote] = useState('')
  if (!open)
    return (
      <button className="btn" onClick={() => setOpen(true)}>
        I watched this
      </button>
    )
  return (
    <form
      className="log-watch"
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
        <textarea rows={2} value={note} onChange={(e) => setNote(e.target.value)} placeholder="Who you watched it with, a scene you liked…" />
      </label>
      {log.isError && <p className="error">Could not save.</p>}
      <div className="shelf-row">
        <button className="btn" disabled={log.isPending}>
          {log.isPending ? 'Saving…' : 'Add to diary'}
        </button>
        <button type="button" className="btn btn-ghost" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </div>
    </form>
  )
}
