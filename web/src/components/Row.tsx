import type { ReactNode } from 'react'
import { Scroller } from './Scroller'

// A horizontal scroller of cards with a heading, the way the home page
// and the title page show lists.
export function Row({ title, reason, children, empty }: { title: string; reason?: string; children: ReactNode; empty?: string }) {
  const items = Array.isArray(children) ? children.filter(Boolean) : children
  if (Array.isArray(items) && items.length === 0) return empty ? <p className="muted">{empty}</p> : null
  return (
    <section className="row-section">
      <div className="row-head">
        <h2>{title}</h2>
        {reason && <span className="muted small">{reason}</span>}
      </div>
      <Scroller>{items}</Scroller>
    </section>
  )
}
