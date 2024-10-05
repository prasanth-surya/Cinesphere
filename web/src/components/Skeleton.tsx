// Grey poster shapes while a grid or row loads, so the page keeps its shape.
export function SkeletonGrid({ count = 14, row = false }: { count?: number; row?: boolean }) {
  return (
    <div className={row ? 'scroller' : 'grid'} aria-hidden="true">
      {Array.from({ length: count }, (_, i) => (
        <div key={i} className={row ? 'card-slot' : ''}>
          <div className="poster skeleton" />
          <div className="skeleton line" />
        </div>
      ))}
    </div>
  )
}
