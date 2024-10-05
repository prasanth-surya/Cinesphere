import { useEffect } from 'react'

// The browser tab says where you are.
export function usePageTitle(text?: string) {
  useEffect(() => {
    document.title = text ? `${text} · Cinesphere` : 'Cinesphere'
    return () => {
      document.title = 'Cinesphere'
    }
  }, [text])
}
