import { poster } from '../api'

export interface Tile {
  key: string
  label: string
  sub?: string
  image?: string
  glyph?: string
}

// Choices drawn as cards: a backdrop, a letter, or just words. Pass `one`
// for a single choice. `compact` is for short answers with a line under.
export function Tiles({
  tiles,
  value,
  onChange,
  one = false,
  compact = false,
}: {
  tiles: Tile[]
  value: string[]
  onChange: (next: string[]) => void
  one?: boolean
  compact?: boolean
}) {
  return (
    <div className={`tiles ${compact ? 'compact' : ''}`} role={one ? 'radiogroup' : 'group'}>
      {tiles.map((t) => {
        const on = value.includes(t.key)
        return (
          <button
            key={t.key}
            type="button"
            className={`tile-pick ${on ? 'on' : ''} ${t.image ? 'has-image' : ''}`}
            style={t.image ? { backgroundImage: `url(${poster(t.image, 'w500')})` } : undefined}
            aria-pressed={one ? undefined : on}
            role={one ? 'radio' : undefined}
            aria-checked={one ? on : undefined}
            onClick={() => onChange(one ? [t.key] : on ? value.filter((v) => v !== t.key) : [...value, t.key])}
          >
            {t.glyph && (
              <span className="tile-glyph" aria-hidden="true">
                {t.glyph}
              </span>
            )}
            <span className="tile-text">
              <span className="tile-label">{t.label}</span>
              {t.sub && <span className="tile-sub">{t.sub}</span>}
            </span>
            <span className="tile-check" aria-hidden="true">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round">
                <path d="M5 12l5 5L20 7" />
              </svg>
            </span>
          </button>
        )
      })}
    </div>
  )
}
