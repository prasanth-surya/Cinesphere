import { useEffect, useState } from 'react'
import { useReview, useSaveReview } from '../diary'
import { Stars } from './Stars'

// Rating and review together: the stars save at once, the words when asked.
export function ReviewBox({ kind, id }: { kind: string; id: number }) {
  const review = useReview(kind, id)
  const save = useSaveReview(kind, id)
  const [open, setOpen] = useState(false)
  const [text, setText] = useState('')
  const [spoilers, setSpoilers] = useState(false)
  const [isPublic, setPublic] = useState(false)
  useEffect(() => {
    if (review.data) {
      setText(review.data.review)
      setSpoilers(review.data.spoilers)
      setPublic(review.data.public)
    }
  }, [review.data])
  const stars = review.data?.stars ?? 0

  return (
    <div className="review-box">
      <div className="shelf-row">
        <Stars value={stars} onChange={(n) => save.mutate({ stars: n, review: text, spoilers, public: isPublic })} />
        {stars > 0 && !open && (
          <button className="btn btn-ghost small" onClick={() => setOpen(true)}>
            {review.data?.review ? 'Edit review' : 'Write a review'}
          </button>
        )}
      </div>
      {review.data?.review && !open && <p className="review-text">{review.data.review}</p>}
      {open && (
        <form
          className="log-watch"
          onSubmit={(e) => {
            e.preventDefault()
            save.mutate({ stars: stars || 3, review: text, spoilers, public: isPublic }, { onSuccess: () => setOpen(false) })
          }}
        >
          <textarea rows={4} value={text} onChange={(e) => setText(e.target.value)} placeholder="What stayed with you?" aria-label="Review" />
          <div className="shelf-row">
            <label className="check">
              <input type="checkbox" checked={spoilers} onChange={(e) => setSpoilers(e.target.checked)} /> Has spoilers
            </label>
            <label className="check">
              <input type="checkbox" checked={isPublic} onChange={(e) => setPublic(e.target.checked)} /> Public
            </label>
          </div>
          {save.isError && <p className="error">Could not save.</p>}
          <div className="shelf-row">
            <button className="btn" disabled={save.isPending}>
              Save review
            </button>
            <button type="button" className="btn btn-ghost" onClick={() => setOpen(false)}>
              Cancel
            </button>
          </div>
        </form>
      )}
    </div>
  )
}
