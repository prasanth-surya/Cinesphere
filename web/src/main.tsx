import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createBrowserRouter, RouterProvider } from 'react-router-dom'
import { App } from './App'
import { Browse } from './pages/Browse'
import { Home } from './pages/Home'
import { SignIn, SignUp } from './pages/Auth'
import { TitlePage } from './pages/TitlePage'
import { Watchlist } from './pages/Watchlist'
import { Onboarding } from './pages/Onboarding'
import { Suggest } from './pages/Suggest'
import { Settings } from './pages/Settings'
import { Diary } from './pages/Diary'
import { Collections } from './pages/Collections'
import { CollectionPage } from './pages/CollectionPage'
import { Taste } from './pages/Taste'
import { Search } from './pages/Search'
import { Person } from './pages/Person'
import { Mood } from './pages/Mood'
import { Recap } from './pages/Recap'
import { NotFound } from './pages/NotFound'
import { Social } from './pages/Social'
import { Profile } from './pages/Profile'
import { Notifications } from './pages/Notifications'
import './index.css'

const queryClient = new QueryClient({
  defaultOptions: { queries: { retry: 1, refetchOnWindowFocus: false } },
})

const router = createBrowserRouter([
  {
    path: '/',
    element: <App />,
    errorElement: <NotFound />,
    children: [
      { index: true, element: <Home /> },
      { path: 'discover', element: <Browse /> },
      { path: 'sign-in', element: <SignIn /> },
      { path: 'sign-up', element: <SignUp /> },
      { path: 'title/:kind/:id', element: <TitlePage /> },
      { path: 'watchlist', element: <Watchlist /> },
      { path: 'onboarding', element: <Onboarding /> },
      { path: 'suggest', element: <Suggest /> },
      { path: 'settings', element: <Settings /> },
      { path: 'diary', element: <Diary /> },
      { path: 'collections', element: <Collections /> },
      { path: 'collections/:id', element: <CollectionPage /> },
      { path: 'taste', element: <Taste /> },
      { path: 'search', element: <Search /> },
      { path: 'person/:id', element: <Person /> },
      { path: 'mood', element: <Mood /> },
      { path: 'recap/:year?', element: <Recap /> },
      { path: 'social', element: <Social /> },
      { path: 'u/:username', element: <Profile /> },
      { path: 'notifications', element: <Notifications /> },
      { path: '*', element: <NotFound /> },
    ],
  },
])

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </StrictMode>,
)
