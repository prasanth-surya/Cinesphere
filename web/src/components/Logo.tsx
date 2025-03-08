import { useEffect, useState } from 'react'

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

const meridians = [
  { rx: 27, begin: '0s' },
  { rx: 13.5, begin: '-3s' },
  { rx: 13.5, begin: '-6s' },
]

// The Cinesphere mark: a globe wrapped in a strip of film. The sprocket
// holes run round it and the meridians keep turning underneath.
export function Logo({ size = 24, spin = true, className = '' }: { size?: number; spin?: boolean; className?: string }) {
  const reduced = useReducedMotion()
  const animate = spin && !reduced
  const id = `logo${size}`
  const holes = animate ? <animate attributeName="stroke-dashoffset" from="0" to="-10.4" dur="2.4s" repeatCount="indefinite" /> : null
  return (
    <svg className={`logo ${className}`} width={size} height={size} viewBox="0 0 64 64" role="img" aria-label="Cinesphere">
      <defs>
        <radialGradient id={`${id}-s`} cx="36%" cy="28%" r="72%">
          <stop offset="0" stopColor="#5a43b8" />
          <stop offset="0.5" stopColor="#1f1840" />
          <stop offset="1" stopColor="#0d0c14" />
        </radialGradient>
        <linearGradient id={`${id}-b`} x1="0" y1="0" x2="1" y2="0">
          <stop offset="0" stopColor="#17151f" />
          <stop offset="0.5" stopColor="#2a2636" />
          <stop offset="1" stopColor="#17151f" />
        </linearGradient>
        <clipPath id={`${id}-c`}>
          <circle cx="32" cy="32" r="28" />
        </clipPath>
      </defs>
      <g transform="rotate(-16 32 32)">
        <circle cx="32" cy="32" r="28" fill={`url(#${id}-s)`} />
        <g fill="none" stroke="#b9a6ff" strokeWidth="0.9" strokeOpacity="0.45">
          {meridians.map((m, i) => (
            <ellipse key={i} cx="32" cy="32" rx={m.rx} ry="28">
              {animate && <animate attributeName="rx" values="27;13.5;0;13.5;27" keyTimes="0;0.25;0.5;0.75;1" dur="9s" begin={m.begin} repeatCount="indefinite" />}
            </ellipse>
          ))}
        </g>
        <g clipPath={`url(#${id}-c)`}>
          <path d="M4 27.5 A28 9.5 0 0 1 60 27.5 L60 36.5 A28 9.5 0 0 1 4 36.5 Z" fill="#17151f" opacity="0.5" />
          <path d="M4 27.5 A28 9.5 0 0 0 60 27.5 L60 36.5 A28 9.5 0 0 0 4 36.5 Z" fill={`url(#${id}-b)`} stroke="#7c5cff" strokeWidth="0.8" />
          <g fill="none" stroke="#b9a6ff" strokeWidth="2" strokeDasharray="2.6 2.6">
            <path d="M4 29.3 A28 9.5 0 0 0 60 29.3">{holes}</path>
            <path d="M4 34.7 A28 9.5 0 0 0 60 34.7">{holes}</path>
          </g>
        </g>
        <circle cx="32" cy="32" r="28" fill="none" stroke="#7c5cff" strokeWidth="1.5" />
        <ellipse cx="22" cy="17" rx="7" ry="4" fill="#ffffff" opacity="0.08" transform="rotate(-30 22 17)" />
      </g>
    </svg>
  )
}
