import { useEffect, useState } from 'react'

const period = 7
const rest = [28, 19.8, 0, 19.8]

// Whether the person asked their system for less motion.
export function useReducedMotion() {
  const [reduced, setReduced] = useState(() => window.matchMedia('(prefers-reduced-motion: reduce)').matches)
  useEffect(() => {
    const mq = window.matchMedia('(prefers-reduced-motion: reduce)')
    const on = () => setReduced(mq.matches)
    mq.addEventListener('change', on)
    return () => mq.removeEventListener('change', on)
  }, [])
  return reduced
}

// The Cinesphere mark: a tilted globe whose meridians keep turning.
export function Logo({ size = 24, spin = true, className = '' }: { size?: number; spin?: boolean; className?: string }) {
  const reduced = useReducedMotion()
  const animate = spin && !reduced
  const id = `logo-${size}`
  return (
    <svg className={`logo ${className}`} width={size} height={size} viewBox="0 0 64 64" role="img" aria-label="Cinesphere">
      <defs>
        <radialGradient id={id} cx="35%" cy="30%" r="75%">
          <stop offset="0" stopColor="#4b4280" />
          <stop offset="0.55" stopColor="#1c1930" />
          <stop offset="1" stopColor="#0d0c14" />
        </radialGradient>
      </defs>
      <g transform="rotate(-18 32 32)">
        <circle cx="32" cy="32" r="28" fill={`url(#${id})`} stroke="#8b7cd6" strokeWidth="1.5" />
        <g fill="none" stroke="#e6c79c" strokeWidth="1" strokeOpacity="0.85">
          <line x1="4" y1="32" x2="60" y2="32" />
          <line x1="7.8" y1="18" x2="56.2" y2="18" />
          <line x1="7.8" y1="46" x2="56.2" y2="46" />
          <line x1="18" y1="7.8" x2="46" y2="7.8" />
          <line x1="18" y1="56.2" x2="46" y2="56.2" />
          {rest.map((rx, i) => (
            <ellipse key={i} cx="32" cy="32" rx={rx} ry="28">
              {animate && (
                <animate attributeName="rx" values="28;24.2;14;0;14;24.2;28" keyTimes="0;0.167;0.333;0.5;0.667;0.833;1" dur={`${period}s`} begin={`-${(i * period) / 4}s`} repeatCount="indefinite" />
              )}
            </ellipse>
          ))}
        </g>
        <circle cx="32" cy="32" r="28" fill="none" stroke="#8b7cd6" strokeWidth="1.5" />
      </g>
    </svg>
  )
}
