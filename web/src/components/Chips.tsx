// A set of choices drawn as chips. Pass `one` for a single choice.
export function Chips({
  options,
  value,
  onChange,
  labelOf,
  one = false,
}: {
  options: string[]
  value: string[]
  onChange: (next: string[]) => void
  labelOf: (v: string) => string
  one?: boolean
}) {
  return (
    <div className="chips" role={one ? 'radiogroup' : 'group'}>
      {options.map((o) => {
        const on = value.includes(o)
        return (
          <button
            key={o}
            type="button"
            className={`chip ${on ? 'on' : ''}`}
            aria-pressed={one ? undefined : on}
            role={one ? 'radio' : undefined}
            aria-checked={one ? on : undefined}
            onClick={() => onChange(one ? [o] : on ? value.filter((v) => v !== o) : [...value, o])}
          >
            {labelOf(o)}
          </button>
        )
      })}
    </div>
  )
}
