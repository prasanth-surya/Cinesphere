import { useEffect } from 'react'
import { Navigate } from 'react-router-dom'
import { openOnboarding } from '../onboarding'

// The old address still works: it opens the dialog over the home page.
export function Onboarding() {
  useEffect(() => openOnboarding(), [])
  return <Navigate to="/" replace />
}
