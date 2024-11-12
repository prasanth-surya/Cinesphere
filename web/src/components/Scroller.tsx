import { useEffect, useRef, useState, type ReactNode } from 'react'

// A row that scrolls sideways without a scrollbar: trackpad, touch, or
// the arrows that appear at either end when there is more to see.
export function Scroller({ children, className = '' }: { children: ReactNode; className?: string }) {
  const ref = useRef<HTMLDivElement>(null)
  const [more, setMore] = useState({ left: false, right: false })
  useEffect(() => {
    const el = ref.current
    if (!el) return
    const update = () => setMore({ left: el.scrollLeft > 4, right: el.scrollLeft + el.clientWidth < el.scrollWidth - 4 })
    update()
    const ro = new ResizeObserver(update)
    ro.observe(el)
    el.addEventListener('scroll', update, { passive: true })
    return () => {
      ro.disconnect()
      el.removeEventListener('scroll', update)
    }
  }, [children])
  const by = (dir: number) => ref.current?.scrollBy({ left: dir * ref.current.clientWidth * 0.8, behavior: 'smooth' })
  return (
    <div className={`scroller-wrap ${more.right ? 'more-right' : ''} ${more.left ? 'more-left' : ''}`}>
      {more.left && (
        <button className="scroll-arrow left" aria-label="Scroll left" onClick={() => by(-1)}>
          <Chevron />
        </button>
      )}
      <div className={`scroller ${className}`} ref={ref}>
        {children}
      </div>
      {more.right && (
        <button className="scroll-arrow right" aria-label="Scroll right" onClick={() => by(1)}>
          <Chevron />
        </button>
      )}
    </div>
  )
}

function Chevron() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" aria-hidden="true">
      <path d="M9 5l7 7-7 7" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  )
}
