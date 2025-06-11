import { useEffect, useState } from 'react'
import { Star } from './Star'

// Five stars to tap. The lit ones glow, and when a rating is chosen they
// twinkle one after another, with a little sparkle on the chosen star.
export function Stars({ value, onChange }: { value: number; onChange: (stars: number) => void }) {
  const [hover, setHover] = useState(0)
  const [twinkle, setTwinkle] = useState(0)
  const [done, setDone] = useState(0) // how many stars have finished twinkling
  const shown = hover || value
  // The chosen star finishes last; once it has, the twinkle is over. Each
  // star drops its own animation as it ends, so nothing snaps in unison.
  useEffect(() => {
    if (twinkle && done >= twinkle) {
      setTwinkle(0)
      setDone(0)
    }
  }, [twinkle, done])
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
            setDone(0)
            setTwinkle(n)
            onChange(n)
          }}
          onAnimationEnd={(e) => {
            if (e.animationName === 'twinkle') setDone((d) => d + 1)
          }}
        >
          <Star size={26} filled={n <= shown} />
          <span className="sparkle" aria-hidden="true" />
        </button>
      ))}
    </div>
  )
}
