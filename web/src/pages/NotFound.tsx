import { Link, isRouteErrorResponse, useRouteError } from 'react-router-dom'

// One page for a wrong address and for a screen that broke.
export function NotFound() {
  const error = useRouteError()
  const missing = !error || (isRouteErrorResponse(error) && error.status === 404)
  // What actually broke, so a report can say more than "something".
  const detail = error instanceof Error ? `${error.name}: ${error.message}` : isRouteErrorResponse(error) ? `${error.status} ${error.statusText}` : ''
  if (!missing && error) console.error(error)
  return (
    <div className="empty content">
      <h1>{missing ? 'Nothing here' : 'Something went wrong'}</h1>
      <p className="muted">
        {missing ? 'That page does not exist, or it moved.' : 'The page hit a problem. Reloading usually fixes it.'}
      </p>
      {!missing && detail && <code className="crash-detail">{detail}</code>}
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
