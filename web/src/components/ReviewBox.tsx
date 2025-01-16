import { useEffect, useState } from 'react'
import { useReview, useSaveReview } from '../diary'
import { Modal } from './Modal'
import { Star } from './Star'
import { Stars } from './Stars'

// Rating and review together in one dialog. The button shows what was
// given so far, so the shelf stays one line.
export function ReviewBox({ kind, id }: { kind: string; id: number }) {
  const review = useReview(kind, id)
  const save = useSaveReview(kind, id)
  const [open, setOpen] = useState(false)
  const [stars, setStars] = useState(0)
  const [text, setText] = useState('')
  const [spoilers, setSpoilers] = useState(false)
  const [isPublic, setPublic] = useState(false)
  useEffect(() => {
    if (review.data) {
      setStars(review.data.stars)
      setText(review.data.review)
      setSpoilers(review.data.spoilers)
      setPublic(review.data.public)
    }
  }, [review.data])
  const given = review.data?.stars ?? 0

  return (
    <>
      <button className={`btn ${given ? 'btn-ghost' : 'btn-ghost'}`} onClick={() => setOpen(true)}>
        {given ? (
          <>
            <span className="stars-static" aria-hidden="true">
              {Array.from({ length: given }, (_, i) => (
                <Star key={i} filled />
              ))}
            </span>
            {review.data?.review ? 'Your review' : 'Your rating'}
          </>
        ) : (
          <>
            <Star filled={false} size={16} />
            Rate & review
          </>
        )}
      </button>
      {open && (
        <Modal title={given ? 'Your rating and review' : 'Rate and review'} onClose={() => setOpen(false)}>
          <form
            className="form"
            onSubmit={(e) => {
              e.preventDefault()
              if (!stars) return
              save.mutate({ stars, review: text, spoilers, public: isPublic }, { onSuccess: () => setOpen(false) })
            }}
          >
            <div className="rate-row">
              <Stars value={stars} onChange={setStars} />
              <span className="muted small">{stars ? ['', 'Not for me', 'Meh', 'Good', 'Really good', 'Loved it'][stars] : 'Tap a star'}</span>
            </div>
            <label>
              Review
              <textarea rows={5} value={text} onChange={(e) => setText(e.target.value)} placeholder="What stayed with you? Optional." />
            </label>
            <div className="shelf-row">
              <label className="check">
                <input type="checkbox" checked={spoilers} onChange={(e) => setSpoilers(e.target.checked)} /> Has spoilers
              </label>
              <label className="check">
                <input type="checkbox" checked={isPublic} onChange={(e) => setPublic(e.target.checked)} /> Show on my public profile
              </label>
            </div>
            {save.isError && <p className="error">Could not save.</p>}
            <div className="modal-actions">
              <button type="button" className="btn btn-ghost" onClick={() => setOpen(false)}>
                Cancel
              </button>
              <button className="btn" disabled={!stars || save.isPending}>
                {save.isPending ? 'Saving…' : 'Save'}
              </button>
            </div>
          </form>
        </Modal>
      )}
    </>
  )
}
