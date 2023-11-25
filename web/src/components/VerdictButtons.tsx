import { useGiveVerdict, useVerdict, type Verdict } from '../feedback'

// Like, not for me, hide: the three things a person can say back to a
// suggestion. Each is a toggle; pressing the lit one clears it.
export function VerdictButtons({ kind, id }: { kind: string; id: number }) {
  const verdict = useVerdict(kind, id)
  const give = useGiveVerdict()
  const current = verdict.data ?? ''
  const set = (v: Verdict) => give.mutate({ kind, id, verdict: current === v ? '' : v })
  const chip = (v: Verdict, label: string) => (
    <button className={`chip ${current === v ? 'on' : ''}`} onClick={() => set(v)} aria-pressed={current === v}>
      {label}
    </button>
  )
  return (
    <div className="verdicts">
      <span className="muted small">Suggestions:</span>
      {chip('like', 'More like this')}
      {chip('dislike', 'Not for me')}
      {chip('hide', 'Hide')}
      {current === 'hide' && <span className="muted small">Hidden from your home page.</span>}
    </div>
  )
}
