import { Logo } from './Logo'

// The wait screen: the globe turning over the wordmark, in place of grey text.
export function Loading({ label = 'Loading' }: { label?: string }) {
  return (
    <div className="loading" role="status" aria-live="polite">
      <Logo size={64} />
      <span className="brand">CINESPHERE</span>
      <span className="muted small">{label}</span>
    </div>
  )
}
