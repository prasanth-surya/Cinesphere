import { useSyncExternalStore } from 'react'

// Whether the onboarding dialog is showing. Any page can open it.
let open = false
const listeners = new Set<() => void>()
const emit = () => listeners.forEach((fn) => fn())
const subscribe = (fn: () => void) => {
  listeners.add(fn)
  return () => listeners.delete(fn)
}

export const openOnboarding = () => {
  open = true
  emit()
}
export const closeOnboarding = () => {
  open = false
  sessionStorage.setItem('cs_onboarding_seen', '1')
  emit()
}
export const onboardingSeenThisSession = () => sessionStorage.getItem('cs_onboarding_seen') === '1'

export function useOnboardingOpen() {
  return useSyncExternalStore(subscribe, () => open)
}
