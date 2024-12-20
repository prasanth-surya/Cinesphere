import { useSafeMode } from '../safe'

// The switch in the top bar: on, and anything rated for adults stays hidden.
export function SafeSwitch() {
  const [on, set] = useSafeMode()
  return (
    <button className={`safe-switch ${on ? 'on' : ''}`} role="switch" aria-checked={on} onClick={() => set(!on)} title={on ? 'Safe mode is on: adult-rated titles are hidden' : 'Safe mode is off'}>
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" aria-hidden="true">
        <path d="M12 3l7 3v5c0 5-3.5 8.5-7 10-3.5-1.5-7-5-7-10V6z" />
        {on && <path d="M9 12l2 2 4-4" strokeLinecap="round" />}
      </svg>
      <span>Safe</span>
      <span className="safe-knob" aria-hidden="true" />
    </button>
  )
}
