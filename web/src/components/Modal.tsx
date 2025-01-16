import { useEffect, useRef, type ReactNode } from 'react'
import { createPortal } from 'react-dom'

// A dialog over the page: Escape or a click outside closes it, the page
// behind stops scrolling, and focus lands inside.
export function Modal({ title, onClose, children, wide = false }: { title: string; onClose: () => void; children: ReactNode; wide?: boolean }) {
  const box = useRef<HTMLDivElement>(null)
  const close = useRef(onClose)
  close.current = onClose
  // Runs once when the dialog opens: a fresh onClose on each render must
  // not re-run it, or focus would jump back to the first control mid-typing.
  useEffect(() => {
    const esc = (e: KeyboardEvent) => e.key === 'Escape' && close.current()
    document.addEventListener('keydown', esc)
    const previous = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    const first = box.current?.querySelector<HTMLElement>('.modal-body input, .modal-body textarea, .modal-body [role="checkbox"], .modal-body button')
    first?.focus()
    return () => {
      document.removeEventListener('keydown', esc)
      document.body.style.overflow = previous
    }
  }, [])
  return createPortal(
    <div className="modal-backdrop" onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
      <div className={`modal ${wide ? 'wide' : ''}`} role="dialog" aria-modal="true" aria-label={title} ref={box}>
        <div className="modal-head">
          <h2>{title}</h2>
          <button type="button" className="modal-close" aria-label="Close" onClick={onClose}>
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
              <path d="M6 6l12 12M18 6L6 18" />
            </svg>
          </button>
        </div>
        <div className="modal-body">{children}</div>
      </div>
    </div>,
    document.body,
  )
}
