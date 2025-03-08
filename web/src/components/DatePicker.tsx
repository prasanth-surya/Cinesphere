import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'

const pad = (n: number) => String(n).padStart(2, '0')
export const isoDate = (d: Date) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
const parse = (iso: string) => {
  const [y, m, d] = iso.split('-').map(Number)
  return new Date(y, m - 1, d)
}
const months = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December']
const days = ['Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa', 'Su']

// A small calendar in the app's own style, instead of the browser's.
export function DatePicker({ value, onChange, max, label = 'Date' }: { value: string; onChange: (iso: string) => void; max?: string; label?: string }) {
  const [open, setOpen] = useState(false)
  const chosen = parse(value)
  const [view, setView] = useState({ y: chosen.getFullYear(), m: chosen.getMonth() })
  const root = useRef<HTMLDivElement>(null)
  const pop = useRef<HTMLDivElement>(null)
  const [at, setAt] = useState({ top: 0, left: 0 })
  // The calendar lives on the top layer, anchored to the button, so no
  // dialog or scrolling box can trap it. It flips above when space runs out.
  useLayoutEffect(() => {
    if (!open) return
    const place = () => {
      const b = root.current?.getBoundingClientRect()
      if (!b) return
      const h = pop.current?.offsetHeight ?? 340
      const w = pop.current?.offsetWidth ?? 272
      const below = window.innerHeight - b.bottom - 8
      const top = below >= h || b.top < h ? b.bottom + 6 : b.top - h - 6
      const left = Math.max(8, Math.min(b.left, window.innerWidth - w - 8))
      setAt({ top, left })
    }
    place()
    window.addEventListener('resize', place)
    window.addEventListener('scroll', place, true)
    return () => {
      window.removeEventListener('resize', place)
      window.removeEventListener('scroll', place, true)
    }
  }, [open, view])
  useEffect(() => {
    if (!open) return
    const away = (e: MouseEvent) => {
      if (!root.current?.contains(e.target as Node) && !pop.current?.contains(e.target as Node)) setOpen(false)
    }
    const esc = (e: KeyboardEvent) => e.key === 'Escape' && setOpen(false)
    document.addEventListener('mousedown', away)
    document.addEventListener('keydown', esc)
    return () => {
      document.removeEventListener('mousedown', away)
      document.removeEventListener('keydown', esc)
    }
  }, [open])

  const first = new Date(view.y, view.m, 1)
  const lead = (first.getDay() + 6) % 7
  const count = new Date(view.y, view.m + 1, 0).getDate()
  const cells: (number | null)[] = [...Array<null>(lead).fill(null), ...Array.from({ length: count }, (_, i) => i + 1)]
  while (cells.length % 7) cells.push(null)
  const today = isoDate(new Date())
  const tooLate = (iso: string) => !!max && iso > max
  const move = (by: number) => {
    const d = new Date(view.y, view.m + by, 1)
    setView({ y: d.getFullYear(), m: d.getMonth() })
  }
  const shown = chosen.toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' })

  return (
    <div className="datepicker" ref={root}>
      <button type="button" className="date-button" aria-label={`${label}: ${shown}`} aria-expanded={open} onClick={() => setOpen(!open)}>
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" aria-hidden="true">
          <rect x="3" y="5" width="18" height="16" rx="2" />
          <path d="M3 10h18M8 3v4M16 3v4" strokeLinecap="round" />
        </svg>
        {value === today ? 'Today' : shown}
      </button>
      {open &&
        createPortal(
        <div className="calendar" role="dialog" aria-label="Pick a date" ref={pop} style={{ top: at.top, left: at.left }}>
          <div className="calendar-head">
            <button type="button" className="cal-nav" aria-label="Previous month" onClick={() => move(-1)}>
              ‹
            </button>
            <span>
              {months[view.m]} {view.y}
            </span>
            <button type="button" className="cal-nav" aria-label="Next month" onClick={() => move(1)} disabled={!!max && isoDate(new Date(view.y, view.m + 1, 1)) > max}>
              ›
            </button>
          </div>
          <div className="calendar-grid" role="grid">
            {days.map((d) => (
              <span key={d} className="cal-day muted small">
                {d}
              </span>
            ))}
            {cells.map((d, i) => {
              if (!d) return <span key={i} />
              const iso = `${view.y}-${pad(view.m + 1)}-${pad(d)}`
              return (
                <button
                  key={i}
                  type="button"
                  className={`cal-cell ${iso === value ? 'on' : ''} ${iso === today ? 'today' : ''}`}
                  disabled={tooLate(iso)}
                  aria-pressed={iso === value}
                  onClick={() => {
                    onChange(iso)
                    setOpen(false)
                  }}
                >
                  {d}
                </button>
              )
            })}
          </div>
          <div className="calendar-foot">
            <button type="button" className="btn btn-ghost small" onClick={() => { onChange(today); setView({ y: new Date().getFullYear(), m: new Date().getMonth() }); setOpen(false) }}>
              Today
            </button>
          </div>
        </div>,
        document.body,
        )}
    </div>
  )
}
