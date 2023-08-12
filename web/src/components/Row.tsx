import type { ReactNode } from 'react'

// A horizontal scroller of cards with a heading, the way the home page
// and the title page show lists.
export function Row({ title, children, empty }: { title: string; children: ReactNode; empty?: string }) {
  const items = Array.isArray(children) ? children.filter(Boolean) : children
  if (Array.isArray(items) && items.length === 0) return empty ? <p className="muted">{empty}</p> : null
  return (
    <section className="row-section">
      <h2>{title}</h2>
      <div className="scroller">{items}</div>
    </section>
  )
}
