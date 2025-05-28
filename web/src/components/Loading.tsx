import { Logo } from './Logo'

// The wait screen: the globe turning over the wordmark, in place of grey text.
// `compact` is the same thing at a size that fits inside a page section,
// such as a list that is being swapped for another.
export function Loading({ label = 'Loading', compact = false }: { label?: string; compact?: boolean }) {
  return (
    <div className={`loading ${compact ? 'compact' : ''}`} role="status" aria-live="polite">
      <Logo size={compact ? 40 : 64} />
      <span className="brand">CINESPHERE</span>
      <span className="muted small">{label}</span>
    </div>
  )
}
