import { useEffect, useState } from 'react'
import { Star } from './Star'

// Five stars to tap. The lit ones glow, and when a rating is chosen they
// twinkle one after another, with a little sparkle on the chosen star.
export function Stars({ value, onChange }: { value: number; onChange: (stars: number) => void }) {
  const [hover, setHover] = useState(0)
  const [twinkle, setTwinkle] = useState(0)
  const shown = hover || value
  useEffect(() => {
    if (!twinkle) return
    const t = setTimeout(() => setTwinkle(0), 900)
    return () => clearTimeout(t)
  }, [twinkle])
  return (
    <div className="stars" role="radiogroup" aria-label="Your rating" onMouseLeave={() => setHover(0)}>
      {[1, 2, 3, 4, 5].map((n) => (
        <button
          key={n}
          type="button"
          role="radio"
          aria-checked={value === n}
          aria-label={`${n} star${n > 1 ? 's' : ''}`}
          className={`star ${n <= shown ? 'on' : ''} ${twinkle && n <= twinkle ? 'twinkle' : ''} ${twinkle === n ? 'chosen' : ''}`}
          style={{ animationDelay: `${(n - 1) * 70}ms` }}
          onMouseEnter={() => setHover(n)}
          onClick={() => {
            setTwinkle(n)
            onChange(n)
          }}
        >
          <Star size={26} filled={n <= shown} />
          <span className="sparkle" aria-hidden="true" />
        </button>
      ))}
    </div>
  )
}
