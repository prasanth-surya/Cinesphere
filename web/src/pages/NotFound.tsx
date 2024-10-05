import { Link, isRouteErrorResponse, useRouteError } from 'react-router-dom'

// One page for a wrong address and for a screen that broke.
export function NotFound() {
  const error = useRouteError()
  const missing = !error || (isRouteErrorResponse(error) && error.status === 404)
  return (
    <div className="empty content">
      <h1>{missing ? 'Nothing here' : 'Something went wrong'}</h1>
      <p className="muted">
        {missing ? 'That page does not exist, or it moved.' : 'The page hit a problem. Reloading usually fixes it.'}
      </p>
      <div className="onboarding-actions" style={{ justifyContent: 'center' }}>
        <Link className="btn" to="/">
          Go home
        </Link>
        {!missing && (
          <button className="btn btn-ghost" onClick={() => window.location.reload()}>
            Reload
          </button>
        )}
      </div>
    </div>
  )
}
